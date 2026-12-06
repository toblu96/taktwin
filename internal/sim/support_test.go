package sim

// Transports with a width carry a workpiece wherever it is across them, and the surface under
// a workpiece decides where it goes when it leaves one (ADR 0003, K7 to K9).

import (
	"math"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// yard is a set of transports 60 mm wide, with shells 40 mm across from the forms set:
//   - belts a and b in a row with a gap of 20 mm, and a2 and b2 with one of 60 mm
//   - belt c, which ends 20 mm before the middle of belt d, across it at right angles
//   - belt e, with a guide at 45° over it that leads to belt f beside it, 20 mm apart
//   - table g, with a blade beside it that shoves across it, and table h beside it, 10 mm lower
//   - table k, with a lift 40 mm wide under its middle that rises 15 mm
//   - belts a3 and b3 in a row with a gap of 24 mm, and a4 and b4 the same, running back
//   - table m, with a wedge beside it that pushes at 45° and a rail 3 mm past where a
//     workpiece in its middle reaches, and table n with a wedge and no rail
//   - belt o, 40 mm up, ending over table q across it, with a kerb 10 mm high along q
func yard(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-forms","modules":[
			{"id":"a","module":"belt","at":[0,0,0]},{"id":"b","module":"belt","at":[320,0,0]},
			{"id":"a2","module":"belt","at":[0,200,0]},{"id":"b2","module":"belt","at":[360,200,0]},
			{"id":"c","module":"belt","at":[0,400,0]},{"id":"d","module":"belt","at":[320,250,0],"rotateZ":90},
			{"id":"e","module":"belt","at":[0,700,0]},{"id":"f","module":"belt","at":[0,780,0]},{"id":"guide","module":"guide","at":[160,700,0],"rotateZ":45},
			{"id":"g","module":"table","at":[0,1000,20]},{"id":"h","module":"table","at":[0,1060,10]},{"id":"blade","module":"blade","at":[0,1000,20]},
			{"id":"k","module":"table","at":[0,1300,0]},{"id":"lift","module":"lift","at":[150,1300,0]},
			{"id":"a3","module":"belt","at":[0,1500,0]},{"id":"b3","module":"belt","at":[324,1500,0]},
			{"id":"a4","module":"back","at":[0,1600,0]},{"id":"b4","module":"back","at":[324,1600,0]},
			{"id":"m","module":"table","at":[0,1800,20]},{"id":"wedge","module":"wedge","at":[0,1800,20]},{"id":"rail","module":"guide","at":[150,1826,20]},
			{"id":"n","module":"table","at":[0,2000,20]},{"id":"wedge2","module":"wedge","at":[0,2000,20]},
			{"id":"o","module":"belt","at":[0,2300,40]},{"id":"q","module":"table","at":[320,2150,0],"rotateZ":90},{"id":"kerb","module":"kerb","at":[318,2300,0]}]}`)},
		"modules/kerb/module.json": {Data: []byte(`{"format":2,"id":"kerb","version":1,"name":"Kerb",
			"devices":[{"type":"solid","id":"kerb","label":"Kerb","box":{"from":[-4,-100,0],"to":[4,100,10]}}]}`)},
		"modules/wedge/module.json": {Data: []byte(`{"format":2,"id":"wedge","version":1,"name":"Wedge",
			"model":[{"name":"slide","position":[150,-30,0]}],
			"joints":[{"node":"slide","type":"prismatic","axis":[0,1,0],"range":[0,40],"driver":"push.position"}],
			"devices":[{"type":"cylinder","id":"push","valve":"monostable","rest":"retracted","stroke":40,"speed":100},
				{"type":"solid","id":"wedge","label":"Wedge","node":"slide","shoves":true,"box":{"from":[-30,-60,0],"to":[30,0,30]},
					"outline":[[-30,-60],[30,-60],[-30,0]]}]}`)},
		"modules/back/module.json": {Data: []byte(`{"format":2,"id":"back","version":1,"name":"Back",
			"devices":[{"type":"logic","id":"run","expr":"1"},{"type":"logic","id":"halt","expr":"0"}],
			"transport":[{"id":"surface","open":true,"width":60,"drive":"halt.on","reverse":"run.on","speed":100,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}],
			"actions":[{"id":"start","type":"placeWorkpiece","transport":"surface","at":30}]}`)},
		"modules/belt/module.json": {Data: []byte(`{"format":2,"id":"belt","version":1,"name":"Belt",
			"devices":[{"type":"logic","id":"run","expr":"1"}],
			"transport":[{"id":"surface","open":true,"width":60,"drive":"run.on","speed":100,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"surface","at":200},{"id":"start","type":"placeWorkpiece","transport":"surface","at":30}]}`)},
		"modules/table/module.json": {Data: []byte(`{"format":2,"id":"table","version":1,"name":"Table",
			"transport":[{"id":"top","static":true,"width":60,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"top","at":150}]}`)},
		"modules/guide/module.json": {Data: []byte(`{"format":2,"id":"guide","version":1,"name":"Guide",
			"devices":[{"type":"solid","id":"rail","label":"Guide","box":{"from":[-70.7,-3,0],"to":[70.7,3,40]}}]}`)},
		"modules/blade/module.json": {Data: []byte(`{"format":2,"id":"blade","version":1,"name":"Blade",
			"model":[{"name":"slide","position":[150,-40,0]}],
			"joints":[{"node":"slide","type":"prismatic","axis":[0,1,0],"range":[0,80],"driver":"push.position"}],
			"devices":[{"type":"cylinder","id":"push","valve":"monostable","rest":"retracted","stroke":80,"speed":200},
				{"type":"solid","id":"blade","label":"Blade","node":"slide","shoves":true,"box":{"from":[-25,-5,0],"to":[25,0,30]}}]}`)},
		"modules/lift/module.json": {Data: []byte(`{"format":2,"id":"lift","version":1,"name":"Lift",
			"model":[{"name":"deck","position":[0,0,-5]}],
			"joints":[{"node":"deck","type":"prismatic","axis":[0,0,1],"range":[0,20],"driver":"up.position"}],
			"devices":[{"type":"cylinder","id":"up","valve":"monostable","rest":"retracted","stroke":20,"speed":100}],
			"transport":[{"id":"deck","static":true,"width":40,"node":"deck","path":{"line":{"from":[-30,0,0],"to":[30,0,0]}}}]}`)},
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

// on is the module whose transport a workpiece is on, or "" while it falls.
func on(p *Plant, i int) string {
	if p.parts[i].fall != nil {
		return ""
	}
	return root(p.segments[p.parts[i].seg].Name)
}

// drive switches a cylinder's valve.
func drive(t *testing.T, p *Plant, plan *model.Plan, cylinder string, extend bool) {
	t.Helper()
	for i, name := range plan.States {
		if name == cylinder+".extend" {
			if err := p.SetPin(i, extend); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("no cylinder %s", cylinder)
}

// A workpiece 40 mm across bridges a gap of 20 mm between two belts, as its footprint still
// rests on the next one, but falls into one of 60 mm.
func TestAWorkpieceBridgesAGapNarrowerThanItself(t *testing.T) {
	p, _ := yard(t)
	narrow, wide := put(t, p, "a.put", "shell"), put(t, p, "a2.put", "shell")
	for range int(1.5 / dt) {
		p.Step(dt, plcio.Image{})
		if len(p.parts) <= narrow || p.parts[narrow].fall != nil {
			t.Fatal("it does not fall into a gap of 20 mm")
		}
	}
	if on(p, narrow) != "b" || !near(p.parts[narrow].across, 0) {
		t.Errorf("over a gap of 20 mm it goes onto b, not %q", on(p, narrow))
	}
	if len(p.parts) > wide && p.parts[wide].fall == nil || len(p.parts) == 1 && p.FellOff() != 1 {
		t.Errorf("into a gap of 60 mm it falls: %d lost, %+v", p.FellOff(), p.parts)
	}
}

// Over a gap shorter than 25 mm straight ahead, a workpiece crosses onto the next belt even
// where its footprint does not reach it, running forward or back, as between the belts of two
// stations side by side, and as it does between belts without a width.
func TestAWorkpieceCrossesAShortGapEitherWay(t *testing.T) {
	p, _ := yard(t)
	forward, back := put(t, p, "a3.put", "shell"), put(t, p, "b4.start", "shell")
	for range int(2 / dt) {
		p.Step(dt, plcio.Image{})
		if len(p.parts) < 2 || p.parts[forward].fall != nil || p.parts[back].fall != nil {
			t.Fatalf("neither falls into the gap of 24 mm: %d lost, %+v", p.FellOff(), p.parts)
		}
	}
	if on(p, forward) != "b3" || on(p, back) != "a4" {
		t.Errorf("they cross onto b3 and back onto a4, not %q and %q", on(p, forward), on(p, back))
	}
}

// A belt's before says whether another one takes workpieces over at its start, as it runs
// back: one less than 25 mm before it does, one 60 mm before it does not, and nothing does
// before the first of a row.
func TestABeltKnowsWhetherOneTakesOverAtItsStart(t *testing.T) {
	p, plan := yard(t)
	p.Step(dt, plcio.Image{})
	for belt, want := range map[string]float64{"b": 1, "b4": 1, "b2": 0, "a": 0, "a4": 0} {
		if got := state(t, p, plan, belt+".surface.before"); got != want {
			t.Errorf("%s.surface.before is %v, not %v", belt, got, want)
		}
	}
}

// A belt that ends beside another one at right angles hands its workpieces over that one's
// side: they go on along it where they arrived across it, 20 mm off its middle, give or take
// how far a step takes them past the end.
func TestABeltHandsOverTheSideOfOneAcrossIt(t *testing.T) {
	p, _ := yard(t)
	i := put(t, p, "c.put", "shell")
	run(p, 1.2, plcio.Image{})
	if on(p, i) != "d" || math.Abs(p.parts[i].across-20) > 0.5 {
		t.Fatalf("it goes onto d, 20 mm to the left of its middle, not onto %q at %v", on(p, i), p.parts[i].across)
	}
	before := p.parts[i].s
	run(p, 0.5, plcio.Image{})
	if c := p.world(&p.parts[i]); math.Abs(c.X-300) > 0.5 || p.parts[i].s <= before {
		t.Errorf("it runs along d where it arrived, at x 300, not %v", c)
	}
}

// A guide at 45° over a belt steers a workpiece across it as the belt carries it on, off its
// side and over the gap of 20 mm onto the belt beside it, as its footprint reaches that one.
func TestAGuideSteersAWorkpieceOntoTheBeltBeside(t *testing.T) {
	p, _ := yard(t)
	i := put(t, p, "e.start", "shell")
	run(p, 2.2, plcio.Image{})
	if on(p, i) != "f" {
		t.Fatalf("the guide steers it onto f, not %q at %+v", on(p, i), p.world(&p.parts[i]))
	}
	if len(p.Hits()) > 0 {
		t.Errorf("running along a guide is no collision: %v", p.Hits())
	}
}

// A blade that shoves pushes a workpiece across a table and off its side, and it lands on
// the table beside it, 10 mm lower, where it fell.
func TestABladeShovesAWorkpieceOffTheSide(t *testing.T) {
	p, plan := yard(t)
	i := put(t, p, "g.put", "shell")
	drive(t, p, plan, "blade.push", true)
	run(p, 1, plcio.Image{})
	if on(p, i) != "h" {
		t.Fatalf("it lands on h, not on %q at %+v", on(p, i), p.world(&p.parts[i]))
	}
	if c := p.world(&p.parts[i]); c.Y < 1040 || !near(c.Z, 10) {
		t.Errorf("it is on h past g's side, at %+v", c)
	}
	if len(p.Hits()) > 0 {
		t.Errorf("a blade that shoves pushes, it does not collide: %v", p.Hits())
	}
}

// A blade pushes a workpiece straight out of its face, also one in front of its end rather
// than its middle.
func TestABladePushesStraightOutOfItsFace(t *testing.T) {
	p, plan := yard(t)
	i := put(t, p, "g.put", "shell")
	p.parts[i].s += 20
	drive(t, p, plan, "blade.push", true)
	run(p, 1, plcio.Image{})
	if c := p.world(&p.parts[i]); on(p, i) != "h" || math.Abs(c.X-170) > 0.5 {
		t.Errorf("it lands on h where it stood along the blade, at x 170, not on %q at %+v", on(p, i), c)
	}
}

// A wedge pushes a workpiece away from its slanted face, not out of the nearest side of the box
// around it, so it goes on along the table as much as across it.
func TestAWedgePushesAwayFromItsSlantedFace(t *testing.T) {
	p, plan := yard(t)
	i := put(t, p, "n.put", "shell")
	drive(t, p, plan, "wedge2.push", true)
	run(p, 1, plcio.Image{})
	moved := p.world(&p.parts[i])
	if dx, dy := moved.X-150, moved.Y-2000; dx < 3 || math.Abs(dx-dy) > 0.5 {
		t.Errorf("it goes on at 45°, not by %.2f along and %.2f across", dx, dy)
	}
}

// A workpiece pushed towards a rail is not pushed into it: it slides along the rail instead,
// within a step of the push.
func TestAWorkpieceIsNotPushedIntoARail(t *testing.T) {
	p, plan := yard(t)
	i := put(t, p, "m.put", "shell")
	rail := &plan.Solids[solidNamed(plan, "rail.rail")]
	drive(t, p, plan, "wedge.push", true)
	for range 500 {
		p.Step(0.002, plcio.Image{})
		if gap := p.gapOf(rail, &p.parts[i]); gap < -touching {
			t.Fatalf("it is pushed %.2f mm into the rail, at %+v", -gap, p.world(&p.parts[i]))
		}
	}
	if c := p.world(&p.parts[i]); c.X < 154 || c.Y < 1802.75 {
		t.Errorf("it slides along the rail, at %+v", c)
	}
	if len(p.Hits()) > 0 {
		t.Errorf("the wedge pushes it, it does not collide: %v", p.Hits())
	}
}

// A workpiece that comes down partly on a kerb beside a table slides off it onto the table.
func TestAWorkpieceLandsClearOfASolid(t *testing.T) {
	p, plan := yard(t)
	i := put(t, p, "o.put", "shell")
	run(p, 3, plcio.Image{})
	if on(p, i) != "q" {
		t.Fatalf("it lands on q, not on %q at %+v", on(p, i), p.world(&p.parts[i]))
	}
	if gap := p.gapOf(&plan.Solids[solidNamed(plan, "kerb.kerb")], &p.parts[i]); gap < -touching {
		t.Errorf("it lands %.2f mm into the kerb, at %+v", -gap, p.world(&p.parts[i]))
	}
}

// A lift that rises under a workpiece takes it up with it, and gives it back to the table as
// it lowers again.
func TestALiftTakesAWorkpieceUpAndGivesItBack(t *testing.T) {
	p, plan := yard(t)
	i := put(t, p, "k.put", "shell")
	drive(t, p, plan, "lift.up", true)
	run(p, 0.5, plcio.Image{})
	if on(p, i) != "lift" || !near(math.Round(p.world(&p.parts[i]).Z*1000)/1000, 15) {
		t.Fatalf("the lift has it 15 mm up, not %q at %+v", on(p, i), p.world(&p.parts[i]))
	}
	drive(t, p, plan, "lift.up", false)
	run(p, 0.5, plcio.Image{})
	if on(p, i) != "k" || !near(p.world(&p.parts[i]).Z, 0) {
		t.Errorf("lowered, it is back on the table, not %q at %+v", on(p, i), p.world(&p.parts[i]))
	}
}

// Where a point is over an arc with a width: how far along it and to the left of its middle.
func TestAPointOverAnArc(t *testing.T) {
	left := model.SegmentPlan{Arc: true, Radius: 100, Start: 0, Sweep: math.Pi / 2, Width: 40, Length: 50 * math.Pi}
	right := left
	right.Sweep = -math.Pi / 2
	at := model.Point{X: 90 * math.Cos(math.Pi/4), Y: 90 * math.Sin(math.Pi/4)}
	if s, across, _, ok := onSurface(&left, at); !ok || !near(s, 25*math.Pi) || !near(across, 10) {
		t.Errorf("halfway round a left turn, 10 mm in is 10 mm to the left: %v %v %v", s, across, ok)
	}
	if c := onPath(&left, 25*math.Pi, 10); !near(c.X, at.X) || !near(c.Y, at.Y) {
		t.Errorf("and back: %+v", c)
	}
	below := model.Point{X: 90 * math.Cos(-math.Pi/4), Y: 90 * math.Sin(-math.Pi/4)}
	if s, across, _, ok := onSurface(&right, below); !ok || !near(s, 25*math.Pi) || !near(across, -10) {
		t.Errorf("halfway round a right turn, 10 mm in is 10 mm to the right: %v %v %v", s, across, ok)
	}
	if _, _, _, ok := onSurface(&left, model.Point{X: 70 * math.Cos(math.Pi/4), Y: 70 * math.Sin(math.Pi/4)}); ok {
		t.Error("30 mm in is beside it")
	}
}

// The builder shows these handovers as the simulation makes them: over the gap of 20 mm,
// over the side of the belt across the end, and off the end into the gap of 60 mm.
func TestTheBuilderShowsHandoversBySupport(t *testing.T) {
	_, plan := yard(t)
	paths := Paths(plan)
	for _, w := range []struct{ owner, how, onto string }{{"a", "gap", "b"}, {"c", "corner", "d"}, {"a2", "falls", ""}, {"a3", "gap", "b3"}} {
		hs := pathOf(t, paths, w.owner).Handovers
		if len(hs) != 1 || hs[0].How != w.how || hs[0].Onto != w.onto {
			t.Errorf("%s hands on %s to %q: %+v", w.owner, w.how, w.onto, hs)
		}
	}
}
