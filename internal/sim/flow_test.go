package sim

// Sources put new workpieces where there is room, sinks take them away and count them, and a
// process can change a workpiece's kind and write to its tag (ADR 0003, K39–K41).

import (
	"maps"
	"math"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// flowParts are blanks that a press makes caps of, both with a tag of two words, cups and the
// coins that go into them, and crates.
var flowParts = fstest.MapFS{
	"workpieces/test-flow.json": {Data: []byte(`{"format":2,"id":"test-flow","diameter":40,"height":20,"points":[],"kinds":[
		{"id":"blank","label":"Blank","family":"blank","code":1,"tag":2,"material":{"type":"MeshLambertMaterial","color":"#888888"}},
		{"id":"cap","label":"Cap","family":"cap","code":2,"tag":2,"height":12,"material":{"type":"MeshLambertMaterial","color":"#c0392b"}},
		{"id":"cup","label":"Cup","family":"cup","code":3,"height":25,"points":[[0,0],[20,0],[20,25],[17.5,25],[17.5,3],[0,3]],"material":{"type":"MeshLambertMaterial","color":"#2266aa"}},
		{"id":"crate","label":"Crate","family":"crate","size":[300,200],"height":150,"material":{"type":"MeshLambertMaterial","color":"#bf8f58"}},
		{"id":"coin","label":"Coin","family":"coin","height":2,"points":[[0,0],[8,0],[8,2],[0,2]],"onto":{"family":"cup"},"material":{"type":"MeshLambertMaterial","color":"#c9a63a"}}]}`)},
}

// flowCell is a station of the given modules, out of these:
//   - table: a table 100 mm up along x, from 0 to 400, where workpieces are put at 300
//   - feeder: a source of blanks and caps in turn at x 40 on the table, one each 0.2 s, three
//     at most
//   - dropper: a source of coins 300 mm over the table at x 300
//   - press: a process over the table at x 300 that makes a cap of what is under it and writes
//     7 into word 1 of its tag
//   - belt: a belt 100 mm up that always runs, from x 0 to 300 at y 500, with a bin past its
//     end, and a source at its start of blanks, caps and cups picked at random, one each
//     0.3 s, eight at most
//   - hand: a gripper 300 mm over a bin
//   - spacer: a belt 100 mm up that always runs at 200 mm/s, from x 0 to 1000 at y 1000, with
//     a source of blanks at its start, one each 0.05 s, that leaves a gap of 100 mm
func flowCell(t *testing.T, modules string) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-flow","modules":[` + modules + `]}`)},
		"modules/table/module.json": {Data: []byte(`{"format":2,"id":"table","version":1,"name":"Table",
			"transport":[{"id":"top","static":true,"width":60,"path":{"line":{"from":[0,0,100],"to":[400,0,100]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"top","at":300},{"id":"clear","type":"clearTransport","transport":"top"}]}`)},
		"modules/feeder/module.json": {Data: []byte(`{"format":2,"id":"feeder","version":1,"name":"Feeder",
			"devices":[{"type":"source","id":"src","origin":[40,0,100],"kinds":["blank","cap"],"every":0.2,"max":3}]}`)},
		"modules/dropper/module.json": {Data: []byte(`{"format":2,"id":"dropper","version":1,"name":"Dropper",
			"devices":[{"type":"source","id":"src","origin":[300,0,400],"kinds":["coin"]}]}`)},
		"modules/press/module.json": {Data: []byte(`{"format":2,"id":"press","version":1,"name":"Press",
			"devices":[{"type":"process","id":"p","origin":[300,0,140],"reach":60,"becomes":"cap","word":1,"amount":7,"time":0.1}]}`)},
		"modules/belt/module.json": {Data: []byte(`{"format":2,"id":"belt","version":1,"name":"Belt",
			"devices":[{"type":"logic","id":"run","expr":"1"},
				{"type":"source","id":"src","origin":[20,500,100],"kinds":["blank","cap","cup"],"pick":"random","every":0.3,"max":8},
				{"type":"sink","id":"bin","box":{"from":[300,440,0],"to":[460,560,95]}}],
			"transport":[{"id":"surface","open":true,"width":60,"drive":"run.on","speed":200,"path":{"line":{"from":[0,500,100],"to":[300,500,100]}}}]}`)},
		"modules/hand/module.json": {Data: []byte(`{"format":2,"id":"hand","version":1,"name":"Hand",
			"model":[{"name":"tip","position":[380,500,300]}],
			"devices":[{"type":"gripper","id":"g","tip":"tip","reach":4},{"type":"sink","id":"bin","box":{"from":[300,440,0],"to":[460,560,95]}}]}`)},
		"modules/spacer/module.json": {Data: []byte(`{"format":2,"id":"spacer","version":1,"name":"Spacer",
			"devices":[{"type":"logic","id":"run","expr":"1"},
				{"type":"source","id":"src","origin":[20,1000,100],"kinds":["blank"],"every":0.05,"gap":100}],
			"transport":[{"id":"surface","width":60,"drive":"run.on","speed":200,"path":{"line":{"from":[0,1000,100],"to":[1000,1000,100]}}}]}`)},
	}, testLayer, flowParts, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return New(plan), plan
}

