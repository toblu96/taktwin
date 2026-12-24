package engine

import (
	"math"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/internal/softplc"
)

// newEngine gives an engine on the reference station, run by a PLC that only drives the
// pallet conveyor.
func newEngine(t *testing.T) *Engine {
	t.Helper()
	bundle, err := model.NewLibrary(catalog.Reference, catalog.Base).Load("pallet-loading")
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(bundle, &beltOn{})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// beltOn is a PLC whose program only runs the belt on output 0.0, from its 30th scan on, so
// that a run moves the workpiece placed before.
type beltOn struct {
	softplc.Idle
	scans int
}

func (b *beltOn) Reset() { b.scans = 0 }

func (b *beltOn) Scan(plcio.Image) plcio.Image {
	var out plcio.Image
	b.scans++
	out.Set(plcio.Addr{Byte: 0, Bit: 0}, b.scans >= 30)
	return out
}

// script puts a pallet onto the conveyor, lets it run, presses buttons of the console, and
// gives the snapshot at its end.
func script(t *testing.T, e *Engine) string {
	t.Helper()
	e.Advance(100 * time.Millisecond)
	if err := e.RunAction("conveyor.put", map[string]string{"kind": "pallet"}); err != nil {
		t.Fatal(err)
	}
	e.Advance(200 * time.Millisecond)
	_ = e.SetControl("console.start", true)
	e.Advance(100 * time.Millisecond)
	_ = e.SetControl("console.start", false)
	e.Advance(3 * time.Second)
	_ = e.SetControl("console.reset", true)
	e.Advance(100 * time.Millisecond)
	_ = e.SetControl("console.reset", false)
	e.Advance(1 * time.Second)
	b, err := json.Marshal(e.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSameInputsGiveSameResult(t *testing.T) {
	if a, b := script(t, newEngine(t)), script(t, newEngine(t)); a != b {
		t.Errorf("runs differ:\n%s\n%s", a, b)
	}
}

// The script moves the pallet, so that the runs compare something.
func TestTheScriptMovesThePallet(t *testing.T) {
	e := newEngine(t)
	if err := e.RunAction("conveyor.put", map[string]string{"kind": "pallet"}); err != nil {
		t.Fatal(err)
	}
	start := e.Snapshot().Workpieces[0].At
	e.Advance(2 * time.Second)
	if got := e.Snapshot().Workpieces[0].At; got == start {
		t.Errorf("the pallet stays at %v", got)
	}
}

func TestResetBehavesLikeANewEngine(t *testing.T) {
	want := script(t, newEngine(t))
	e := newEngine(t)
	script(t, e)
	e.Reset()
	if got := script(t, e); got != want {
		t.Errorf("run after Reset differs:\n%s\n%s", got, want)
	}
}

func TestSnapshotIsJSONWithNumericImages(t *testing.T) {
	b, err := json.Marshal(newEngine(t).Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Inputs []int `json:"inputs"`
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Inputs) != plcio.ImageBytes {
		t.Errorf("inputs = %v", got.Inputs)
	}
}

func TestRunAdvancesScaledRealTimeUntilCancelled(t *testing.T) {
	e := newEngine(t)
	e.SetSpeed(10)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	frames := 0
	e.Run(ctx, 10*time.Millisecond, func(Snapshot) { frames++ })
	if frames == 0 {
		t.Fatal("no frames emitted")
	}
	if got := e.Snapshot().Time; got < 1 || got > 3 {
		t.Errorf("simulated %.2f s in 0.2 s at 10x", got)
	}
}

// counter is a PLC that counts its scans, every 10 ms.
type counter struct{ scans int }

func (*counter) Name() string                   { return "Counter" }
func (*counter) Cycle() time.Duration           { return 10 * time.Millisecond }
func (c *counter) Scan(plcio.Image) plcio.Image { c.scans++; return plcio.Image{} }
func (*counter) Reset()                         {}

// A higher speed makes the station run faster, but not its PLC, so that its cycle and timers
// stay as they are, and a PLC over a connection keeps up.
func TestTheSpeedLeavesThePLCAsItIs(t *testing.T) {
	plc := &counter{}
	e, err := New(mustLoad(t), plc)
	if err != nil {
		t.Fatal(err)
	}
	e.SetSpeed(5)
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	e.Run(ctx, 10*time.Millisecond, func(Snapshot) {})
	station := e.Snapshot().Time
	if station < 1.2 || station > 2.5 {
		t.Errorf("the station ran %.2f s in 0.4 s at 5x", station)
	}
	// About 40 scans in 0.4 s; at the station's speed it would be about 200.
	if plc.scans < 20 || plc.scans > 60 {
		t.Errorf("the PLC scanned %d times in 0.4 s, every 10 ms", plc.scans)
	}
	// Advance runs both for as long, whatever the speed, as a check of an exercise does.
	before := plc.scans
	e.Advance(time.Second)
	if got := plc.scans - before; got < 99 || got > 101 {
		t.Errorf("a second advanced scans the PLC %d times, want 100", got)
	}
}

// own is a PLC with a clock of its own, which follows the station only where it can.
type own struct {
	counter
	can, follows bool
}

func (o *own) Follow(on bool) bool {
	o.follows = on && o.can
	return !on || o.can
}

// During a check the station moves only as far as the check asks, at the speed set, and scans
// its PLC on its own time: as often in a second of it at 5× as at 1×. Once the check ends, the
// PLC goes at 1× again and the station runs on.
func TestACheckScansThePLCOnTheStationsTime(t *testing.T) {
	plc := &own{can: true}
	e, err := New(mustLoad(t), plc)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		e.Run(ctx, 10*time.Millisecond, func(Snapshot) {})
	}()
	defer func() {
		cancel()
		<-done
	}()
	e.SetSpeed(5)
	e.BeginCheck()
	e.Reset()
	if s := e.Snapshot(); s.Speed != 5 || s.SpeedHeld || !s.PLCsFollow || !plc.follows {
		t.Fatalf("a PLC that can follow: %v×, held %v, follows %v", s.Speed, s.SpeedHeld, plc.follows)
	}
	start, scans := time.Now(), plc.scans
	e.AdvanceChecking(ctx, 2*time.Second)
	took, got := time.Since(start), plc.scans-scans
	time.Sleep(20 * time.Millisecond)
	if now := e.Now(); now != 2*time.Second || got != 200 {
		t.Errorf("after 2 s the station is at %v and the PLC scanned %d times, every 10 ms", now, got)
	}
	if took < 300*time.Millisecond || took > time.Second {
		t.Errorf("2 s at 5× took %v", took)
	}
	e.EndCheck()
	if e.Snapshot().PLCsFollow {
		t.Error("the PLC runs as fast as the station after the check")
	}
	if !plc.follows {
		t.Error("the PLC lets go of the station after the check")
	}
	for deadline := time.Now().Add(2 * time.Second); e.Now() <= 2*time.Second; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the station stands still after the check")
		}
	}
}

