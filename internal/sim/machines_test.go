package sim

// Machines move as their drives say: valves with a middle position, throttles, compressed air,
// ramps, encoders and force limits (ADR 0003, K2 to K4).

import (
	"math"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// rig is a table along x, a lane beside it at y 200 and a belt at y 500, with:
//   - c, a cylinder on a closed-centre 5/3-way valve that moves 100 mm out at 100 mm/s and back
//     at 50 mm/s, with air from the key switch supply;
//   - jaws at x 150 whose cylinder grip is on an exhaust-centre valve, and jaws at x 450 whose
//     cylinder grip2 is on a closed-centre one with air from supply. Both close 30 mm from
//     each side onto a workpiece between them;
//   - push, an axis with a force limit and a ramp of 0.5 s that moves a ram from x 600 along the
//     table, and shove, one without, along the lane;
//   - lift, a positioning axis of 100 mm with a ramp of 0.5 s and a target at 80 mm;
//   - turn, a turntable, and the encoder turnCount that counts each 90° it turns;
//   - the belt, which a motor controller runs at 100 mm/s with a ramp of 0.5 s, and the
//     encoder beltCount that counts each 10 mm it runs.
func rig(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	jaws := func(id, node, cylinder string) string {
		return strings.NewReplacer("ID", id, "NODE", node, "CYL", cylinder).Replace(`
			{"type":"gripper","id":"ID","cylinder":"CYL","tip":"NODE","reach":15},
			{"type":"solid","id":"IDl","label":"The left jaw of ID","node":"NODEl","box":{"from":[-5,40,0],"to":[5,50,20]}},
			{"type":"solid","id":"IDr","label":"The right jaw of ID","node":"NODEr","box":{"from":[-5,-50,0],"to":[5,-40,20]}},`)
	}
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-stacks",
			"modules":[{"id":"m","module":"rig"}]}`)},
		"modules/rig/module.json": {Data: []byte(`{"format":2,"id":"rig","version":1,"name":"Rig",
			"model":[{"name":"tip","position":[150,0,10]},{"name":"tipl","position":[150,0,0]},{"name":"tipr","position":[150,0,0]},
				{"name":"tip2","position":[450,0,10]},{"name":"tip2l","position":[450,0,0]},{"name":"tip2r","position":[450,0,0]},
				{"name":"ram","position":[600,0,0]},{"name":"ram2","position":[600,200,0]}],
			"joints":[
				{"node":"tipl","type":"prismatic","axis":[0,-1,0],"range":[30,0],"driver":"grip.position"},
				{"node":"tipr","type":"prismatic","axis":[0,1,0],"range":[30,0],"driver":"grip.position"},
				{"node":"tip2l","type":"prismatic","axis":[0,-1,0],"range":[30,0],"driver":"grip2.position"},
				{"node":"tip2r","type":"prismatic","axis":[0,1,0],"range":[30,0],"driver":"grip2.position"},
				{"node":"ram","type":"prismatic","axis":[1,0,0],"range":[0,100],"driver":"push.position"},
				{"node":"ram2","type":"prismatic","axis":[1,0,0],"range":[0,100],"driver":"shove.position"}],
			"devices":[
				{"type":"key","id":"supply"},
				{"type":"cylinder","id":"c","valve":"closedCentre","rest":"retracted","stroke":100,"speed":100,"retractSpeed":50,"air":"supply.active"},
				{"type":"cylinder","id":"grip","valve":"exhaustCentre","rest":"extended","stroke":30,"speed":300},
				{"type":"cylinder","id":"grip2","valve":"closedCentre","rest":"extended","stroke":30,"speed":300,"air":"supply.active"},` +
			jaws("g", "tip", "grip") + jaws("g2", "tip2", "grip2") + `
				{"type":"axis","id":"push","stroke":100,"speed":100,"ramp":0.5,"limited":true},
				{"type":"solid","id":"pusher","label":"The pusher","node":"ram","box":{"from":[-10,-10,0],"to":[0,10,20]}},
				{"type":"axis","id":"shove","stroke":100,"speed":100},
				{"type":"solid","id":"shover","label":"The shover","node":"ram2","box":{"from":[-10,-10,0],"to":[0,10,20]}},
				{"type":"axis","id":"lift","stroke":100,"speed":100,"ramp":0.5,"targets":[0,80]},
				{"type":"axis","id":"turn","stroke":360,"speed":360,"wrap":true},
				{"type":"encoder","id":"turnCount","axis":"turn","resolution":90},
				{"type":"motorController","id":"motor"},
				{"type":"motorController","id":"drive"},
				{"type":"axis","id":"dial","stroke":360,"speed":90,"wrap":true,"forward":"drive.forward","backward":"drive.backward","factor":"drive.factor","detent":{"every":45,"catch":5}},
				{"type":"encoder","id":"beltCount","transport":"belt","resolution":10}],
			"transport":[{"id":"table","static":true,"path":{"line":{"from":[0,0,0],"to":[900,0,0]}}},
				{"id":"lane","static":true,"path":{"line":{"from":[0,200,0],"to":[900,200,0]}}},
				{"id":"belt","drive":"motor.forward","reverse":"motor.backward","speed":100,"ramp":0.5,"path":{"line":{"from":[0,500,0],"to":[3000,500,0]}}}],
			"actions":[{"id":"at150","type":"placeWorkpiece","transport":"table","at":150},{"id":"at450","type":"placeWorkpiece","transport":"table","at":450},
				{"id":"at680","type":"placeWorkpiece","transport":"table","at":680},{"id":"lane680","type":"placeWorkpiece","transport":"lane","at":680},
				{"id":"belt100","type":"placeWorkpiece","transport":"belt","at":100}]}`)},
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

// steps runs the rig for a time with no PLC, calling each after every step.
func steps(p *Plant, seconds float64, each func()) {
	for range int(math.Round(seconds / dt)) {
		p.Step(dt, plcio.Image{})
		if each != nil {
			each()
		}
	}
}

// A cylinder without compressed air does not move. With air it moves out at its speed and back
// at the slower speed of its other throttle, and on a closed-centre valve it stops where it is
// as both coils go off.
func TestACylinderMovesByItsValveAndItsAir(t *testing.T) {
	p, plan := rig(t)
	set(t, p, plan, "m.c.extend", 1)
	steps(p, 0.3, nil)
	if pos := state(t, p, plan, "m.c.position"); pos != 0 {
		t.Fatalf("without air it stays in: %v", pos)
	}
	if err := p.SetControl("m.supply", true); err != nil {
		t.Fatal(err)
	}
	steps(p, 0.3, nil)
	if pos := state(t, p, plan, "m.c.position"); math.Abs(pos-0.3) > 0.005 {
		t.Errorf("it goes out 30 mm in 0.3 s: %v", pos)
	}
	set(t, p, plan, "m.c.extend", 0)
	steps(p, 0.5, nil)
	if pos := state(t, p, plan, "m.c.position"); math.Abs(pos-0.3) > 0.005 {
		t.Errorf("in the middle position it stays where it is: %v", pos)
	}
	set(t, p, plan, "m.c.retract", 1)
	steps(p, 0.3, nil)
	if pos := state(t, p, plan, "m.c.position"); math.Abs(pos-0.15) > 0.005 {
		t.Errorf("it goes back 15 mm in 0.3 s: %v", pos)
	}
	if err := p.SetControl("m.supply", false); err != nil {
		t.Fatal(err)
	}
	steps(p, 0.3, nil)
	if pos := state(t, p, plan, "m.c.position"); math.Abs(pos-0.15) > 0.005 {
		t.Errorf("as the air goes off it stops: %v", pos)
	}
}

// Jaws on an exhaust-centre valve let go of what they hold as both coils go off, while jaws on a
// closed-centre valve keep holding it, until their air goes off.
func TestJawsLetGoWhenTheirCylinderHasNoForce(t *testing.T) {
	p, plan := rig(t)
	if err := p.SetControl("m.supply", true); err != nil {
		t.Fatal(err)
	}
	put(t, p, "m.at150", "base")
	put(t, p, "m.at450", "base")
	set(t, p, plan, "m.grip.retract", 1)
	set(t, p, plan, "m.grip2.retract", 1)
	steps(p, 0.3, nil)
	if state(t, p, plan, "m.g.holding") != 1 || state(t, p, plan, "m.g2.holding") != 1 {
		t.Fatalf("both jaws close on their workpieces: %v %v", state(t, p, plan, "m.g.holding"), state(t, p, plan, "m.g2.holding"))
	}
	set(t, p, plan, "m.grip.retract", 0)
	set(t, p, plan, "m.grip2.retract", 0)
	steps(p, 0.3, nil)
	if state(t, p, plan, "m.g.holding") != 0 {
		t.Error("jaws let go free let go of what they held")
	}
	if state(t, p, plan, "m.g2.holding") != 1 {
		t.Error("jaws held by a closed centre keep holding")
	}
	if err := p.SetControl("m.supply", false); err != nil {
		t.Fatal(err)
	}
	steps(p, 0.1, nil)
	if state(t, p, plan, "m.g2.holding") != 0 {
		t.Error("as their air goes off they let go too")
	}
	for _, w := range p.Workpieces() {
		if w.On != "m.table" {
			t.Errorf("what they let go of stands on the table: %+v", w)
		}
	}
}

// An axis with a ramp takes 0.5 s to get up to its speed, and runs on as long to stop as its
// drive goes off.
func TestAnAxisRampsUpAndDown(t *testing.T) {
	p, plan := rig(t)
	set(t, p, plan, "m.push.forward", 1)
	steps(p, 0.25, nil)
	if v := state(t, p, plan, "m.push.value"); math.Abs(v-6.25) > 0.3 {
		t.Errorf("in the first 0.25 s it gets 6.25 mm: %v", v)
	}
	steps(p, 0.25, nil)
	set(t, p, plan, "m.push.forward", 0)
	steps(p, 1, nil)
	if v := state(t, p, plan, "m.push.value"); math.Abs(v-50) > 0.5 {
		t.Errorf("up to speed in 25 mm and down from it in another 25 mm: %v", v)
	}
	if state(t, p, plan, "m.push.moving") != 0 {
		t.Error("then it stands")
	}
}

// A positioning axis with a ramp brakes in time to stop right at its target, and takes as long
// as speeding up and braking add.
func TestAPositioningAxisBrakesToStopAtItsTarget(t *testing.T) {
	p, plan := rig(t)
	set(t, p, plan, "m.lift.record0", 1)
	set(t, p, plan, "m.lift.go", 1)
	highest, took, steps := 0.0, 0.0, 0
	for range int(3 / dt) {
		p.Step(dt, plcio.Image{})
		steps++
		highest = math.Max(highest, state(t, p, plan, "m.lift.value"))
		if took == 0 && state(t, p, plan, "m.lift.done") == 1 {
			took = float64(steps) * dt
		}
	}
	if v := state(t, p, plan, "m.lift.value"); v != 80 || highest > 80+1e-9 || state(t, p, plan, "m.lift.done") != 1 {
		t.Errorf("it stops at 80 mm and never beyond: at %v, highest %v", v, highest)
	}
	if math.Abs(took-1.3) > 0.05 {
		t.Errorf("0.8 s at its speed, and half a ramp each to speed up and to brake: %v s", took)
	}
}

// An axis with a force limit stops on the workpiece it runs into, and that is no collision. One
// without runs into it. As what stopped it goes away, it ramps up again.
func TestAnAxisWithAForceLimitStopsOnWhatItPresses(t *testing.T) {
	p, plan := rig(t)
	put(t, p, "m.at680", "base")
	put(t, p, "m.lane680", "base")
	set(t, p, plan, "m.push.forward", 1)
	set(t, p, plan, "m.shove.forward", 1)
	steps(p, 2, nil)
	if v := state(t, p, plan, "m.push.value"); math.Abs(v-60) > 0.5 {
		t.Errorf("the ram stops on the workpiece 60 mm out: %v", v)
	}
	hits := strings.Join(p.Hits(), "; ")
	if strings.Contains(hits, "pusher") || !strings.Contains(hits, "shover") {
		t.Errorf("only the axis without a force limit hits the workpiece: %s", hits)
	}
	for _, w := range p.Workpieces() {
		if w.On == "m.table" {
			if err := p.Take(w.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	steps(p, 0.25, nil)
	if v := state(t, p, plan, "m.push.value"); math.Abs(v-66.25) > 0.3 {
		t.Errorf("as the workpiece is taken away, it ramps up again from where it stood: %v", v)
	}
}

// An encoder on a belt counts each 10 mm it runs, up forward and down backward, with track a
// ahead of b forward and behind it backward, and its reset sets it to 0.
func TestAnEncoderCountsHowFarABeltRuns(t *testing.T) {
	p, plan := rig(t)
	set(t, p, plan, "m.motor.clockwise", 1)
	var rises []float64 // b as a rises
	a := 0.0
	track := func() {
		if now := state(t, p, plan, "m.beltCount.a"); now != a {
			if now == 1 {
				rises = append(rises, state(t, p, plan, "m.beltCount.b"))
			}
			a = now
		}
	}
	steps(p, 2, track)
	if c := state(t, p, plan, "m.beltCount.count"); c != 17 {
		t.Errorf("25 mm while it ramps up and 150 mm after: count %v", c)
	}
	if len(rises) < 10 || slices.Contains(rises, 1) {
		t.Errorf("forward, a comes on while b is off: %v", rises)
	}
	set(t, p, plan, "m.motor.clockwise", 0)
	steps(p, 1, nil)
	if c := state(t, p, plan, "m.beltCount.count"); c != 20 {
		t.Errorf("it runs on 25 mm as it stops: count %v", c)
	}
	set(t, p, plan, "m.motor.counterclockwise", 1)
	rises = nil
	steps(p, 2, track)
	if c := state(t, p, plan, "m.beltCount.count"); c != 2 {
		t.Errorf("backward it counts down as far: count %v", c)
	}
	if len(rises) < 10 || slices.Contains(rises, 0) {
		t.Errorf("backward, a comes on while b is on: %v", rises)
	}
	set(t, p, plan, "m.beltCount.reset", 1)
	steps(p, 0.01, nil)
	if c := state(t, p, plan, "m.beltCount.count"); c != 0 {
		t.Errorf("reset sets it to 0: %v", c)
	}
}

// An encoder on a turntable counts on through each turn.
func TestAnEncoderCountsTheTurnsOfATurntable(t *testing.T) {
	p, plan := rig(t)
	set(t, p, plan, "m.turn.forward", 1)
	steps(p, 2.01, nil)
	if c := state(t, p, plan, "m.turnCount.count"); c != 8 {
		t.Errorf("two turns are eight counts of 90°: %v", c)
	}
}

// An axis that follows a motor controller turns at half its speed while the controller creeps,
// as a dial does that slows down before it stops at a station.
func TestAnAxisCreepsWithItsMotorController(t *testing.T) {
	p, plan := rig(t)
	set(t, p, plan, "m.drive.clockwise", 1)
	steps(p, 1, nil)
	if v := state(t, p, plan, "m.dial.value"); math.Abs(v-90) > 0.5 {
		t.Errorf("90° in a second at full speed: %v", v)
	}
	set(t, p, plan, "m.drive.creep", 1)
	steps(p, 1, nil)
	if v := state(t, p, plan, "m.dial.value"); math.Abs(v-135) > 0.5 {
		t.Errorf("45° more in a second creeping: %v", v)
	}
}

// A dial whose motor stops a little past a station runs back onto it, as the cam of an
// indexing drive settles it there, and one that stops further off stays where it stopped.
func TestADetentSettlesAStoppedAxis(t *testing.T) {
	p, plan := rig(t)
	set(t, p, plan, "m.drive.clockwise", 1)
	steps(p, 0.52, nil)
	set(t, p, plan, "m.drive.clockwise", 0)
	steps(p, 0.2, nil)
	if v := state(t, p, plan, "m.dial.value"); math.Abs(v-45) > 1e-6 {
		t.Errorf("stopped at about 47°, it settles at 45°: %v", v)
	}
	set(t, p, plan, "m.drive.clockwise", 1)
	steps(p, 0.15, nil)
	set(t, p, plan, "m.drive.clockwise", 0)
	steps(p, 0.2, nil)
	if v := state(t, p, plan, "m.dial.value"); math.Abs(v-58.5) > 0.5 {
		t.Errorf("stopped 13.5° past the station, beyond its catch, it stays: %v", v)
	}
}

// A belt with a ramp carries a workpiece half as far while it gets up to speed, and on as far
// again as its drive goes off, both ways.
func TestABeltRampsUpAndRunsOn(t *testing.T) {
	p, plan := rig(t)
	put(t, p, "m.belt100", "base")
	set(t, p, plan, "m.motor.clockwise", 1)
	steps(p, 0.5, nil)
	if s := p.Workpieces()[0].S; math.Abs(s-125) > 0.5 {
		t.Errorf("25 mm in the first 0.5 s: at %v", s)
	}
	steps(p, 0.5, nil)
	set(t, p, plan, "m.motor.clockwise", 0)
	steps(p, 1, nil)
	if s := p.Workpieces()[0].S; math.Abs(s-200) > 0.5 {
		t.Errorf("50 mm more at its speed and 25 mm as it runs down: at %v", s)
	}
	set(t, p, plan, "m.motor.counterclockwise", 1)
	steps(p, 1, nil)
	if s := p.Workpieces()[0].S; math.Abs(s-125) > 0.5 {
		t.Errorf("backwards 25 mm as it ramps up and 50 mm at its speed: at %v", s)
	}
}

// track is a car 50 mm up on a path joint: 200 mm along x, then a quarter turn to the left
// round (200, 100), which an axis drives along in 1 s. gap is the same with an arc that starts
// 10 mm off the end of the line.
func track(t *testing.T, gap bool) (*Plant, *model.Plan, error) {
	t.Helper()
	center := "[200,100]"
	if gap {
		center = "[210,100]"
	}
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-stacks","modules":[{"id":"m","module":"track"}]}`)},
		"modules/track/module.json": {Data: []byte(`{"format":2,"id":"track","version":1,"name":"Track",
			"model":[{"name":"car","position":[0,0,50]}],
			"joints":[{"node":"car","type":"path","range":[0,357.0796326794897],"driver":"drive.position",
				"path":[{"line":{"from":[0,0,0],"to":[200,0,0]}},{"arc":{"center":` + center + `,"radius":100,"z":0,"start":-90,"sweep":90}}]}],
			"devices":[{"type":"axis","id":"drive","stroke":357.0796326794897,"speed":357.0796326794897},
				{"type":"solid","id":"car","label":"The car","node":"car","box":{"from":[0,-10,0],"to":[20,10,20]}}]}`)},
	}, testLayer, stacks, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		return nil, nil, err
	}
	return New(plan), plan, nil
}

