package sim

// A turntable carries what stands on it round with it, on a ring or a round top that is an arc
// with a width, takes over what it rises under and gives it back as it lowers, and a belt on
// it hands on at right angles (ADR 0003, K7).

import (
	"math"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// turntables is a hall of shells 40 mm across:
//   - belt a, 200 mm long and 60 wide, running along x towards ring, a turntable whose ring of
//     radius 150 and 60 wide turns by 90° about the origin, 90°/s;
//   - table k, 300 mm long and 60 wide, along x at y 600, with a round top 200 mm across under
//     the middle of it, 5 mm lower, which rises 15 mm and turns by 90°;
//   - belt c along x at y 1000, which runs into turn, a belt 60 mm long on a plate that turns
//     by 90°, and belt d, which leads off along y 40 mm from the middle of that plate.
func turntables(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-forms","modules":[
			{"id":"ring","module":"ring"},{"id":"a","module":"belt","at":[-300,-150,0]},
			{"id":"k","module":"table","at":[0,600,0]},{"id":"top","module":"top","at":[150,600,-5]},
			{"id":"c","module":"belt","at":[0,1000,0]},{"id":"turn","module":"turner","at":[240,1000,0]},{"id":"d","module":"belt","at":[240,1040,0],"rotateZ":90}]}`)},
		"modules/belt/module.json": {Data: []byte(`{"format":2,"id":"belt","version":1,"name":"Belt",
			"devices":[{"type":"logic","id":"run","expr":"1"}],
			"transport":[{"id":"surface","open":true,"width":60,"drive":"run.on","speed":100,"path":{"line":{"from":[0,0,0],"to":[200,0,0]}}}],
			"actions":[{"id":"start","type":"placeWorkpiece","transport":"surface","at":30}]}`)},
		"modules/table/module.json": {Data: []byte(`{"format":2,"id":"table","version":1,"name":"Table",
			"transport":[{"id":"top","static":true,"width":60,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"top","at":200}]}`)},
		"modules/ring/module.json": {Data: []byte(`{"format":2,"id":"ring","version":1,"name":"Ring",
			"model":[{"name":"plate","position":[0,0,0]}],
			"joints":[{"node":"plate","type":"revolute","axis":[0,0,1],"range":[0,90],"driver":"turn.position"}],
			"devices":[{"type":"cylinder","id":"turn","valve":"monostable","rest":"retracted","stroke":90,"speed":90}],
			"transport":[{"id":"ring","static":true,"width":60,"node":"plate","path":{"arc":{"center":[0,0],"radius":150,"start":0,"sweep":360}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"ring","at":0}]}`)},
		"modules/top/module.json": {Data: []byte(`{"format":2,"id":"top","version":1,"name":"Top",
			"model":[{"name":"lift","position":[0,0,0],"children":[{"name":"plate","position":[0,0,0]}]}],
			"joints":[{"node":"lift","type":"prismatic","axis":[0,0,1],"range":[0,15],"driver":"up.position"},
				{"node":"plate","type":"revolute","axis":[0,0,1],"range":[0,90],"driver":"turn.position"}],
			"devices":[{"type":"cylinder","id":"up","valve":"monostable","rest":"retracted","stroke":15,"speed":150},
				{"type":"cylinder","id":"turn","valve":"monostable","rest":"retracted","stroke":90,"speed":180}],
			"transport":[{"id":"top","static":true,"width":100,"node":"plate","path":{"arc":{"center":[0,0],"radius":50,"start":0,"sweep":360}}}]}`)},
		"modules/turner/module.json": {Data: []byte(`{"format":2,"id":"turner","version":1,"name":"Turner",
			"model":[{"name":"plate","position":[0,0,0]}],
			"joints":[{"node":"plate","type":"revolute","axis":[0,0,1],"range":[0,90],"driver":"turn.position"}],
			"devices":[{"type":"cylinder","id":"turn","valve":"monostable","rest":"retracted","stroke":90,"speed":180},
				{"type":"cylinder","id":"roll","valve":"monostable","rest":"retracted","stroke":1,"speed":1000}],
			"transport":[{"id":"top","open":true,"width":60,"node":"plate","drive":"roll.extend","speed":100,"path":{"line":{"from":[-30,0,0],"to":[30,0,0]}}}]}`)},
	}, testLayer, forms, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return New(plan), plan
}

// nearXY reports whether a point is within 1 mm of x and y.
func nearXY(at model.Point, x, y float64) bool { return math.Hypot(at.X-x, at.Y-y) < 1 }

// A shell set onto the ring and one that belt a runs onto it both go round by 90° about its
// middle as it turns.
func TestARingCarriesWhatStandsOnItRound(t *testing.T) {
	p, plan := turntables(t)
	put(t, p, "ring.put", "shell")
	put(t, p, "a.start", "shell")
	run(p, 2.5, plcio.Image{})
	before := p.Workpieces()
	if on(p, 1) != "ring" {
		t.Fatalf("belt a runs the shell onto the ring: %+v", before)
	}
	set(t, p, plan, "ring.turn.extend", 1)
	run(p, 1.5, plcio.Image{})
	for i, w := range p.Workpieces() {
		if b := before[i].At; on(p, i) != "ring" || !nearXY(w.At, -b.Y, b.X) {
			t.Errorf("shell %d goes round from %+v to %+v", i, b, w.At)
		}
	}
	if p.FellOff() != 0 || len(p.Collisions()) != 0 {
		t.Errorf("none is lost or hits anything: %d, %v", p.FellOff(), p.Collisions())
	}
}

// The round top under table k rises under a shell 50 mm from its middle, takes it over and
// turns it round by 90°, off the table, where it keeps it as it lowers. Turned back, it gives
// it back to the table as it lowers again.
func TestARisingTurntableTakesOverAndGivesBack(t *testing.T) {
	p, plan := turntables(t)
	put(t, p, "k.put", "shell")
	step := func(cylinder string, on float64) {
		set(t, p, plan, "top."+cylinder+".extend", on)
		run(p, 0.6, plcio.Image{})
	}
	step("up", 1)
	if on(p, 0) != "top" {
		t.Fatalf("risen, the top takes the shell over: on %q", on(p, 0))
	}
	step("turn", 1)
	step("up", 0)
	if w := p.Workpieces()[0]; on(p, 0) != "top" || !nearXY(w.At, 150, 650) || math.Abs(w.At.Z+5) > 1e-6 {
		t.Errorf("turned off the table, it stays on the top as it lowers: on %q at %+v", on(p, 0), w.At)
	}
	step("up", 1)
	step("turn", 0)
	step("up", 0)
	if w := p.Workpieces()[0]; on(p, 0) != "k" || !nearXY(w.At, 200, 600) || w.At.Z != 0 {
		t.Errorf("turned back over the table, it gives it back as it lowers: on %q at %+v", on(p, 0), w.At)
	}
}

// Belt c runs a shell onto the belt of the turner, which turns with it by 90° and runs it off
// onto belt d at right angles.
func TestABeltOnATurntableHandsOnAtRightAngles(t *testing.T) {
	p, plan := turntables(t)
	put(t, p, "c.start", "shell")
	run(p, 2, plcio.Image{})
	set(t, p, plan, "turn.roll.extend", 1)
	run(p, 0.4, plcio.Image{})
	set(t, p, plan, "turn.roll.extend", 0)
	run(p, 0.1, plcio.Image{})
	if w := p.Workpieces()[0]; on(p, 0) != "turn" || !nearXY(w.At, 240, 1000) {
		t.Fatalf("the shell stops in the middle of the turner: on %q at %+v", on(p, 0), w.At)
	}
	set(t, p, plan, "turn.turn.extend", 1)
	run(p, 0.6, plcio.Image{})
	set(t, p, plan, "turn.roll.extend", 1)
	run(p, 1, plcio.Image{})
	if w := p.Workpieces()[0]; on(p, 0) != "d" || math.Abs(w.At.X-240) > 1e-6 || w.At.Y < 1100 {
		t.Errorf("it runs off onto belt d: on %q at %+v", on(p, 0), w.At)
	}
	if p.FellOff() != 0 || len(p.Collisions()) != 0 {
		t.Errorf("none is lost or hits anything: %d, %v", p.FellOff(), p.Collisions())
	}
}