// A check moves the station exactly as far as it asks, in as many pieces as the speed allows,
// also when what it may go is overdrawn, as it was when a late tick of the clock made the time
// between two ticks negative.
func TestACheckNeverRunsFurtherThanItAsks(t *testing.T) {
	e, err := New(mustLoad(t), &own{can: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		e.Run(ctx, 10*time.Millisecond, func(Snapshot) {})
	}()
	defer func() {
		cancel()
		<-done
	}()
	e.SetSpeed(20)
	e.BeginCheck()
	e.Reset()
	for i := range 20 {
		e.mu.Lock()
		e.budget = -50 * time.Millisecond
		e.mu.Unlock()
		e.AdvanceChecking(ctx, 10*time.Millisecond)
		if now, want := e.Now(), time.Duration(i+1)*10*time.Millisecond; now != want {
			t.Fatalf("after %d steps of 10 ms the station is at %v, want %v", i+1, now, want)
		}
	}
	e.EndCheck()
}

// A PLC that keeps its own time, as one outside the app, holds a check at 1×, also when it
// takes the place of one that could follow. The speed stays at 1× after the check.
func TestAPLCWithItsOwnTimeHoldsACheckAtOne(t *testing.T) {
	first := &own{can: true}
	e, err := New(mustLoad(t), first)
	if err != nil {
		t.Fatal(err)
	}
	e.SetSpeed(5)
	e.BeginCheck()
	e.SetController(&own{})
	if s := e.Snapshot(); s.Speed != 1 || !s.SpeedHeld || s.PLCsFollow || first.follows {
		t.Fatalf("%v×, held %v, the old PLC follows %v", s.Speed, s.SpeedHeld, first.follows)
	}
	e.SetSpeed(5)
	if s := e.Snapshot(); s.Speed != 1 {
		t.Fatalf("a held speed went to %v×", s.Speed)
	}
	e.EndCheck()
	if s := e.Snapshot(); s.Speed != 1 || s.SpeedHeld {
		t.Fatalf("letting go left it at %v×, held %v", s.Speed, s.SpeedHeld)
	}
	e.SetSpeed(2)
	if s := e.Snapshot(); s.Speed != 2 {
		t.Fatalf("after letting go the speed could not be set: %v×", s.Speed)
	}
}

// looker is a PLC that notes on the wall clock each time it sees the station.
type looker struct{ at []time.Time }

func (*looker) Name() string                   { return "Looker" }
func (*looker) Cycle() time.Duration           { return TickStep }
func (l *looker) Scan(plcio.Image) plcio.Image { l.at = append(l.at, time.Now()); return plcio.Image{} }
func (*looker) Reset()                         {}

// Run advances the station in slices much shorter than a frame, so that a PLC on the wall
// clock sees it move in small steps rather than jump a frame's worth at a time, and emits a
// snapshot only once a frame.
func TestRunAdvancesInSlicesShorterThanAFrame(t *testing.T) {
	plc := &looker{}
	e, err := New(mustLoad(t), plc)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 330*time.Millisecond)
	defer cancel()
	frames := 0
	e.Run(ctx, 33*time.Millisecond, func(Snapshot) { frames++ })
	// The scans of one slice come at once: count the slices by the gaps between them.
	slices := 0
	for i := 1; i < len(plc.at); i++ {
		if plc.at[i].Sub(plc.at[i-1]) > time.Millisecond {
			slices++
		}
	}
	if slices < 25 {
		t.Errorf("the station moved in %d slices in 0.33 s, want many more than its 10 frames", slices)
	}
	if frames < 5 || frames > 12 {
		t.Errorf("%d snapshots in 0.33 s, want about one each 33 ms", frames)
	}
}

