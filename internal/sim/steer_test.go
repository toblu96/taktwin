package sim

// Solids over transports with a width steer workpieces across them, slide them along their
// faces, and let them go onto the surfaces beside (ADR 0003, K8 and K9).

import (
	"math"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// steering is a set of transports with shells 40 mm across from the forms set:
//   - belt a, with a wall at 70° across it and a table beside it 10 mm lower, and belt b
//     the same with a smooth wall that steers up to 80°
//   - a broad belt c, 200 mm wide and fast, with a channel at 45° over it, 0.2 mm wider
//     than a shell
//   - table d with a blade that shoves across it, and table e 6 mm beyond its side, 7 mm lower
//   - belt f, which ends over the start of belt g, 8 mm lower
//   - belt h, with a guide at 45° that steers onto belt k, 44 mm wide, which starts 10 mm
//     beyond the side of h and runs away from it, with a rail along its side that h's
//     workpieces run into
func steering(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-forms","modules":[
			{"id":"a","module":"belt","at":[0,0,20]},{"id":"wall","module":"wall","at":[200,0,20],"rotateZ":70},{"id":"ta","module":"table","at":[0,60,10]},
			{"id":"b","module":"belt","at":[0,300,20]},{"id":"smooth","module":"smooth","at":[200,300,20],"rotateZ":70},{"id":"tb","module":"table","at":[0,360,10]},
			{"id":"c","module":"broad","at":[0,800,20]},
			{"id":"low","module":"rail","at":[173.7,790.5,20],"rotateZ":45,"params":{"half":50}},
			{"id":"high","module":"rail","at":[162.4,844.5,20],"rotateZ":45,"params":{"half":30}},
			{"id":"d","module":"table","at":[0,1200,40]},{"id":"blade","module":"blade","at":[0,1200,40]},{"id":"e","module":"table","at":[0,1266,33]},
			{"id":"f","module":"belt","at":[0,1500,28]},{"id":"g","module":"belt","at":[280,1500,20]},
			{"id":"h","module":"belt","at":[0,1800,20]},{"id":"guide","module":"rail","at":[240,1790,20],"rotateZ":45,"params":{"half":70.7}},
			{"id":"k","module":"narrow","at":[250,1840,20],"rotateZ":90},{"id":"kerb","module":"rail","at":[275,1902,20],"rotateZ":90,"params":{"half":70.7}}]}`)},
		"modules/wall/module.json": {Data: []byte(`{"format":2,"id":"wall","version":1,"name":"Wall",
			"devices":[{"type":"solid","id":"wall","label":"Wall","box":{"from":[-35,-3,0],"to":[35,3,40]}}]}`)},
		"modules/smooth/module.json": {Data: []byte(`{"format":2,"id":"smooth","version":1,"name":"Smooth wall",
			"devices":[{"type":"solid","id":"wall","label":"Smooth wall","steers":80,"box":{"from":[-35,-3,0],"to":[35,3,40]}}]}`)},
		"modules/rail/module.json": {Data: []byte(`{"format":2,"id":"rail","version":1,"name":"Rail","parameters":[{"id":"half","default":50}],
			"devices":[{"type":"solid","id":"rail","label":"Rail","box":{"from":["-half",-3,0],"to":["half",3,40]}}]}`)},
		"modules/belt/module.json": {Data: []byte(`{"format":2,"id":"belt","version":1,"name":"Belt",
			"devices":[{"type":"logic","id":"run","expr":"1"}],
			"transport":[{"id":"surface","open":true,"width":60,"drive":"run.on","speed":100,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}],
			"actions":[{"id":"start","type":"placeWorkpiece","transport":"surface","at":30},{"id":"end","type":"placeWorkpiece","transport":"surface","at":250}]}`)},
		"modules/narrow/module.json": {Data: []byte(`{"format":2,"id":"narrow","version":1,"name":"Narrow belt",
			"devices":[{"type":"logic","id":"run","expr":"1"}],
			"transport":[{"id":"surface","open":true,"width":44,"drive":"run.on","speed":100,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}]}`)},
		"modules/broad/module.json": {Data: []byte(`{"format":2,"id":"broad","version":1,"name":"Broad belt",
			"devices":[{"type":"logic","id":"run","expr":"1"}],
			"transport":[{"id":"surface","open":true,"width":200,"drive":"run.on","speed":300,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}],
			"actions":[{"id":"start","type":"placeWorkpiece","transport":"surface","at":30}]}`)},
		"modules/table/module.json": {Data: []byte(`{"format":2,"id":"table","version":1,"name":"Table",
			"transport":[{"id":"top","static":true,"width":60,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"top","at":150}]}`)},
		"modules/blade/module.json": {Data: []byte(`{"format":2,"id":"blade","version":1,"name":"Blade",
			"model":[{"name":"slide","position":[150,-40,0]}],
			"joints":[{"node":"slide","type":"prismatic","axis":[0,1,0],"range":[0,80],"driver":"push.position"}],
			"devices":[{"type":"cylinder","id":"push","valve":"monostable","rest":"retracted","stroke":80,"speed":200},
				{"type":"solid","id":"blade","label":"Blade","node":"slide","shoves":true,"box":{"from":[-25,-5,0],"to":[25,0,30]}}]}`)},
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

// A wall at 70° across a belt stops a workpiece, as it is steeper than the 60° a solid
// steers at. The same wall made smooth, which steers up to 80°, steers it off the side of
// the belt onto the table beside it.
func TestASolidSteersUpToItsOwnAngle(t *testing.T) {
	p, plan := steering(t)
	if got := math.Atan(plan.Solids[solidNamed(plan, "smooth.wall")].Steer) * 180 / math.Pi; math.Abs(got-80) > 1e-9 {
		t.Errorf("the smooth wall steers up to %g°, want 80°", got)
	}
	rough := put(t, p, "a.start", "shell")
	smooth := put(t, p, "b.start", "shell")
	run(p, 4, plcio.Image{})
	if c := p.world(&p.parts[rough]); on(p, rough) != "a" || c.X > 200 {
		t.Errorf("the wall at 70° stops it on a, not on %q at %+v", on(p, rough), c)
	}
	if on(p, smooth) != "tb" {
		t.Errorf("the smooth wall steers it onto the table beside, not onto %q at %+v", on(p, smooth), p.world(&p.parts[smooth]))
	}
	if len(p.Hits()) > 0 {
		t.Errorf("running into a wall is no collision: %v", p.Hits())
	}
}

// A belt carries a workpiece through a channel at 45° across it, only 0.2 mm wider than the
// workpiece. No move across clears both its walls as far as the belt carries it in a step,
// so the workpiece slides along them instead, and comes out at the far end.
func TestAWorkpieceSlidesAlongANarrowChannel(t *testing.T) {
	p, plan := steering(t)
	i := put(t, p, "c.start", "shell")
	walls := []*model.SolidPlan{&plan.Solids[solidNamed(plan, "low.rail")], &plan.Solids[solidNamed(plan, "high.rail")]}
	for range 350 {
		p.Step(dt, plcio.Image{})
		for _, w := range walls {
			if gap := p.gapOf(w, &p.parts[i]); gap < -touching {
				t.Fatalf("it is %.2f mm into %s, at %+v", -gap, w.Name, p.world(&p.parts[i]))
			}
		}
	}
	if c := p.world(&p.parts[i]); c.Y < 845 {
		t.Errorf("it comes out of the channel's far end, across the belt, not at %+v", c)
	}
}

// A blade pushes a workpiece off the side of a table, and its footprint reaches a table 6 mm
// beyond that side and 7 mm lower: it tips onto that one rather than falling past it.
func TestAWorkpieceTipsOntoALowerSurfaceBeyondAGap(t *testing.T) {
	p, plan := steering(t)
	i := put(t, p, "d.put", "shell")
	drive(t, p, plan, "blade.push", true)
	fell := false
	for range 500 {
		p.Step(dt, plcio.Image{})
		fell = fell || p.parts[i].fall != nil
	}
	if on(p, i) != "e" || fell {
		t.Errorf("it tips onto e without a fall, not onto %q at %+v", on(p, i), p.world(&p.parts[i]))
	}
}

// A belt that ends over the start of another one 8 mm lower hands its workpieces over without
// a fall.
func TestABeltHandsOverToOneAStepLower(t *testing.T) {
	p, _ := steering(t)
	i := put(t, p, "f.end", "shell")
	for range 1000 {
		p.Step(dt, plcio.Image{})
		if p.parts[i].fall != nil {
			t.Fatalf("it falls at %+v", p.world(&p.parts[i]))
		}
	}
	if on(p, i) != "g" {
		t.Errorf("it goes on along g, not on %q at %+v", on(p, i), p.world(&p.parts[i]))
	}
}

// A guide steers a workpiece across a belt towards one that starts 10 mm beyond its side and
// runs away from it, as at the corner of two conveyors. The rail of that one stops the first
// belt carrying the workpiece on, but as soon as its middle is past the side, the belt it
// rests on with the rest of its footprint takes it over, its middle still short of its start,
// and carries it away.
func TestABeltBeyondASideTakesOverAWorkpiecePressedAgainstItsRail(t *testing.T) {
	p, _ := steering(t)
	i := put(t, p, "h.start", "shell")
	run(p, 3, plcio.Image{})
	if c := p.world(&p.parts[i]); on(p, i) != "k" || c.Y < 1900 {
		t.Errorf("k takes it over and carries it away, not %q at %+v", on(p, i), c)
	}
	if len(p.Hits()) > 0 {
		t.Errorf("running along a guide and a rail is no collision: %v", p.Hits())
	}
}
