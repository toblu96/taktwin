package sim

// Nests centre what is set down or dropped near them, before anything else, and fixtures
// hold what is in them where it is (ADR 0003, K16, K19).

import (
	"math"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// nestCell is a table with a nest at x 100 that captures within 5 mm, and a suction cup over
// the nest. Beside it, a belt runs from x 200 to 500 at 100 mm/s through a clamp around x 350.
func nestCell(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-stacks",
			"modules":[{"id":"plc","module":"test-plc"},{"id":"m","module":"cell"}],
			"wires":[{"from":"plc.X1.Q0","to":"m.W.down"},{"from":"plc.X1.Q1","to":"m.W.suck"},{"from":"plc.X1.Q2","to":"m.W.clamp"},
				{"from":"plc.X1.I0","to":"m.W.holding"}],
			"plc":{"signals":[{"address":"QB0Bit00","name":"down"},{"address":"QB0Bit01","name":"suck"},{"address":"QB0Bit02","name":"clamp"},
				{"address":"IB0Bit00","name":"holding"}]}}`)},
		"modules/cell/module.json": {Data: []byte(`{"format":2,"id":"cell","version":1,"name":"Cell",
			"model":[{"name":"head","position":[100,0,60]}],
			"joints":[{"node":"head","type":"prismatic","axis":[0,0,-1],"range":[0,55],"driver":"z.position"}],
			"devices":[
				{"type":"cylinder","id":"z","valve":"monostable","rest":"retracted","stroke":55,"speed":275,"limited":true},
				{"type":"gripper","id":"cup","tip":"head","reach":4,"cup":20},
				{"type":"fixture","id":"clamp","box":{"from":[340,-30,0],"to":[360,30,40]}}],
			"transport":[{"id":"table","static":true,"path":{"line":{"from":[0,0,0],"to":[190,0,0]}}},
				{"id":"seat","static":true,"capture":5,"path":{"line":{"from":[100,0,0],"to":[100,0,0]}}},
				{"id":"belt","speed":100,"path":{"line":{"from":[200,0,0],"to":[500,0,0]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"table","at":103},{"id":"feed","type":"placeWorkpiece","transport":"belt","at":30}],
			"terminal":{"connectors":[{"id":"W","type":"wires","pins":[{"pin":"down","drives":"z.extend"},{"pin":"suck","drives":"cup.on"},
				{"pin":"clamp","drives":"clamp.on"},{"pin":"holding","reads":"clamp.holding"}]}]}}`)},
	}, testLayer, stacks, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return New(plan), plan
}

// drop lets a workpiece of a kind fall from a point.
func drop(p *Plant, kind string, at model.Point) int {
	p.nextID++
	p.parts = append(p.parts, part{id: p.nextID, kind: kind, dir: model.Point{X: 1}, fall: &fall{at: at, dir: model.Point{X: 1}}})
	return len(p.parts) - 1
}

// A workpiece dropped 3 mm off the nest falls into it, centred, rather than onto the table
// under it. One dropped 8 mm off, beyond its capture, lands on the table where it falls.
func TestANestCentresWhatFallsNearIt(t *testing.T) {
	for _, c := range []struct {
		off  float64
		onto string
		x    float64
	}{{3, "m.seat", 100}, {8, "m.table", 108}} {
		p, _ := nestCell(t)
		i := drop(p, "base", model.Point{X: 100 + c.off, Z: 30})
		run(p, 0.3, plcio.Image{})
		if w := &p.parts[i]; w.fall != nil || segmentName(p, w) != c.onto || math.Abs(p.world(w).X-c.x) > 1e-9 {
			t.Errorf("dropped %v mm off, it goes onto %s at x %v: %+v", c.off, c.onto, c.x, w)
		}
	}
}

// A suction cup that sets a workpiece down 3 mm off the nest sets it into the nest, centred.
func TestACupSetsAWorkpieceIntoANest(t *testing.T) {
	p, plan := nestCell(t)
	put(t, p, "m.put", "base")
	run(p, 0.5, outputs(t, plan, "down", "suck"))
	run(p, 0.5, outputs(t, plan, "suck"))
	// Down until the workpiece is just above the table, where the cup lets go.
	run(p, 0.14, outputs(t, plan, "down", "suck"))
	run(p, 0.2, plcio.Image{})
	if w := &p.parts[0]; segmentName(p, w) != "m.seat" || math.Abs(p.world(w).X-100) > 1e-9 {
		t.Errorf("set down, it goes into the nest, centred: %+v", w)
	}
}

// A clamp that is on holds a workpiece where it is as its middle comes into it, while the
// belt runs on under it, says that it holds one, and lets it go on once it is off.
func TestAFixtureHoldsAWorkpieceWhereItIs(t *testing.T) {
	p, plan := nestCell(t)
	put(t, p, "m.feed", "base")
	run(p, 2, outputs(t, plan, "clamp"))
	if x := p.world(&p.parts[0]).X; x < 340 || x > 342 || !input(t, p, plan, "holding") {
		t.Fatalf("the clamp holds it as its middle comes in, at x 340: %v", x)
	}
	run(p, 0.5, plcio.Image{})
	if x := p.world(&p.parts[0]).X; x < 380 || input(t, p, plan, "holding") {
		t.Errorf("let go, it runs on: %v", x)
	}
}

// The builder shows where the nest centres a workpiece, and where the clamp holds one.
func TestTheBuilderShowsNestsAndFixtures(t *testing.T) {
	_, plan := nestCell(t)
	want := map[string]model.Point{"Centres a workpiece set down here": {X: 100}, "Holds a workpiece here while it is on": {X: 350}}
	for _, m := range Marks(plan) {
		if at, ok := want[m.Label]; ok && dist(at, m.At) < 1e-9 {
			delete(want, m.Label)
		}
	}
	if len(want) > 0 {
		t.Errorf("the marks show %v", want)
	}
}