// A path joint moves its node along lines and arcs, and turns it as the path turns: the front
// of the car points along x on the line and along y at the end of the arc. Pieces that do not
// join are refused.
func TestAPathJointMovesItsNodeAlongLinesAndArcs(t *testing.T) {
	p, plan, err := track(t, false)
	if err != nil {
		t.Fatal(err)
	}
	front := func() model.Point { return plan.Solids[0].Chain.Apply(model.Point{X: 20}, p.v) }
	if f := front(); dist(f, model.Point{X: 20, Z: 50}) > 1e-6 {
		t.Errorf("at rest its front is 20 mm along x: %+v", f)
	}
	set(t, p, plan, "m.drive.forward", 1)
	steps(p, 0.5, nil)
	if f := front(); dist(f, model.Point{X: 178.54 + 20, Z: 50}) > 0.5 {
		t.Errorf("half way, it is still on the line: %+v", f)
	}
	steps(p, 0.6, nil)
	if f := front(); dist(f, model.Point{X: 300, Y: 120, Z: 50}) > 1e-6 {
		t.Errorf("at the end it has turned left, its front 20 mm along y from (300, 100): %+v", f)
	}
	if _, _, err := track(t, true); err == nil || !strings.Contains(err.Error(), "does not start where piece 1 ends") {
		t.Errorf("pieces that do not join are refused: %v", err)
	}
}
