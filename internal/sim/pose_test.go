package sim

// A round workpiece set down turned on its side lies so, and one that tips over an edge lands
// in the pose it turned nearest to: on its side, upside down, or for a flat one on its base
// (ADR 0003, K12).

import (
	"math"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// A cup set down by the wrist turned to 90° lies on its side on the table, its axis along -y
// as the wrist turned it, as high as it is across and as long as it is high over the floor. A
// beam from above sees its round side, and a gripper that takes it again holds it lying.
func TestACupSetDownTurnedLiesOnItsSide(t *testing.T) {
	p, plan := turnCell(t)
	put(t, p, "m.put", "cup")
	pickAndTurn(t, p, plan, 1)
	set(t, p, plan, "m.cup.on", 0)
	run(p, 0.5, plcio.Image{})
	w, view := &p.parts[0], p.Workpieces()[0]
	if !w.side || view.On != "m.table" || math.Abs(p.world(w).Z-100) > 1e-6 || math.Abs(view.Up.Y+1) > 1e-6 {
		t.Fatalf("it lies on its side on the table, pointing along -y: %+v", view)
	}
	mid := p.world(w)
	if math.Abs(view.At.Y-(mid.Y+12.5)) > 1e-6 || math.Abs(view.At.Z-120) > 1e-6 {
		t.Errorf("it is drawn from the middle of its base, 12.5 mm along +y and 20 mm up: %+v and %+v", view.At, mid)
	}
	if f := p.footOf(w); f.round() || math.Abs(f.a-12.5) > 1e-6 || math.Abs(f.b-20) > 1e-6 || p.heightOf(w) != 40 {
		t.Errorf("it covers 25 mm along its axis and 40 across, and is 40 high: %+v, %v", f, p.heightOf(w))
	}
	if top, ok := p.topAt(w, mid.X, mid.Y); !ok || math.Abs(top-140) > 1e-6 {
		t.Errorf("from above, its round side is 40 mm up over its axis: %v", top)
	}
	if top, ok := p.topAt(w, mid.X+16, mid.Y); !ok || math.Abs(top-132) > 1e-6 {
		t.Errorf("and 32 mm up 16 mm to the side of it: %v", top)
	}
	if _, ok := p.cavityIn(w, -1); ok {
		t.Error("on its side, nothing is filled into it")
	}
	p.take(1, 0, -1)
	if held := p.Workpieces()[0]; held.On != "" || math.Abs(held.Up.Y+1) > 1e-6 || math.Abs(held.At.Y-view.At.Y) > 1e-6 || math.Abs(held.At.Z-view.At.Z) > 1e-6 {
		t.Errorf("taken again, it is held lying as it lay: %+v, %+v", held, view)
	}
}

// edgeCell is a tray 300 mm wide along x at y 250, 20 mm up, with two tables beside it whose
// edges are at y 100: a low one 100 mm up from x 0 to 600, and a high one 700 mm up from x 800
// to 1400. Grippers hold still over each just beyond its edge, at y 110, 25 mm above it.
func edgeCell(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-stacks","modules":[{"id":"m","module":"edges"}]}`)},
		"modules/edges/module.json": {Data: []byte(`{"format":2,"id":"edges","version":1,"name":"Edges",
			"model":[{"name":"lowTip","position":[300,110,125]},{"name":"highTip","position":[1100,110,725]}],
			"devices":[{"type":"gripper","id":"low","tip":"lowTip","reach":4},{"type":"gripper","id":"high","tip":"highTip","reach":4}],
			"transport":[{"id":"tray","static":true,"width":300,"path":{"line":{"from":[0,250,20],"to":[1400,250,20]}}},
				{"id":"low","static":true,"width":200,"path":{"line":{"from":[0,0,100],"to":[600,0,100]}}},
				{"id":"high","static":true,"width":200,"path":{"line":{"from":[800,0,700],"to":[1400,0,700]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"low","at":300}]}`)},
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

// tipOver lets gripper g set a workpiece of a kind down with its base 25 mm under its tip, just
// beyond the edge of its table, and run until it has landed.
func tipOver(t *testing.T, p *Plant, plan *model.Plan, g int, kind string) *part {
	t.Helper()
	put(t, p, "m.put", kind)
	i := len(p.parts) - 1
	p.take(g, i, -1)
	p.parts[i].off = p.frames[g].from(model.Point{Z: -25})
	name := []string{"m.low.on", "m.high.on"}[g]
	set(t, p, plan, name, 1)
	run(p, 0.01, plcio.Image{})
	set(t, p, plan, name, 0)
	run(p, 1, plcio.Image{})
	return &p.parts[i]
}

// Tipping over the edge of the low table, a cup turns past 45° as it falls the 80 mm onto the
// tray, and lands on its side there, pointing away from the table.
// A ring, too flat to lie on its side, lands on its base.
func TestAWorkpieceTippingOverAnEdgeLandsOnItsSide(t *testing.T) {
	p, plan := edgeCell(t)
	cup := tipOver(t, p, plan, 0, "cup")
	if !cup.side || on(p, 0) != "m" || cup.dir.Y < 0.99 || cup.fall != nil {
		t.Errorf("the cup lies on its side on the tray, pointing along +y: %+v", *cup)
	}
	if c := p.world(cup); math.Abs(c.Z-20) > 1e-6 || c.Y < 110+12.5 {
		t.Errorf("its middle is beyond the edge, on the tray: %+v", c)
	}
	p, plan = edgeCell(t)
	ring := tipOver(t, p, plan, 0, "ring")
	if ring.side || ring.upsideDown || ring.fall != nil || math.Abs(p.world(ring).Z-20) > 1e-6 || p.FellOff() != 0 {
		t.Errorf("the ring lands on its base: %+v", *ring)
	}
}

// Falling the 680 mm from the high table, a cup turns over all the way and lands upside down.
func TestAWorkpieceTippingOverAHighEdgeLandsUpsideDown(t *testing.T) {
	p, plan := edgeCell(t)
	cup := tipOver(t, p, plan, 1, "cup")
	if cup.side || !cup.upsideDown || cup.fall != nil || p.FellOff() != 0 {
		t.Errorf("the cup lands upside down on the tray: %+v", *cup)
	}
}

// A cup full of grain that lands on its side pours it out.
func TestACupThatLandsOnItsSideSpills(t *testing.T) {
	p, plan := edgeCell(t)
	put(t, p, "m.put", "cup")
	i := len(p.parts) - 1
	p.parts[i].marks = map[string]float64{"grain": 5}
	p.take(0, i, -1)
	p.parts[i].off = p.frames[0].from(model.Point{Z: -25})
	set(t, p, plan, "m.low.on", 1)
	run(p, 0.01, plcio.Image{})
	set(t, p, plan, "m.low.on", 0)
	run(p, 1, plcio.Image{})
	if w := &p.parts[i]; !w.side || w.marks["grain"] != 0 {
		t.Errorf("on its side, its grain is gone: %+v", *w)
	}
}
