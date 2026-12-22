package sim

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// dosingLine is the reference dosing line, with the addresses of its signals by name.
func dosingLine(t *testing.T) (*Plant, *model.Plan, map[string]plcio.Addr) {
	t.Helper()
	data, err := fs.ReadFile(catalog.Reference, "stations/dosing-line/station.json")
	if err != nil {
		t.Fatal(err)
	}
	var station map[string]any
	if err := json.Unmarshal(data, &station); err != nil {
		t.Fatal(err)
	}
	signals := map[string]plcio.Addr{}
	for _, sig := range station["plc"].(map[string]any)["signals"].([]any) {
		sig := sig.(map[string]any)
		if a, err := plcio.ParseAddress(sig["address"].(string)); err == nil {
			if at, ok := a.InImage(); ok && a.IsBit() {
				signals[sig["name"].(string)] = at
			}
		}
	}
	station["id"] = "s"
	data, _ = json.Marshal(station)
	bundle, err := model.NewLibrary(fstest.MapFS{"stations/s/station.json": {Data: data}}, catalog.Reference, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return New(plan), plan, signals
}

// The dosing line works as its modules say, switched by hand: the separator lets one cup go
// at a time, the filler fills it to 200 g by the load cell, the doser pushes tablets into it
// and its light grid counts each, the level sensor sees the juice through its wall, the lid
// placer puts a white lid onto it, the colour sensor sees white, and the cup is taken off at
// the end; a second cup that gets too few tablets goes off at the gate and rolls back along
// the lane and the chute, where the tipper empties it into its bin and sets it back onto the
// infeed belt.
func TestTheDosingLineDosesFillsAndSendsRejectsRound(t *testing.T) {
	p, plan, signals := dosingLine(t)
	var out plcio.Image
	addr := func(name string) plcio.Addr {
		t.Helper()
		a, ok := signals[name]
		if !ok {
			t.Fatalf("no signal %s", name)
		}
		return a
	}
	// get reads an input by its signal's name, or else a state of the station.
	get := func(name string) float64 {
		t.Helper()
		if a, ok := signals[name]; ok {
			return b2f(p.Inputs().Get(a))
		}
		return state(t, p, plan, name)
	}
	on := func(name string, v bool) { out.Set(addr(name), v) }
	seen := map[string]bool{}
	watch := []string{"B8", "B10", "B7"}
	pulses, wasTablet := 0, false
	// run steps the line until done, for at most within seconds, and fails on a hit.
	run := func(what string, within float64, done func() bool) bool {
		t.Helper()
		for k := 0.0; k < within-dt/2; k += dt {
			if done() {
				return true
			}
			p.Step(dt, out)
			for _, w := range watch {
				seen[w] = seen[w] || get(w) >= 0.5
			}
			if now := get("B14") >= 0.5; now != wasTablet {
				if now {
					pulses++
				}
				wasTablet = now
			}
			if hits := p.Hits(); len(hits) > 0 {
				t.Fatalf("%s: %v\n%+v", what, hits, p.Workpieces())
			}
		}
		return done()
	}
	until := func(what string, within float64, done func() bool) {
		t.Helper()
		if !run(what, within, done) {
			t.Fatalf("%s: not within %v s; cups %+v", what, within, p.Workpieces())
		}
	}
	hold := func(seconds float64) { run("waiting", seconds, func() bool { return false }) }
	for range 2 {
		put(t, p, "infeed.put", "cup")
		on("M1", true)
		hold(1)
	}
	on("M1", true)
	on("M2", true)
	on("M3", true)
	until("the first cup waits at the separator", 10, func() bool { return get("B1") == 1 })
	hold(1)

	release := func() {
		t.Helper()
		on("Y1", true)
		until("the separator lets the first cup go", 3, func() bool { return get("B1") == 0 })
		hold(0.3)
		on("Y1", false)
	}
	fill := func(grams float64) {
		t.Helper()
		until("the cup stops at the filler", 10, func() bool { return get("B2") == 1 })
		hold(0.5)
		tare := get("filler.scale.mass")
		if math.Abs(tare-9) > 0.01 {
			t.Errorf("the empty cup weighs 9 g, not %v", tare)
		}
		on("Y3", true)
		until("the nozzle goes down", 2, func() bool { return get("S12") == 1 })
		on("Y4", true)
		until("the large valve fills", 10, func() bool { return get("filler.scale.mass")-tare >= grams-15 })
		on("Y4", false)
		on("Y5", true)
		until("the small valve fills the rest", 10, func() bool { return get("filler.scale.mass")-tare >= grams })
		on("Y5", false)
		on("Y3", false)
		until("the nozzle goes up", 2, func() bool { return get("S11") == 1 })
		if net := get("filler.scale.mass") - tare; math.Abs(net-grams) > 0.1 {
			t.Errorf("filled %v g, not %v", net, grams)
		}
		on("Y2", true)
		until("the cup leaves the filler", 5, func() bool { return get("B2") == 0 })
		hold(1)
		on("Y2", false)
	}
	// dose pushes strokes tablets out and lets the cup go on, and says how many the grid saw.
	dose := func(strokes int) int {
		t.Helper()
		until("the cup waits at the doser", 10, func() bool { return get("B13") == 1 })
		pulses = 0
		for range strokes {
			on("Y12", true)
			until("the slider pushes", 3, func() bool { return get("S21") == 1 })
			on("Y12", false)
			until("the slider goes back", 3, func() bool { return get("S17") == 1 })
			hold(0.2)
		}
		seen := pulses
		on("Y13", true)
		until("the cup leaves the doser", 3, func() bool { return get("B13") == 0 })
		hold(0.8)
		on("Y13", false)
		return seen
	}
	lid := func(kind string) {
		t.Helper()
		until("the cup waits at the lid placer", 10, func() bool { return get("B6") == 1 })
		put(t, p, "placer.fill", kind)
		hold(0.5)
		on("Y10", true)
		until("the slider pushes a lid out", 3, func() bool { return get("S20") == 1 })
		on("Y10", false)
		until("the slider goes back", 3, func() bool { return get("S16") == 1 })
		on("Y8", true)
		on("Y9", true)
		until("the cup holds the lid", 3, func() bool { return get("B3") == 1 })
		on("Y8", false)
		until("it lifts the lid", 3, func() bool { return get("S15") == 1 })
		on("Y6", true)
		until("it swings over the belt", 3, func() bool { return get("S13") == 1 })
		on("Y6", false)
		on("Y8", true)
		hold(0.6)
		on("Y9", false)
		hold(0.2)
		on("Y8", false)
		until("it goes up without the lid", 3, func() bool { return get("S15") == 1 })
		on("Y7", true)
		until("it swings back", 3, func() bool { return get("S14") == 1 })
		on("Y7", false)
		on("Y11", true)
		until("the cup leaves the lid placer", 3, func() bool { return get("B6") == 0 })
		hold(0.8)
		on("Y11", false)
	}
	cup := func(id int) WorkpieceView {
		for _, w := range p.Workpieces() {
			if w.ID == id {
				return w
			}
		}
		t.Fatalf("no cup %d: %+v", id, p.Workpieces())
		return WorkpieceView{}
	}
	tablets := func(w WorkpieceView) int {
		n := 0
		for _, l := range w.Loads {
			if l.Kind == "tablet" && l.Bond == "inside" {
				n++
			}
		}
		return n
	}

	// The first cup gets three tablets, 200 g of juice and a white lid, and is taken off at
	// the end.
	for range 3 {
		put(t, p, "doser.fill", "tablet")
		hold(0.2)
	}
	release()
	first := p.Workpieces()[0].ID
	fill(200)
	if n := dose(3); n != 3 {
		t.Errorf("the light grid counted %d tablets, not 3", n)
	}
	if n := tablets(cup(first)); n != 3 {
		t.Errorf("three tablets fell into the cup, not %d: %+v", n, cup(first).Loads)
	}
	if get("B15") != 1 {
		t.Error("the tube is empty")
	}
	until("the cup passes the level sensor", 10, func() bool { return seen["B7"] })
	until("and has gone by", 5, func() bool { return get("B7") == 0 })
	if !seen["B8"] {
		t.Error("the level sensor sees 200 g of juice through the wall")
	}
	lid("lid-white")
	until("the cup passes the gate", 15, func() bool { return get("B16") == 1 })
	if !seen["B10"] {
		t.Error("the colour sensor sees the white lid")
	}
	until("the cup slides into the tote at the end", 15, func() bool { return get("good.tote.count") == 1 })

	// The second cup gets only two tablets, as the tube runs short, and the gate steers it
	// off. It rolls back along the lane and the chute, and the tipper empties it into the bin
	// and sets it back onto the infeed belt.
	for range 2 {
		put(t, p, "doser.fill", "tablet")
		hold(0.2)
	}
	second := -1
	for _, w := range p.Workpieces() {
		if w.On == "infeed.belt" {
			second = w.ID
		}
	}
	release()
	fill(200)
	if n := dose(3); n != 2 {
		t.Errorf("the light grid counted %d tablets, not 2", n)
	}
	lid("lid-white")
	on("Y14", true)
	until("the gate swings in", 2, func() bool { return get("S18") == 1 })
	until("the cup comes back down the chute", 30, func() bool { return get("B18") == 1 })
	on("Y14", false)
	if w := cup(second); w.Marks["juice"] < 190 || tablets(w) != 2 || len(w.Loads) != 3 {
		t.Errorf("the cup comes back as it went off: %+v", w)
	}
	hold(1)
	tipper := func(place int) {
		t.Helper()
		on("Y15", place&1 != 0)
		on("Y16", place&2 != 0)
		on("Y17", true)
		hold(0.1)
		on("Y17", false)
		until("the tipper gets there", 5, func() bool { return get("S22") == 1 && get("tipper.travel.moving") == 0 })
	}
	tipper(0)
	on("Y18", true)
	until("the gripper comes down", 3, func() bool { return get("S24") == 1 })
	on("Y19", true)
	until("it holds the cup", 3, func() bool { return get("B17") == 1 })
	on("Y18", false)
	until("it lifts the cup", 3, func() bool { return get("S23") == 1 })
	tipper(1)
	on("Y20", true)
	until("it turns the cup over", 3, func() bool { return get("S25") == 1 })
	hold(1)
	on("Y20", false)
	until("it turns it back", 3, func() bool { return get("S26") == 1 })
	if n := get("tipper.bin.count"); n != 3 {
		t.Errorf("the lid and the two tablets went into the bin, not %v parts", n)
	}
	if w := cup(second); len(w.Loads) != 0 || w.Marks["juice"] > 0 {
		t.Errorf("the cup is empty: %+v", w)
	}
	tipper(2)
	until("the start of the belt is free", 5, func() bool { return get("B19") == 1 })
	on("Y18", true)
	hold(0.8)
	on("Y19", false)
	hold(0.3)
	// The belt is higher than the end of the chute, so a fixed stop holds the lift there: it
	// lets go of the cup and goes no further down into it.
	if lift := get("tipper.z.position") * 115; lift > 51.5 || get("S24") == 1 {
		t.Errorf("the gripper stays where it set the cup down, at 51 mm, not %.1f mm", lift)
	}
	on("Y18", false)
	until("the gripper goes up", 3, func() bool { return get("S23") == 1 })
	if w := cup(second); w.On != "infeed.belt" || w.UpsideDown {
		t.Errorf("the cup stands on the infeed belt: %+v", w)
	}
	until("the cup waits at the separator again", 10, func() bool { return get("B1") == 1 })
}

// A magazine takes no more workpieces than its place says it holds, though its tube would
// have room for one more: the doser's tube takes 30 tablets and the 31st is refused, and
// once it is emptied there is room again.
func TestAMagazineTakesNoMoreThanItHolds(t *testing.T) {
	p, plan, _ := dosingLine(t)
	// fill puts a tablet in at the top and lets it fall down the tube.
	fill := func() error {
		err := p.RunAction("doser.fill", map[string]string{"kind": "tablet"})
		for range 50 {
			p.Step(0.01, plcio.Image{})
		}
		return err
	}
	for i := range 30 {
		if err := fill(); err != nil {
			t.Fatalf("tablet %d: %v", i+1, err)
		}
	}
	if err := fill(); err != ErrFull || !errors.Is(err, ErrOccupied) {
		t.Fatalf("the 31st tablet: got %v, want %v", err, ErrFull)
	}
	if err := p.RunAction("doser.empty", nil); err != nil {
		t.Fatal(err)
	}
	if err := fill(); err != nil {
		t.Fatalf("a tablet into the empty tube: %v", err)
	}
	if got := plan.Actions["doser.fill"].Capacity; got != 30 {
		t.Fatalf("the tube holds %d, want 30", got)
	}
}
