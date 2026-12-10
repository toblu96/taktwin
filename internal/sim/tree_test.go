package sim

// A workpiece and what was set onto it form a tree, and a tool takes the topmost body that
// rests, with what is fixed to it (ADR 0003, K15, K21, K22).

import (
	"math"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// stacks are round bodies 40 mm across: a base 20 mm high, a ring 6 mm high that rests on
// it, and a top 6 mm high that is fixed onto a ring and sinks 2 mm into it, as does a pin,
// which has to be set down within 3 mm of the ring's middle. Trays are blocks that blocks
// rest on anywhere. Cups are open, 25 mm high with a floor 3 mm thick and an inside 35 mm
// across, coins 16 mm across and 2 mm thick go into them, and pucks as wide as a cup onto
// them.
var stacks = fstest.MapFS{
	"workpieces/test-stacks.json": {Data: []byte(`{"format":2,"id":"test-stacks","diameter":40,"height":20,"points":[],
		"marks":[{"id":"grain","label":"Grain","volume":1,"material":{"type":"MeshLambertMaterial","color":"#3f7fbf"}}],
		"kinds":[
			{"id":"base","label":"Base","family":"base","material":{"type":"MeshLambertMaterial","color":"#c0392b"}},
			{"id":"ring","label":"Ring","family":"ring","height":6,"onto":{"family":"base","bond":"rests"},"material":{"type":"MeshLambertMaterial","color":"#888888"}},
			{"id":"top","label":"Top","family":"top","height":6,"onto":{"family":"ring","depth":2},"material":{"type":"MeshLambertMaterial","color":"#444444"}},
			{"id":"pin","label":"Pin","family":"pin","height":6,"onto":{"family":"ring","depth":2,"tolerance":3},"material":{"type":"MeshLambertMaterial","color":"#444444"}},
			{"id":"tray","label":"Tray","family":"tray","size":[80,60],"height":10,"material":{"type":"MeshLambertMaterial","color":"#888888"}},
			{"id":"cup","label":"Cup","family":"cup","height":25,"points":[[0,0],[20,0],[20,25],[17.5,25],[17.5,3],[0,3]],"material":{"type":"MeshLambertMaterial","color":"#c0392b"}},
			{"id":"coin","label":"Coin","family":"coin","height":2,"points":[[0,0],[8,0],[8,2],[0,2]],"onto":{"family":"cup"},"material":{"type":"MeshLambertMaterial","color":"#c9a63a"}},
			{"id":"puck","label":"Puck","family":"puck","height":4,"points":[[0,0],[20,0],[20,4],[0,4]],"onto":{"family":"cup"},"material":{"type":"MeshLambertMaterial","color":"#444444"}},
			{"id":"block","label":"Block","family":"block","size":[30,30],"height":20,"onto":{"family":"tray","free":true},
				"material":{"type":"MeshLambertMaterial","color":"#2266aa"}}]}`)},
}

// pressCell is a table with a suction cup over it, with a lip 20 mm across, on a cylinder
// with a pressure regulator that takes it down from 60 mm, and a press that fixes what rests
// on the workpiece under the cup.
func pressCell(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-stacks",
			"modules":[{"id":"plc","module":"test-plc"},{"id":"m","module":"cell"}],
			"wires":[{"from":"plc.X1.Q0","to":"m.W.down"},{"from":"plc.X1.Q1","to":"m.W.suck"},{"from":"plc.X1.Q2","to":"m.W.press"},
				{"from":"plc.X1.I0","to":"m.W.vacuum"},{"from":"plc.X1.I1","to":"m.W.pressed"}],
			"plc":{"signals":[{"address":"QB0Bit00","name":"down"},{"address":"QB0Bit01","name":"suck"},{"address":"QB0Bit02","name":"press"},
				{"address":"IB0Bit00","name":"vacuum"},{"address":"IB0Bit01","name":"pressed"}]}}`)},
		"modules/cell/module.json": {Data: []byte(`{"format":2,"id":"cell","version":1,"name":"Cell",
			"model":[{"name":"head","position":[150,0,60]}],
			"joints":[{"node":"head","type":"prismatic","axis":[0,0,-1],"range":[0,55],"driver":"z.position"}],
			"devices":[
				{"type":"cylinder","id":"z","valve":"monostable","rest":"retracted","stroke":55,"speed":275,"limited":true},
				{"type":"gripper","id":"cup","tip":"head","reach":4,"cup":20},
				{"type":"process","id":"press","origin":[150,0,60],"reach":60,"fixes":true,"time":0.1}],
			"transport":[{"id":"table","static":true,"path":{"line":{"from":[0,0,0],"to":[200,0,0]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"table","at":150}],
			"terminal":{"connectors":[{"id":"W","type":"wires","pins":[{"pin":"down","drives":"z.extend"},{"pin":"suck","drives":"cup.on"},
				{"pin":"press","drives":"press.on"},{"pin":"vacuum","reads":"cup.holding"},{"pin":"pressed","reads":"press.done"}]}]}}`)},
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

// stack puts a workpiece of the first kind on the table and sets one of each further kind
// down onto the middle of its top in turn.
func stack(t *testing.T, p *Plant, kinds ...string) {
	t.Helper()
	put(t, p, "m.put", kinds[0])
	for _, kind := range kinds[1:] {
		setDown(t, p, kind, 0)
	}
}

// setDown sets a workpiece of a kind down onto the top of the first one, off its middle by
// off mm along x.
func setDown(t *testing.T, p *Plant, kind string, off float64) {
	t.Helper()
	c := p.world(&p.parts[0])
	c.X += off
	c.Z += p.heightOf(&p.parts[0])
	p.nextID++
	p.parts = append(p.parts, part{id: p.nextID, kind: kind, seg: p.parts[0].seg, dir: model.Point{X: 1}})
	if !p.joinOnto(len(p.parts)-1, c, 1) {
		t.Fatalf("%s goes onto the stack", kind)
	}
	p.sweep()
}

// loadsOf names the loads of a workpiece: kind, what it is on and its bond.
func loadsOf(w *part) []string {
	var out []string
	for _, l := range w.loads {
		out = append(out, l.kind+" on "+map[bool]string{true: "it", false: "ring"}[l.on < 0]+" "+l.bond.String())
	}
	return out
}

// Joining goes any depth: a ring onto a base, and a top onto the ring. Each keeps its id,
// and sits where it went on.
func TestJoiningGoesAnyDepth(t *testing.T) {
	p, _ := pressCell(t)
	stack(t, p, "base", "ring", "top")
	w := &p.parts[0]
	if got := loadsOf(w); len(p.parts) != 1 || len(got) != 2 || got[0] != "ring on it rests" || got[1] != "top on ring fixed" {
		t.Fatalf("the ring rests on the base and the top is fixed on the ring: %v", got)
	}
	if w.loads[0].id != 2 || w.loads[1].id != 3 || w.loads[0].off.Z != 20 || w.loads[1].off.Z != 24 || p.heightOf(w) != 30 {
		t.Errorf("each keeps its id, the ring on the base's top and the top 2 mm into the ring: %+v", w.loads)
	}
}

// A suction cup on the top lifts what the top is fixed to, the ring, with it, but not the
// base the ring only rests on. Set down again, both go back onto the base as before.
func TestACupLiftsWhatRestsWithWhatIsFixedToIt(t *testing.T) {
	p, plan := pressCell(t)
	stack(t, p, "base", "ring", "top")
	run(p, 0.5, outputs(t, plan, "down", "suck"))
	run(p, 0.5, outputs(t, plan, "suck"))
	if !input(t, p, plan, "vacuum") || len(p.parts) != 2 {
		t.Fatalf("the cup holds what it lifted off: %+v", p.parts)
	}
	base, ring := &p.parts[0], &p.parts[1]
	if base.kind != "base" || len(base.loads) != 0 || p.world(base).Z != 0 {
		t.Errorf("the base stays on the table with nothing on it: %+v", base)
	}
	if got := loadsOf(ring); ring.kind != "ring" || ring.id != 2 || len(got) != 1 || got[0] != "top on it fixed" || ring.loads[0].off.Z != 4 {
		t.Errorf("the ring goes up with the top fixed on it, 4 mm above its base: %+v", ring)
	}
	if z := p.world(ring).Z; math.Abs(z-50) > sealGap {
		t.Errorf("the ring hangs from the cup, 10 mm below it at 60 mm, give or take its bellows: %v", z)
	}
	run(p, 0.5, outputs(t, plan, "down", "suck"))
	run(p, 0.2, outputs(t, plan, "down"))
	if got := loadsOf(&p.parts[0]); len(p.parts) != 1 || len(got) != 2 || got[0] != "ring on it rests" || got[1] != "top on ring fixed" {
		t.Errorf("set down, the ring goes back onto the base with the top on it: %v", got)
	}
}

// A press fixes what rests on the workpiece under it, and the cup then lifts all of it.
func TestAPressFixesWhatRests(t *testing.T) {
	p, plan := pressCell(t)
	stack(t, p, "base", "ring", "top")
	run(p, 0.3, outputs(t, plan, "press"))
	if !input(t, p, plan, "pressed") {
		t.Fatal("the press is done")
	}
	if got := loadsOf(&p.parts[0]); len(got) != 2 || got[0] != "ring on it fixed" {
		t.Fatalf("the ring is fixed on the base: %v", got)
	}
	run(p, 0.5, outputs(t, plan, "down", "suck"))
	run(p, 0.5, outputs(t, plan, "suck"))
	if len(p.parts) != 1 || p.world(&p.parts[0]).Z < 20 || len(p.parts[0].loads) != 2 {
		t.Errorf("the cup lifts the base with all on it: %+v", p.parts)
	}
}

// A cup on a block that rests on a tray lifts the block off, but one that lies on the block
// and on the tray beside it holds nothing, rather than lifting one by the other.
func TestACupHoldsOnlyWhatItLiftsWhole(t *testing.T) {
	p, _ := pressCell(t)
	put(t, p, "m.put", "tray")
	w := &p.parts[0]
	w.loads = []load{{id: 9, kind: "block", on: -1, off: model.Point{X: -20, Z: 10}, dir: model.Point{X: 1}}}
	p.tips[0] = model.Point{X: 130, Z: 30}
	if k, ok := p.seals(0, w); !ok || k != 0 {
		t.Errorf("over the middle of the block, the cup holds it: %v %v", k, ok)
	}
	// Sunk into the tray so that its top is 0.5 mm above the tray's, within the bellows.
	w.loads[0].off.Z = -9.5
	p.tips[0] = model.Point{X: 150 - 20 + 15, Z: 10.25}
	if _, ok := p.seals(0, w); ok {
		t.Error("half on the block and half on the tray, the cup holds nothing")
	}
}

// Jaws that close on a block resting on a tray take the block, and leave the tray.
func TestJawsTakeTheBodyTheyCloseOn(t *testing.T) {
	p, _ := pressCell(t)
	put(t, p, "m.put", "tray")
	w := &p.parts[0]
	w.loads = []load{{id: 9, kind: "block", on: -1, off: model.Point{Z: 10}, dir: model.Point{X: 1}}}
	if k, ok := p.bodyAt(w, model.Point{X: 150, Z: 20}, 2); !ok || k != 0 {
		t.Errorf("at the block's height, the jaws close on the block: %v %v", k, ok)
	}
	if k, ok := p.bodyAt(w, model.Point{X: 150, Z: 5}, 2); !ok || k != -1 {
		t.Errorf("at the tray's height, on the tray: %v %v", k, ok)
	}
}

// Taking a block with what is fixed to it out of a stack on a tray keeps the tree of what goes along and of what
// stays, and setting it down again on the tray puts it back as it was.
func TestTakingOffAndPuttingBackKeepsTheTree(t *testing.T) {
	p, _ := pressCell(t)
	put(t, p, "m.put", "tray")
	block := func(id, on int, x, z float64) load {
		return load{id: id, kind: "block", on: on, off: model.Point{X: x, Z: z}, dir: model.Point{X: 1}}
	}
	// A beside B on the tray, C fixed on B and D on C; E on A.
	p.parts[0].loads = []load{block(1, -1, -20, 10), block(2, -1, 20, 10), block(3, 1, 20, 30), block(4, 2, 20, 50), block(5, 0, -20, 30)}
	p.parts[0].loads[2].bond = pressed
	base, with := p.lifted(&p.parts[0], 2)
	if base != 1 {
		t.Fatalf("taking C lifts B, which C is fixed on, not %d", base)
	}
	i, at, _ := p.detach(0, base, with)
	b := &p.parts[i]
	if b.id != 2 || len(b.loads) != 2 || b.loads[0].id != 3 || b.loads[0].on != -1 || b.loads[1].id != 4 || b.loads[1].on != 0 || b.loads[1].off.Z != 40 {
		t.Errorf("B goes with C on it and D on C: %+v", b.loads)
	}
	if left := p.parts[0].loads; len(left) != 2 || left[0].id != 1 || left[1].id != 5 || left[1].on != 0 {
		t.Errorf("A stays on the tray with E on it: %+v", left)
	}
	if math.Abs(at.X-170) > 1e-9 || at.Z != 10 {
		t.Errorf("B stood 20 mm along the tray, on its top: %+v", at)
	}
	p.attach(&p.parts[0], b, load{kind: "block", on: -1, off: model.Point{X: 20, Z: 10}, dir: model.Point{X: 1}})
	if back := p.parts[0].loads; len(back) != 5 || back[2].id != 2 || back[3].on != 2 || back[4].on != 3 {
		t.Errorf("put back, C is on B and D on C again: %+v", back)
	}
}

// A top set down 12 mm off the middle of a ring, past the middle half of its width, jams: it
// stays where it was set down, on the ring's rim, leaning away from its middle, and the top bar
// says so. A cup then lifts it off on its own.
func TestAPartSetDownOffItsPlaceJams(t *testing.T) {
	p, plan := pressCell(t)
	stack(t, p, "base", "ring")
	setDown(t, p, "top", 12)
	l := p.parts[0].loads[1]
	if l.bond != jammed || l.off.X != 12 || l.off.Z != 26 || l.up.X <= 0 || l.up.Z >= 1 {
		t.Fatalf("it jams on the rim, 12 mm off, leaning away: %+v", l)
	}
	if hits := p.Collisions(); len(hits) != 1 || hits[0] != "Top jams on Ring" {
		t.Errorf("the top bar says it jams: %v", hits)
	}
	if h := p.heightOf(&p.parts[0]); h != 32 {
		t.Errorf("jammed, it stands 2 mm higher than seated: %v", h)
	}
	if v := p.Workpieces(); v[0].Loads[1].Bond != "jammed" || v[0].Loads[1].Up == nil {
		t.Errorf("the view shows it jammed and leaning: %+v", v[0].Loads[1])
	}
	p.parts[0].loads[1].off.X = 0 // under the cup, to lift it
	run(p, 0.5, outputs(t, plan, "down", "suck"))
	run(p, 0.5, outputs(t, plan, "suck"))
	if len(p.parts) != 2 || p.parts[1].kind != "top" || len(p.parts[0].loads) != 1 {
		t.Errorf("the cup lifts the jammed top off on its own: %+v", p.parts)
	}
}

// A part goes onto a body only the right way round (K20). Onto a ring that lies upside down,
// a top does not sink in: it lies flat on the ring's closed side, the top bar says so, a press
// does not fix it, and a cup lifts it off on its own.
func TestAPartGoesOnOnlyOntoTheOpenSide(t *testing.T) {
	p, plan := pressCell(t)
	put(t, p, "m.put", "ring!")
	setDown(t, p, "top", 0)
	if got := loadsOf(&p.parts[0]); len(got) != 1 || got[0] != "top on it lies" || p.parts[0].loads[0].off.Z != 6 {
		t.Fatalf("the top lies on the ring's closed side, 6 mm up, not 2 mm into it: %v %+v", got, p.parts[0].loads)
	}
	if h := p.heightOf(&p.parts[0]); h != 12 {
		t.Errorf("lying on top, the two stand 12 mm high: %v", h)
	}
	if hits := p.Collisions(); len(hits) != 1 || hits[0] != "Top lies on Ring the wrong way round and does not go on" {
		t.Errorf("the top bar says it does not go on: %v", hits)
	}
	run(p, 0.3, outputs(t, plan, "press"))
	if got := loadsOf(&p.parts[0]); !input(t, p, plan, "pressed") || len(got) != 1 || got[0] != "top on it lies" {
		t.Fatalf("the press is done, and the top still only lies there: %v", got)
	}
	run(p, 0.5, outputs(t, plan, "down", "suck"))
	run(p, 0.5, outputs(t, plan, "suck"))
	if len(p.parts) != 2 || p.parts[1].kind != "top" || len(p.parts[0].loads) != 0 || !p.parts[0].upsideDown {
		t.Errorf("the cup lifts the top off, and the ring stays upside down: %+v", p.parts)
	}
}

// A part that is itself upside down does not go on either: it lies on top, turned over, is
// drawn so, and is still upside down when a tool lifts it off again (K20).
func TestAPartUpsideDownDoesNotGoOn(t *testing.T) {
	p, plan := pressCell(t)
	put(t, p, "m.put", "ring")
	c := p.world(&p.parts[0])
	c.Z += 6
	p.nextID++
	p.parts = append(p.parts, part{id: p.nextID, kind: "top", seg: p.parts[0].seg, dir: model.Point{X: 1}, upsideDown: true})
	if !p.joinOnto(1, c, 1) {
		t.Fatal("the top comes to lie on the ring")
	}
	p.sweep()
	l := p.parts[0].loads[0]
	if l.bond != lies || l.off.Z != 6 || !l.upsideDown {
		t.Fatalf("it lies upside down on the ring's top, not 2 mm into it: %+v", l)
	}
	if v := p.Workpieces()[0].Loads[0]; v.Bond != "lies" || v.Up == nil || v.Up.Z != -1 || v.At.Z != 12 {
		t.Errorf("the view draws it turned over, from its base on top: %+v", v)
	}
	run(p, 0.5, outputs(t, plan, "down", "suck"))
	run(p, 0.5, outputs(t, plan, "suck"))
	if len(p.parts) != 2 || p.parts[1].kind != "top" || !p.parts[1].upsideDown {
		t.Errorf("lifted off, the top is still upside down: %+v", p.parts)
	}
}

// A kind with a tolerance goes on within it, and jams beyond it.
func TestATolerance(t *testing.T) {
	for _, c := range []struct {
		off  float64
		bond bond
	}{{2, pressed}, {5, jammed}} {
		p, _ := pressCell(t)
		stack(t, p, "base", "ring")
		setDown(t, p, "pin", c.off)
		if l := p.parts[0].loads[1]; l.bond != c.bond {
			t.Errorf("%v mm off the middle, a pin with a tolerance of 3 mm is %v, not %v", c.off, c.bond, l.bond)
		}
	}
}

// Coins that go into a cup lie on its floor, side by side, or on others where they meet,
// kept off its wall, and a sensor from above sees the top coin. A puck as wide as the cup does not fit
// and goes onto its top, and then no coin goes in any more.
func TestCoinsGoIntoACup(t *testing.T) {
	p, _ := pressCell(t)
	stack(t, p, "cup")
	setDown(t, p, "coin", -15)
	setDown(t, p, "coin", 9)
	setDown(t, p, "coin", 0)
	w := &p.parts[0]
	if got := loadsOf(w); len(got) != 3 || got[0] != "coin on it inside" {
		t.Fatalf("the coins are inside the cup: %v", got)
	}
	if l := w.loads; l[0].off.Z != 3 || math.Abs(l[0].off.X+9.5) > 1e-9 || l[1].off.Z != 3 || l[1].off.X != 9 || l[2].off.Z != 5 {
		t.Errorf("two side by side on the floor, the first kept off the wall, and the third on them: %+v", w.loads)
	}
	if top, _ := p.topAt(w, 150, 0); top != 7 {
		t.Errorf("a sensor from above sees the top coin, 7 mm up, not %v", top)
	}
	if p.heightOf(w) != 25 {
		t.Errorf("the cup with coins in it is as high as before: %v", p.heightOf(w))
	}
	setDown(t, p, "puck", 0)
	if l := w.loads[3]; l.kind != "puck" || l.bond != pressed || l.off.Z != 25 {
		t.Errorf("the puck goes onto the cup's top: %+v", l)
	}
	c := p.world(w)
	c.Z += 25
	p.parts = append(p.parts, part{id: 99, kind: "coin", seg: w.seg, dir: model.Point{X: 1}})
	if p.joinOnto(len(p.parts)-1, c, 1) {
		t.Error("with a puck on it, no coin goes into the cup")
	}
}

// Granulate fills a cup by its volume: a cm³ rises as high as the inside holds it, a sensor
// sees its level, and what goes beyond the rim overflows.
func TestGranulateFillsACupByVolume(t *testing.T) {
	p, _ := pressCell(t)
	stack(t, p, "cup")
	w := &p.parts[0]
	w.marks = map[string]float64{"grain": 1}
	inside := math.Pi * 17.5 * 17.5 // mm³ for each mm up
	if level, _, ok := p.contents(w); !ok || math.Abs(level-(3+1000/inside)) > 0.01 {
		t.Errorf("a cm³ fills the inside 35 mm across %.3f mm up from its floor, not to %v", 1000/inside, level)
	}
	if top, _ := p.topAt(w, 150, 0); math.Abs(top-(3+1000/inside)) > 0.01 {
		t.Errorf("a sensor from above sees its level: %v", top)
	}
	w.marks["grain"] = 30
	p.overflow(w, "grain")
	if holds := 21.5 * inside / 1000; math.Abs(w.marks["grain"]-holds) > 0.01 {
		t.Errorf("it holds %.2f cm³ up to just below its rim, and the rest overflows: %v", holds, w.marks["grain"])
	}
}

// A cup that falls and tumbles past 90° spills what was in it: the coins fall out on their
// own and land, the granulate is lost, and the top bar says so.
func TestACupThatTipsOverSpills(t *testing.T) {
	p, _ := pressCell(t)
	stack(t, p, "cup")
	setDown(t, p, "coin", -9)
	setDown(t, p, "coin", 9)
	w := &p.parts[0]
	w.marks = map[string]float64{"grain": 5}
	at := p.world(w)
	at.Z = 400
	w.fall = &fall{at: at, dir: model.Point{X: 1}}
	run(p, 0.2, plcio.Image{})
	if len(p.parts) != 1 || len(p.parts[0].loads) != 2 {
		t.Fatalf("tipped less than 90°, it keeps what is in it: %+v", p.parts)
	}
	run(p, 0.5, plcio.Image{})
	if len(p.parts) != 3 || len(p.parts[0].loads) != 0 || p.parts[0].marks["grain"] != 0 {
		t.Fatalf("the coins came out, and the granulate is gone: %+v", p.parts)
	}
	for i := 1; i < 3; i++ {
		if c := p.parts[i]; c.kind != "coin" || c.fall != nil || on(p, i) != "m" || p.world(&c).X <= 150+20 {
			t.Errorf("each coin landed on the table beside the cup, the way it tipped, as a workpiece of its own: %+v", c)
		}
	}
	if hits := p.Hits(); len(hits) != 1 || hits[0] != "Cup spills what was in it" {
		t.Errorf("the top bar says it spilt: %v", hits)
	}
}

// A cup that tips over a sink, as over the drain of a bin, pours what was in it into the sink
// rather than losing it, and what lay in it falls in there too, so the top bar has nothing to
// say (K25).
func TestACupTippedOverASinkPoursIntoIt(t *testing.T) {
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":6,"id":"s","name":"S","workpieces":"test-stacks","modules":[{"id":"m","module":"bin"}]}`)},
		"modules/bin/module.json": {Data: []byte(`{"format":3,"id":"bin","version":1,"name":"Bin",
			"devices":[{"type":"sink","id":"drain","box":{"from":[150,-200,-400],"to":[600,200,-1]}}],
			"transport":[{"id":"table","static":true,"path":{"line":{"from":[0,0,0],"to":[200,0,0]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"table","at":150}]}`)},
	}, testLayer, stacks, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	p := New(plan)
	put(t, p, "m.put", "cup")
	setDown(t, p, "coin", 0)
	w := &p.parts[0]
	w.marks = map[string]float64{"grain": 5}
	at := p.world(w)
	at.Z = 400
	w.fall = &fall{at: at, dir: model.Point{X: 1}}
	run(p, 0.7, plcio.Image{})
	if p.parts[0].marks["grain"] != 0 {
		t.Errorf("the granulate poured out: %v", p.parts[0].marks)
	}
	if len(p.parts[0].loads) != 0 || len(p.parts) != 2 {
		t.Errorf("the coin fell out: %+v", p.parts)
	}
	if hits := p.Hits(); len(hits) != 0 {
		t.Errorf("nothing is lost: %v", hits)
	}
}