// heavy is a PLC that each scan keeps the computer busy for a while, as a slow one is.
type heavy struct {
	own
	takes time.Duration
}

func (h *heavy) Scan(in plcio.Image) plcio.Image {
	time.Sleep(h.takes)
	return h.own.Scan(in)
}

// On a computer too slow for the station, the station runs slower, and its PLC with it: it
// scans once for each cycle of the station's time, so its program does the same as on a fast
// one. The snapshot says how fast the station runs then, and nothing while it keeps up.
func TestASlowComputerSlowsThePLCWithTheStation(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		takes time.Duration
		can   bool
		slow  bool
	}{
		{"fast", 0, true, false},
		{"slow", 20 * time.Millisecond, true, true},
		{"slow with a PLC outside", 20 * time.Millisecond, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			plc := &heavy{own: own{can: c.can}, takes: c.takes}
			e, err := New(mustLoad(t), plc)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2600*time.Millisecond)
			defer cancel()
			frames := 0
			e.Run(ctx, 33*time.Millisecond, func(Snapshot) { frames++ })
			s := e.Snapshot()
			if got, want := plc.scans, int(s.Time*100); got < want-1 || got > want+1 {
				t.Errorf("the PLC scanned %d times in %.2f s of the station, every 10 ms", got, s.Time)
			}
			if (s.Reaches > 0) != c.slow || s.Reaches > 0.7 {
				t.Errorf("the station ran %.2f s in 2.6 s and says it reaches %v×", s.Time, s.Reaches)
			}
			if s.PLCs[0].OwnTime == c.can {
				t.Errorf("a PLC that can follow the station %v keeps its own time %v", c.can, s.PLCs[0].OwnTime)
			}
			// Never in jumps of the quarter second that is caught up.
			if frames < 20 {
				t.Errorf("%d snapshots in 2.6 s", frames)
			}
		})
	}
}

// Falling behind is said after two seconds of it in a row, and taken back after two without: a
// hiccup says nothing. How far behind is followed second by second.
func TestAHiccupIsNoSlowComputer(t *testing.T) {
	var p pace
	second := func(lost float64) float64 {
		p.add(time.Second, time.Duration(lost*float64(time.Second)), 1)
		return math.Round(p.reaches*100) / 100
	}
	for i, c := range [][2]float64{{0.05, 0}, {0.8, 0}, {0, 0}, {0.4, 0}, {0.4, 0.6}, {0.5, 0.5}, {0, 0.5}, {0.3, 0.7}, {0, 0.7}, {0, 0}, {1.5, 0}, {1.5, 0.05}} {
		if got := second(c[0]); got != c[1] {
			t.Errorf("second %d, %.2f s behind: it reaches %v×, want %v×", i+1, c[0], got, c[1])
		}
	}
}

func TestPausedRunDoesNotAdvance(t *testing.T) {
	e := newEngine(t)
	e.SetPaused(true)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	e.Run(ctx, 5*time.Millisecond, func(Snapshot) {})
	if got := e.Snapshot().Time; got != 0 {
		t.Errorf("paused engine advanced to %.3f s", got)
	}
}

// In an I/O test, an output is switched by its address, or the name the PLC module gives it.
func TestAnIOTestSwitchesOutputsByTheirNames(t *testing.T) {
	e, err := New(mustLoad(t), softplc.Idle{})
	if err != nil {
		t.Fatal(err)
	}
	e.SetIOTest(true)
	if err := e.SetTestOutputFor("", "QB0Bit00", true); err != nil {
		t.Fatal(err)
	}
	e.Advance(50 * time.Millisecond)
	if !e.Snapshot().Outputs.Get(plcio.Addr{Byte: 0, Bit: 0}) {
		t.Error("QB0Bit00 is on")
	}
	if err := e.SetTestOutputFor("", "%QX0.1", true); err != nil {
		t.Fatal(err)
	}
	e.Advance(50 * time.Millisecond)
	if !e.Snapshot().Outputs.Get(plcio.Addr{Byte: 0, Bit: 1}) {
		t.Error("%QX0.1 is on")
	}
	for _, bad := range []string{"AB0Bit00", "IB0Bit00", "%IX0.0", "%QW8", "%QX9.0"} {
		if err := e.SetTestOutputFor("", bad, true); err == nil {
			t.Errorf("%s is no output of the cabinet", bad)
		}
	}
}

func mustLoad(t *testing.T) *model.Bundle {
	t.Helper()
	bundle, err := model.NewLibrary(catalog.Reference, catalog.Base).Load("pallet-loading")
	if err != nil {
		t.Fatal(err)
	}
	return bundle
}