// A source puts its kinds in turn by its time, the first at once, each only once there is room
// for it, and is empty after as many as it may put.
func TestASourcePutsWorkpiecesInTurnWhereThereIsRoom(t *testing.T) {
	p, plan := flowCell(t, `{"id":"t","module":"table"},{"id":"f","module":"feeder"}`)
	p.Step(dt, plcio.Image{})
	if w := p.Workpieces(); len(w) != 1 || w[0].Kind != "blank" || w[0].On != "t.top" || math.Abs(w[0].S-40) > 0.1 {
		t.Fatalf("it puts a blank onto the table at once: %+v", w)
	}
	run(p, 0.3, plcio.Image{})
	if len(p.parts) != 1 || state(t, p, plan, "f.src.waiting") != 1 || state(t, p, plan, "f.src.count") != 1 {
		t.Fatalf("the next waits while the first is in its way: %+v", p.Workpieces())
	}
	for _, kind := range []string{"cap", "blank"} {
		if err := p.RunAction("t.clear", nil); err != nil {
			t.Fatal(err)
		}
		run(p, 0.2, plcio.Image{})
		if w := p.Workpieces(); len(w) != 1 || w[0].Kind != kind {
			t.Fatalf("taken away, the next comes by its time, a %s: %+v", kind, w)
		}
	}
	if err := p.RunAction("t.clear", nil); err != nil {
		t.Fatal(err)
	}
	run(p, 0.5, plcio.Image{})
	if len(p.parts) != 0 || state(t, p, plan, "f.src.empty") != 1 || state(t, p, plan, "f.src.waiting") != 0 {
		t.Errorf("after three it is empty: %+v", p.Workpieces())
	}
}

// A source with a gap waits until a new workpiece would be that far from the others, so the
// blanks on a running belt come 100 mm apart however often it may put one.
func TestASourceLeavesItsGap(t *testing.T) {
	p, _ := flowCell(t, `{"id":"s","module":"spacer"}`)
	run(p, 3, plcio.Image{})
	w := p.Workpieces()
	if len(w) < 3 {
		t.Fatalf("it keeps putting blanks: %+v", w)
	}
	for i := 1; i < len(w); i++ {
		if d := math.Abs(w[i].S-w[i-1].S) - 40; d < 100 || d > 110 {
			t.Errorf("blank %d is %.1f mm from the one before, not 100: %+v", i, d, w)
		}
	}
}

// A source drops a coin into the cup under it as its input put comes on, one each time. The
// coin falls straight, without tumbling.
func TestASourceDropsAPartIntoTheCupBelow(t *testing.T) {
	p, plan := flowCell(t, `{"id":"t","module":"table"},{"id":"d","module":"dropper"}`)
	put(t, p, "t.put", "cup")
	for range 2 {
		set(t, p, plan, "d.src.put", 1)
		run(p, 0.22, plcio.Image{})
		if w := p.Workpieces(); len(w) != 2 || w[1].Up.Z != 1 {
			t.Fatalf("the coin falls upright: %+v", w)
		}
		run(p, 0.2, plcio.Image{})
		set(t, p, plan, "d.src.put", 0)
		run(p, 0.01, plcio.Image{})
	}
	if len(p.parts) != 1 || len(p.parts[0].loads) != 2 || p.parts[0].loads[1].kind != "coin" || state(t, p, plan, "d.src.count") != 2 {
		t.Errorf("two coins fell into the cup: %+v", p.parts)
	}
}