// A process with a rate fills a cup for as long as it is on, as a valve while it is open: it
// is busy while it fills, keeps what is in the cup when it goes off, does nothing without a
// cup under it, and stops at the rim, beyond which the rest overflows (K41).
func TestAValveFillsACupForAsLongAsItIsOpen(t *testing.T) {
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-stacks","modules":[{"id":"m","module":"filler"}]}`)},
		"modules/filler/module.json": {Data: []byte(`{"format":3,"id":"filler","version":1,"name":"Filler",
			"devices":[{"type":"process","id":"valve","origin":[150,0,40],"reach":30,"mark":"grain","rate":2}],
			"transport":[{"id":"table","static":true,"path":{"line":{"from":[0,0,0],"to":[200,0,0]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"table","at":150}]}`)},
	}, testLayer, stacks, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	p := New(plan)
	open, busy := plan.State("m.valve.on"), plan.State("m.valve.busy")
	fill := func(seconds float64, on bool) {
		for i := 0; i < int(math.Round(seconds/dt)); i++ {
			p.v[open] = b2f(on)
			p.Step(dt, plcio.Image{})
		}
	}
	fill(0.5, true)
	if p.v[busy] != 0 {
		t.Error("without a cup under it, it fills nothing")
	}
	put(t, p, "m.put", "cup")
	fill(1, true)
	w := &p.parts[0]
	if math.Abs(w.marks["grain"]-2) > 0.02 || p.v[busy] != 1 {
		t.Errorf("open for a second, it filled 2 cm³ and is busy: %v, %v", w.marks["grain"], p.v[busy])
	}
	fill(1, false)
	if math.Abs(w.marks["grain"]-2) > 0.02 || p.v[busy] != 0 {
		t.Errorf("closed, the cup keeps what is in it: %v, %v", w.marks["grain"], p.v[busy])
	}
	fill(0.5, true)
	if math.Abs(w.marks["grain"]-3) > 0.02 {
		t.Errorf("opened again, it fills on: %v", w.marks["grain"])
	}
	fill(20, true)
	if holds := 21.5 * math.Pi * 17.5 * 17.5 / 1000; math.Abs(w.marks["grain"]-holds) > 0.01 {
		t.Errorf("it holds %.2f cm³ up to just below its rim, and the rest overflows: %v", holds, w.marks["grain"])
	}
}
