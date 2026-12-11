package engine

import (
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

// A higher speed makes the station run faster, but not its PLC: it scans on the wall clock,
// so that its cycle and timers stay as they are, and a PLC over a connection keeps up.
func TestTheSpeedLeavesThePLCOnTheWallClock(t *testing.T) {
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

// While the speed is held, as during a check, the station stays at 1× whatever speed is set,
// and keeps 1× once it is let go.
func TestAHeldSpeedStaysAtOne(t *testing.T) {
	e, err := New(mustLoad(t), &counter{})
	if err != nil {
		t.Fatal(err)
	}
	e.SetSpeed(5)
	e.HoldSpeed(true)
	if s := e.Snapshot(); s.Speed != 1 || !s.SpeedHeld {
		t.Fatalf("holding the speed left it at %v×, held %v", s.Speed, s.SpeedHeld)
	}
	e.SetSpeed(5)
	if s := e.Snapshot(); s.Speed != 1 {
		t.Fatalf("a held speed went to %v×", s.Speed)
	}
	e.HoldSpeed(false)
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