// A press makes a cap of the blank under it, which keeps its tag, and writes into the tag.
func TestAProcessChangesTheKindAndWritesTheTag(t *testing.T) {
	p, plan := flowCell(t, `{"id":"t","module":"table"},{"id":"x","module":"press"}`)
	put(t, p, "t.put", "blank")
	p.parts[0].data = []float64{3, 0}
	set(t, p, plan, "x.p.on", 1)
	run(p, 0.05, plcio.Image{})
	if p.parts[0].kind != "blank" {
		t.Fatal("it takes its time")
	}
	run(p, 0.1, plcio.Image{})
	if w := p.parts[0]; w.kind != "cap" || len(w.data) != 2 || w.data[0] != 3 || w.data[1] != 7 || state(t, p, plan, "x.p.done") != 1 {
		t.Errorf("the blank became a cap, with 7 written next to the 3 on its tag: %+v", w)
	}
}

// A source at the start of a belt puts kinds picked at random, which the belt carries into a
// bin past its end, where a sink takes them away and counts them, without any falling to the
// floor. Run again, the source picks the same.
func TestASinkTakesAwayWhatFallsIntoIt(t *testing.T) {
	p, plan := flowCell(t, `{"id":"b","module":"belt"}`)
	var first map[string]int
	for n := range 2 {
		run(p, 4, plcio.Image{})
		taken := p.Taken()
		if c := state(t, p, plan, "b.bin.count"); c != 8 || len(p.parts) != 0 || p.FellOff() != 0 || len(taken) < 2 {
			t.Fatalf("the bin took all eight, of more than one kind: %v, %v, %+v", c, taken, p.Workpieces())
		}
		if v := state(t, p, plan, "b.bin.value"); v < 1 || v > 3 {
			t.Errorf("its value is the code of the last kind: %v", v)
		}
		if maps.Equal(taken, map[string]int{"blank": 3, "cap": 3, "cup": 2}) {
			t.Errorf("it picks at random, not in turn: %v", taken)
		}
		if n == 1 && !maps.Equal(first, taken) {
			t.Errorf("run again, it picks the same: %v and %v", first, taken)
		}
		first = taken
		p.Reset()
	}
}

// A workpiece that a gripper lets go of over a bin falls into it, and the bin takes it.
func TestASinkTakesWhatAGripperDrops(t *testing.T) {
	p, plan := flowCell(t, `{"id":"t","module":"table"},{"id":"h","module":"hand"}`)
	put(t, p, "t.put", "blank")
	p.take(0, 0, -1)
	p.parts[0].off = p.frames[0].from(model.Point{Z: -20})
	set(t, p, plan, "h.g.on", 1)
	run(p, 0.01, plcio.Image{})
	set(t, p, plan, "h.g.on", 0)
	run(p, 0.5, plcio.Image{})
	if len(p.parts) != 0 || state(t, p, plan, "h.bin.count") != 1 || p.FellOff() != 0 {
		t.Errorf("the bin took the blank: %+v", p.Workpieces())
	}
}

