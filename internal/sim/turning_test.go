package sim

// A held workpiece follows the tool in all three dimensions: turned over, it is set down upside
// down, and tipped, it pours out what is in it. One set down with its middle off an edge tips
// over it (ADR 0003, K12, K17, K25).

import (
	"fmt"
	"math"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// turnCell is a table 200 mm wide along x, 100 mm up, and a bench beside it at y -50. Over the
// table at x 100, an arm takes a vacuum gripper down 35 mm from 60 mm above it, onto the rim of
// a cup, and its wrist turns it by the axis turn to 90° or 180° about x, through the middle of
// a cup it holds. Two more grippers hold still, 25 mm above it: near at x 300 and y 80, over
// the table, and out at x 400 and y 110, beyond its edge.
func turnCell(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-stacks",
			"modules":[{"id":"m","module":"turner"}]}`)},
		"modules/turner/module.json": {Data: []byte(`{"format":2,"id":"turner","version":1,"name":"Turner",
			"model":[{"name":"arm","position":[100,0,160],"children":[{"name":"wrist","position":[0,0,0]}]},
				{"name":"nearTip","position":[300,80,125]},{"name":"outTip","position":[400,110,125]}],
			"joints":[{"node":"arm","type":"prismatic","axis":[0,0,-1],"range":[0,35],"driver":"z.position"},
				{"node":"wrist","type":"revolute","axis":[1,0,0],"origin":[0,0,-12.5],"range":[0,180],"driver":"turn.position"}],
			"devices":[
				{"type":"cylinder","id":"z","valve":"monostable","rest":"retracted","stroke":35,"speed":350},
				{"type":"axis","id":"turn","stroke":180,"speed":360,"targets":[0,90,180]},
				{"type":"gripper","id":"cup","tip":"wrist","reach":4},
				{"type":"gripper","id":"near","tip":"nearTip","reach":4},
				{"type":"gripper","id":"out","tip":"outTip","reach":4}],
			"transport":[{"id":"table","static":true,"width":200,"path":{"line":{"from":[0,0,100],"to":[600,0,100]}}},
				{"id":"bench","static":true,"path":{"line":{"from":[0,-50,100],"to":[600,-50,100]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"table","at":100},
				{"id":"bench","type":"placeWorkpiece","transport":"bench","at":100}]}`)},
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

// pickAndTurn takes the cup under the arm and turns it to a target of the wrist: 1 is 90°, 2
// is 180°.
func pickAndTurn(t *testing.T, p *Plant, plan *model.Plan, target int) {
	t.Helper()
	set(t, p, plan, "m.z.extend", 1)
	run(p, 0.2, plcio.Image{})
	set(t, p, plan, "m.cup.on", 1)
	run(p, 0.05, plcio.Image{})
	if state(t, p, plan, "m.cup.holding") != 1 {
		t.Fatal("the gripper takes the cup by its rim")
	}
	set(t, p, plan, "m.z.extend", 0)
	run(p, 0.2, plcio.Image{})
	set(t, p, plan, "m.turn.record0", float64(target&1))
	set(t, p, plan, "m.turn.record1", float64(target>>1&1))
	set(t, p, plan, "m.turn.go", 1)
	run(p, 0.8, plcio.Image{})
}

// The cup turns with the wrist: at 90° it lies on its side, and at 180° it is upside down. Set
// down so, it stays upside down on the table.
func TestAHeldWorkpieceTurnsWithTheTool(t *testing.T) {
	p, plan := turnCell(t)
	put(t, p, "m.put", "cup")
	pickAndTurn(t, p, plan, 1)
	if up := p.Workpieces()[0].Up; math.Abs(up.Y+1) > 1e-6 || math.Abs(up.Z) > 1e-6 {
		t.Errorf("at 90° its top points sideways: %+v", up)
	}
	set(t, p, plan, "m.turn.go", 0)
	run(p, 0.01, plcio.Image{})
	set(t, p, plan, "m.turn.record0", 0)
	set(t, p, plan, "m.turn.record1", 1)
	set(t, p, plan, "m.turn.go", 1)
	run(p, 0.8, plcio.Image{})
	if w := p.Workpieces()[0]; !w.UpsideDown || math.Abs(w.Up.Z+1) > 1e-6 || math.Abs(w.At.Z-160) > 1e-6 || math.Abs(p.world(&p.parts[0]).Z-135) > 1e-6 {
		t.Errorf("at 180° it is upside down, drawn from its base 60 mm above the table, its rim at 35 mm: %+v", w)
	}
	set(t, p, plan, "m.z.extend", 1)
	run(p, 0.2, plcio.Image{})
	set(t, p, plan, "m.cup.on", 0)
	run(p, 0.1, plcio.Image{})
	w := p.Workpieces()[0]
	if w.On != "m.table" || !w.UpsideDown || math.Abs(p.world(&p.parts[0]).Z-100) > 1e-6 {
		t.Errorf("it is set down upside down onto the table: %+v at %+v", w, p.world(&p.parts[0]))
	}
	if p.FellOff() > 0 {
		t.Error("and does not fall")
	}
}

// Tipped to 90°, a cup pours what was filled into it into the cup on the bench under its rim,
// and the coin in it falls out.
func TestATippedCupPoursIntoTheCupBelow(t *testing.T) {
	p, plan := turnCell(t)
	put(t, p, "m.put", "cup")
	setDown(t, p, "coin", 0)
	p.parts[0].marks = map[string]float64{"grain": 5}
	put(t, p, "m.bench", "cup")
	pickAndTurn(t, p, plan, 1)
	var from, to *part
	for i := range p.parts {
		switch w := &p.parts[i]; {
		case w.kind == "cup" && w.seg == plan.Grippers[0].Segment:
			from = w
		case w.kind == "cup":
			to = w
		}
	}
	if from == nil || to == nil || from.marks["grain"] != 0 || to.marks["grain"] != 5 || len(from.loads) != 0 {
		t.Fatalf("the grain went from the held cup into the one below, and the coin is out: %+v, %+v", from, to)
	}
	run(p, 1, plcio.Image{})
	for _, h := range p.Hits() {
		if h == "Cup spills what was in it" {
			return
		}
	}
	t.Errorf("the coin falling out is a spill: %v", p.Hits())
}

// A workpiece set down with its middle over the table stays where it is across it. One set down
// with its middle beyond the edge, but part of it over the table, tips over that edge and falls.
func TestAWorkpieceSetDownOverAnEdgeTipsOff(t *testing.T) {
	p, plan := turnCell(t)
	hold := func(g int) {
		t.Helper()
		put(t, p, "m.put", "base")
		i := len(p.parts) - 1
		p.take(g, i, -1)
		p.parts[i].off = p.frames[g].from(model.Point{Z: -25})
	}
	hold(1)
	set(t, p, plan, "m.near.on", 1)
	run(p, 0.01, plcio.Image{})
	set(t, p, plan, "m.near.on", 0)
	run(p, 0.1, plcio.Image{})
	if w := p.parts[0]; w.fall != nil || math.Abs(w.across-80) > 1e-6 || math.Abs(w.s-300) > 1e-6 {
		t.Fatalf("over the table it stays where it was set down: %+v", w)
	}
	hold(2)
	set(t, p, plan, "m.out.on", 1)
	run(p, 0.01, plcio.Image{})
	set(t, p, plan, "m.out.on", 0)
	p.Step(dt, plcio.Image{})
	if f := p.parts[1].fall; f == nil || f.dir.Y < 0.99 || f.velocity.Y <= 0 {
		t.Fatalf("beyond the edge it tips over it, away from the table: %+v", p.parts[1])
	}
	run(p, 1, plcio.Image{})
	if p.FellOff() != 1 {
		t.Errorf("and falls to the floor: %d", p.FellOff())
	}
}

// A workpiece that tumbles past 90° as it falls loses what only rests on it: each falls on its
// own.
func TestWhatRestsOnATumblingWorkpieceFallsOff(t *testing.T) {
	p, _ := pressCell(t)
	stack(t, p, "base", "ring")
	w := &p.parts[0]
	at := p.world(w)
	at.Z = 400
	w.fall = &fall{at: at, dir: model.Point{X: 1}}
	run(p, 0.5, plcio.Image{})
	if len(p.parts) != 2 || len(p.parts[0].loads) != 0 || p.parts[1].kind != "ring" {
		t.Errorf("the ring came off the base: %+v", p.parts)
	}
}

// jawCell is a table 200 mm wide along x, 100 mm up, with an arm over it at x 100 that takes a
// jaw gripper down 30 mm. Its jaws close along x onto a cup's sides, at the cup's middle, and
// its wrist turns what they hold by the axis turn about x, through that middle.
func jawCell(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	return jawCellWith(t, "")
}

// jawCellWith is the jaw cell with more devices, such as solids on the arm.
func jawCellWith(t *testing.T, more string) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-stacks",
			"modules":[{"id":"m","module":"turner"}]}`)},
		"modules/turner/module.json": {Data: []byte(`{"format":2,"id":"turner","version":1,"name":"Turner",
			"model":[{"name":"arm","position":[100,0,0],"children":[{"name":"jawA"},{"name":"jawB"},
				{"name":"wrist","children":[{"name":"tip","position":[0,0,142.5]}]}]}],
			"joints":[{"node":"arm","type":"prismatic","axis":[0,0,-1],"range":[0,30],"driver":"z.position"},
				{"node":"jawA","type":"prismatic","axis":[1,0,0],"range":[0,10],"driver":"jaws.position"},
				{"node":"jawB","type":"prismatic","axis":[-1,0,0],"range":[0,10],"driver":"jaws.position"},
				{"node":"wrist","type":"revolute","axis":[1,0,0],"origin":[0,0,142.5],"range":[0,180],"driver":"turn.position"}],
			"devices":[
				{"type":"cylinder","id":"z","valve":"monostable","rest":"retracted","stroke":30,"speed":300},
				{"type":"cylinder","id":"jaws","valve":"monostable","rest":"extended","stroke":10,"speed":100},
				{"type":"cylinder","id":"turn","valve":"monostable","rest":"retracted","stroke":180,"speed":360},
				{"type":"gripper","id":"grip","cylinder":"jaws","tip":"tip","reach":4},
				{"type":"solid","id":"fingerA","node":"jawA","label":"Finger","box":{"from":[14,-5,135],"to":[20,5,150]}},
				{"type":"solid","id":"fingerB","node":"jawB","label":"Finger","box":{"from":[-20,-5,135],"to":[-14,5,150]}}` + more + `],
			"transport":[{"id":"table","static":true,"width":200,"path":{"line":{"from":[0,0,100],"to":[600,0,100]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"table","at":100}]}`)},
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

// Jaws hold a cup by its sides and turn it over between them: as it turns, it touches them
// without hitting them, and set down, it stands upside down on the table (K13, K17).
func TestJawsTurnAWorkpieceOverBetweenThem(t *testing.T) {
	p, plan := jawCell(t)
	put(t, p, "m.put", "cup")
	set(t, p, plan, "m.z.extend", 1)
	run(p, 0.2, plcio.Image{})
	set(t, p, plan, "m.jaws.retract", 1)
	run(p, 0.2, plcio.Image{})
	if state(t, p, plan, "m.grip.holding") != 1 {
		t.Fatal("the jaws take the cup by its sides")
	}
	set(t, p, plan, "m.z.extend", 0)
	run(p, 0.2, plcio.Image{})
	set(t, p, plan, "m.turn.extend", 1)
	run(p, 0.8, plcio.Image{})
	if ws := p.Workpieces(); len(ws) != 1 || !ws[0].UpsideDown {
		t.Fatalf("turned by 180°, it is upside down: %+v, hits %v", ws, p.Hits())
	}
	set(t, p, plan, "m.z.extend", 1)
	run(p, 0.2, plcio.Image{})
	set(t, p, plan, "m.jaws.retract", 0)
	run(p, 0.3, plcio.Image{})
	if ws := p.Workpieces(); len(ws) != 1 || ws[0].On != "m.table" || !ws[0].UpsideDown || p.FellOff() > 0 {
		t.Errorf("it is set down upside down onto the table: %+v", ws)
	}
	if hits := p.Hits(); len(hits) > 0 {
		t.Errorf("the jaws that hold it are not hit: %v", hits)
	}
}

// A workpiece that is turned over reaches only as far as its true shape does: the cup between
// the jaws, 25 mm high and 40 mm across, held by its middle, reaches at most 23.6 mm above the
// axis it turns about, with a corner of its rim. So it passes under the head of the gripper
// 24.5 mm above that axis, though measured upright from where its base is, it would reach 25
// mm as it lies on its side, and it hits a head 22.5 mm above the axis (K13, K17).
func TestATurnedWorkpieceReachesAsFarAsItsShape(t *testing.T) {
	for _, c := range []struct {
		above float64
		hits  bool
	}{{24.5, false}, {22.5, true}} {
		head := fmt.Sprintf(`,{"type":"solid","id":"head","node":"arm","label":"Head","box":{"from":[-12,-12,%g],"to":[12,12,%g]}}`, 142.5+c.above, 152.5+c.above)
		p, plan := jawCellWith(t, head)
		put(t, p, "m.put", "cup")
		set(t, p, plan, "m.z.extend", 1)
		run(p, 0.2, plcio.Image{})
		set(t, p, plan, "m.jaws.retract", 1)
		run(p, 0.2, plcio.Image{})
		if state(t, p, plan, "m.grip.holding") != 1 {
			t.Fatal("the jaws take the cup by its sides")
		}
		set(t, p, plan, "m.z.extend", 0)
		run(p, 0.2, plcio.Image{})
		set(t, p, plan, "m.turn.extend", 1)
		run(p, 0.8, plcio.Image{})
		if hit := len(p.Hits()) > 0; hit != c.hits {
			t.Errorf("a head %g mm above the axis: hit %v, want %v: %v", c.above, hit, c.hits, p.Hits())
		}
		if ws := p.Workpieces(); !c.hits && (len(ws) != 1 || !ws[0].UpsideDown) {
			t.Errorf("under a head %g mm above the axis it turns over: %+v", c.above, ws)
		}
	}
}