// A light grid across the way a part falls sees it pass, as one that counts the tablets a
// feeder drops into a cup, also when it falls through within one step (K33, K38).
func TestALightGridSeesAPartFallPast(t *testing.T) {
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":6,"id":"s","name":"S","workpieces":"test-flow","modules":[{"id":"t","module":"table"},{"id":"d","module":"dropper"},{"id":"g","module":"grid"}]}`)},
		"modules/table/module.json": {Data: []byte(`{"format":3,"id":"table","version":1,"name":"Table",
			"transport":[{"id":"top","static":true,"width":60,"path":{"line":{"from":[0,0,100],"to":[400,0,100]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"top","at":300}]}`)},
		"modules/dropper/module.json": {Data: []byte(`{"format":3,"id":"dropper","version":1,"name":"Dropper",
			"devices":[{"type":"source","id":"src","origin":[300,0,400],"kinds":["coin"]}]}`)},
		"modules/grid/module.json": {Data: []byte(`{"format":3,"id":"grid","version":1,"name":"Grid",
			"devices":[{"type":"lightGrid","id":"lg","beams":4,"origin":[288,-40,250],"direction":[0,1,0],"reach":80,"pitch":[8,0,0]}]}`)},
	}, testLayer, flowParts, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	p := New(plan)
	put(t, p, "t.put", "cup")
	detected, put := plan.State("g.lg.detected"), plan.State("d.src.put")
	seen := 0
	was := false
	for i := 0; i < int(1.5/dt); i++ {
		p.v[put] = b2f(i == 0)
		p.Step(dt, plcio.Image{})
		if now := p.v[detected] >= 0.5; now && !was {
			seen++
		}
		was = p.v[detected] >= 0.5
	}
	if seen != 1 {
		t.Errorf("the grid saw the coin pass %d times, want once", seen)
	}
	if len(p.parts) != 1 || len(p.parts[0].loads) != 1 {
		t.Errorf("the coin fell into the cup: %+v", p.parts)
	}
}

// A pusher that pushes the lowest part of a stack off the open end of its slide drops it, as
// a doser pushes a tablet off its plate, and the part falls into the cup below, while its
// slider holds back the rest of the stack.
func TestAPusherDropsWhatItPushesOffAnOpenSlide(t *testing.T) {
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":6,"id":"s","name":"S","workpieces":"test-flow","modules":[{"id":"t","module":"table"},{"id":"d","module":"doser"}]}`)},
		"modules/table/module.json": {Data: []byte(`{"format":3,"id":"table","version":1,"name":"Table",
			"transport":[{"id":"top","static":true,"width":60,"path":{"line":{"from":[0,0,100],"to":[400,0,100]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"top","at":300}]}`)},
		"modules/doser/module.json": {Data: []byte(`{"format":3,"id":"doser","version":1,"name":"Doser",
			"model":[{"name":"slider","position":[0,0,0]}],
			"joints":[{"node":"slider","type":"prismatic","axis":[0,-1,0],"range":[0,30],"driver":"push.position"}],
			"devices":[{"type":"cylinder","id":"push","valve":"monostable","rest":"retracted","stroke":30,"speed":300},
				{"type":"pusher","id":"pusher","cylinder":"push","from":"stack","to":"plate"},
				{"type":"solid","id":"keeper","node":"slider","label":"The slider","box":{"from":[292,38.5,200.5],"to":[308,80,201.5]}}],
			"transport":[{"id":"stack","speed":2000,"path":{"line":{"from":[300,30,260],"to":[300,30,200]}}},
				{"id":"plate","static":true,"open":true,"path":{"line":{"from":[300,30,200],"to":[300,0,200]}}}],
			"actions":[{"id":"fill","type":"placeWorkpiece","transport":"stack","at":0,"family":"coin"}]}`)},
	}, testLayer, flowParts, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	if checks := Check(plan); len(checks) != 0 {
		t.Errorf("a pusher onto an open slide pushes somewhere: %v", checks)
	}
	p := New(plan)
	put(t, p, "t.put", "cup")
	for range 2 {
		put(t, p, "d.fill", "coin")
		run(p, 0.2, plcio.Image{})
	}
	push := plan.State("d.push.extend")
	for _, on := range []bool{true, false} {
		for range int(0.4 / dt) {
			p.v[push] = b2f(on)
			p.Step(dt, plcio.Image{})
		}
	}
	if len(p.parts) != 2 || len(p.parts[0].loads) != 1 || p.parts[0].loads[0].kind != "coin" {
		t.Errorf("one coin fell into the cup and one is left in the stack: %+v", p.parts)
	}
}
