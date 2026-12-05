package sim

// Sensors look along rays that meet the real shapes of workpieces and of machine parts
// (ADR 0003, K26, K27, K29, K32, K38).

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// sensing is a set of a cup 40 mm across with a floor 3 mm up, a bright peg 20 mm across, a bead
// 20 mm across at its ends and 40 mm 12 mm up, a coin 2 mm thick, cups of steel and of
// aluminium, and coins and blue water that fill a cup 2 mm for each. A cup weighs 30 g, a
// coin 8 g, and each unit of water 5 g. A cup has the code 11 and an RFID tag of four
// words, and a coin the code 22.
var sensing = fstest.MapFS{
	"workpieces/test-sensing.json": {Data: []byte(`{"format":2,"id":"test-sensing","diameter":40,"height":25,
		"points":[[0,0],[20,0],[20,25],[17.5,25],[17.5,3],[0,3]],
		"kinds":[
			{"id":"cup","label":"Cup","family":"cup","reflectivity":20,"mass":30,"code":11,"tag":4,"material":{"type":"MeshLambertMaterial","color":"#333333"}},
			{"id":"peg","label":"Peg","family":"peg","reflectivity":80,"points":[[0,0],[10,0],[10,25],[0,25]],"material":{"type":"MeshLambertMaterial","color":"#888888"}},
			{"id":"bead","label":"Bead","family":"bead","points":[[0,0],[10,0],[20,12],[10,25],[0,25]],"material":{"type":"MeshLambertMaterial","color":"#888888"}},
			{"id":"coin","label":"Coin","family":"coin","height":2,"mass":8,"code":22,"points":[[0,0],[8,0],[8,2],[0,2]],"material":{"type":"MeshLambertMaterial","color":"#ccaa33"}},
			{"id":"steel","label":"Steel","family":"cup","metal":true,"material":{"type":"MeshLambertMaterial","color":"#aaaaaa"}},
			{"id":"alu","label":"Aluminium","family":"cup","metal":true,"inductive":0.4,"material":{"type":"MeshLambertMaterial","color":"#cccccc"}}],
		"marks":[{"id":"coins","label":"Coins","fill":2},
			{"id":"water","label":"Water","fill":2,"dielectric":80,"mass":5,"material":{"type":"MeshLambertMaterial","color":"#3366cc"}}]}`)},
}

// lab is a table along x from 0 to 900. At x 400 a cylinder swings a flap, a metal machine
// part that sends back 70 % of the light, from y -80 to -60 forward to -30 to -10, into:
//   - gate, a through-beam along x at y -20, whose emitter and receiver sit inside housings;
//   - near, an inductive sensor 5 mm from where the flap comes to;
//   - eye, a diffuse sensor that reaches 90 mm, from y 50;
//   - rod, a distance sensor that looks along -y from y 100.
//
// At x 200, guarded sees across the table behind a guard that sends back nothing, and slant
// looks down at 45° into a cup there. At x 300, side and sideLow measure sideways to a bead at
// 12 mm and 3 mm high. At x 600, 100 mm up, sonar is an ultrasonic sensor with a cone of 40°
// and spot looks straight down. At x 800, fall is a through-beam 500 mm up.
//
// A bench runs beside the table at y 300. At x 100, probe is an inductive sensor that reaches
// 10 mm, 8 mm from a cup. At x 300, under and underEye look up from 12 mm below the bench,
// a capacitive and a diffuse sensor that reach 14 mm. At x 500, level is a capacitive sensor
// tuned to water that reaches 10 mm, 5 mm beside a cup and 10 mm up. At x 700, colour looks
// down, taught dark grey, gold and blue. At x 850, grid is a light grid of six beams across
// the bench, 6 mm apart from 1.5 mm up.
//
// At x 400, code reads the code of what is below, and id its id. At x 600, rfid reads the
// tag of what is on the bench from 20 mm below it.
//
// A pan at y 600 stands on a scale that weighs up to 1000 g and switches from 50 g.
func lab(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-sensing",
			"modules":[{"id":"plc","module":"test-plc"},{"id":"m","module":"lab"}],
			"wires":[{"from":"plc.X1.Q0","to":"m.W.flap"}],
			"plc":{"signals":[{"address":"QB0Bit00","name":"flap"}]}}`)},
		"modules/lab/module.json": {Data: []byte(`{"format":2,"id":"lab","version":1,"name":"Lab",
			"model":[{"name":"flap","position":[400,0,0]}],
			"joints":[{"node":"flap","type":"prismatic","axis":[0,1,0],"range":[0,50],"driver":"swing.position"}],
			"devices":[
				{"type":"cylinder","id":"swing","valve":"monostable","rest":"retracted","stroke":50,"speed":500},
				{"type":"solid","id":"plate","label":"The flap","node":"flap","metal":true,"reflectivity":70,"box":{"from":[-5,-80,0],"to":[5,-60,40]}},
				{"type":"solid","id":"housing","label":"The housing","box":{"from":[375,-25,15],"to":[385,-15,25]}},
				{"type":"solid","id":"receiver","label":"The receiver","box":{"from":[415,-25,15],"to":[425,-15,25]}},
				{"type":"solid","id":"guard","label":"The guard","box":{"from":[190,-40,0],"to":[210,-35,30]}},
				{"type":"sensor","id":"gate","origin":[380,-20,20],"direction":[1,0,0],"reach":40,"detect":"beam","threshold":50},
				{"type":"sensor","id":"near","origin":[400,-5,20],"direction":[0,-1,0],"reach":8,"detect":"metal"},
				{"type":"sensor","id":"eye","origin":[400,50,20],"direction":[0,-1,0],"reach":90,"detect":"reflection","threshold":50},
				{"type":"distanceSensor","id":"rod","origin":[400,100,20],"direction":[0,-1,0],"min":0,"reach":300,"surface":300,"threshold":120},
				{"type":"sensor","id":"guarded","origin":[200,-60,10],"direction":[0,1,0],"reach":100,"detect":"reflection","threshold":10},
				{"type":"distanceSensor","id":"slant","origin":[160,0,65],"direction":[1,0,-1],"min":0,"reach":200,"surface":200,"threshold":0},
				{"type":"distanceSensor","id":"side","origin":[300,-100,12],"direction":[0,1,0],"min":0,"reach":200,"surface":200,"threshold":0},
				{"type":"distanceSensor","id":"sideLow","origin":[300,-100,3],"direction":[0,1,0],"min":0,"reach":200,"surface":200,"threshold":0},
				{"type":"distanceSensor","id":"sonar","origin":[600,0,100],"cone":40,"min":0,"reach":100,"surface":100,"threshold":90},
				{"type":"distanceSensor","id":"spot","origin":[600,0,100],"min":0,"reach":100,"surface":100,"threshold":90},
				{"type":"sensor","id":"fall","origin":[800,-50,500],"direction":[0,1,0],"reach":100,"detect":"beam","threshold":50},
				{"type":"sensor","id":"probe","origin":[100,272,12],"direction":[0,1,0],"reach":10,"detect":"metal"},
				{"type":"sensor","id":"under","origin":[300,300,-12],"direction":[0,0,1],"reach":14,"detect":"capacitive"},
				{"type":"sensor","id":"underEye","origin":[300,300,-12],"direction":[0,0,1],"reach":14,"detect":"reflection","threshold":0},
				{"type":"sensor","id":"level","origin":[500,275,10],"direction":[0,1,0],"reach":10,"detect":"capacitive","threshold":20},
				{"type":"sensor","id":"colour","origin":[700,300,100],"direction":[0,0,-1],"reach":200,"detect":"colour","colours":["#333333","#ccaa33","#3366cc"]},
				{"type":"lightGrid","id":"grid","origin":[850,250,1.5],"direction":[0,1,0],"reach":100,"beams":6,"pitch":[0,0,6]},
				{"type":"scale","id":"scale","transport":"pan","max":1000,"threshold":50},
				{"type":"codeReader","id":"code","origin":[400,300,100],"direction":[0,0,-1],"reach":200},
				{"type":"codeReader","id":"id","origin":[400,300,100],"direction":[0,0,-1],"reach":200,"gives":"id"},
				{"type":"rfid","id":"rfid","origin":[600,300,-20],"direction":[0,0,1],"reach":30}],
			"transport":[{"id":"top","static":true,"path":{"line":{"from":[0,0,0],"to":[900,0,0]}}},
				{"id":"bench","static":true,"path":{"line":{"from":[0,300,0],"to":[900,300,0]}}},
				{"id":"pan","static":true,"path":{"line":{"from":[0,600,0],"to":[100,600,0]}}}],
			"actions":[{"id":"at200","type":"placeWorkpiece","transport":"top","at":200},{"id":"at300","type":"placeWorkpiece","transport":"top","at":300},
				{"id":"at630","type":"placeWorkpiece","transport":"top","at":630},
				{"id":"b100","type":"placeWorkpiece","transport":"bench","at":100},{"id":"b300","type":"placeWorkpiece","transport":"bench","at":300},
				{"id":"b500","type":"placeWorkpiece","transport":"bench","at":500},{"id":"b700","type":"placeWorkpiece","transport":"bench","at":700},
				{"id":"b850","type":"placeWorkpiece","transport":"bench","at":850},
				{"id":"b400","type":"placeWorkpiece","transport":"bench","at":400},{"id":"b600","type":"placeWorkpiece","transport":"bench","at":600},{"id":"onPan","type":"placeWorkpiece","transport":"pan","at":50},
				{"id":"clear","type":"clearTransport","transport":"bench"}],
			"terminal":{"connectors":[{"id":"W","type":"wires","pins":[{"pin":"flap","drives":"swing.extend"}]}]}}`)},
	}, testLayer, sensing, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return New(plan), plan
}

// state is the value of a state of the lab by its name.
func state(t *testing.T, p *Plant, plan *model.Plan, name string) float64 {
	t.Helper()
	for i, n := range plan.States {
		if n == name {
			return p.v[i]
		}
	}
	t.Fatalf("no state %s", name)
	return 0
}

// A machine part swung into a beam blocks it, an inductive sensor sees it when it is metal, a
// diffuse one by how much light it sends back, and a distance sensor measures to it. The
// housings of the beam's emitter and receiver do not block it.
func TestSensorsSeeMachineParts(t *testing.T) {
	p, plan := lab(t)
	run(p, 0.2, plcio.Image{})
	for _, s := range []string{"m.gate.detected", "m.near.detected", "m.eye.detected"} {
		if state(t, p, plan, s) != 0 {
			t.Errorf("with the flap back, %s is off", s)
		}
	}
	if d := state(t, p, plan, "m.rod.distance"); math.Abs(d-160) > 1e-6 {
		t.Errorf("the rod sensor measures 160 mm to the flap back: %v", d)
	}
	run(p, 0.3, outputs(t, plan, "flap"))
	for _, s := range []string{"m.gate.detected", "m.near.detected", "m.eye.detected"} {
		if state(t, p, plan, s) != 1 {
			t.Errorf("with the flap forward, %s is on", s)
		}
	}
	if d := state(t, p, plan, "m.rod.distance"); math.Abs(d-110) > 1e-6 {
		t.Errorf("the rod sensor measures 110 mm to the flap forward: %v", d)
	}
}

// A diffuse sensor sees the first surface its ray meets: behind a machine part that sends
// back nothing, a bright workpiece stays hidden.
func TestAMachinePartHidesWhatIsBehindIt(t *testing.T) {
	p, plan := lab(t)
	put(t, p, "m.at200", "peg")
	run(p, 0.01, plcio.Image{})
	if state(t, p, plan, "m.guarded.detected") != 0 {
		t.Error("the guard hides the peg")
	}
}

// A distance sensor measures to the real shape: sideways to a bead as wide as it is at that
// height, and slanting into a cup to its inner wall, or to the level of what is in it.
func TestADistanceSensorMeetsTheRealShape(t *testing.T) {
	p, plan := lab(t)
	put(t, p, "m.at300", "bead")
	cup := put(t, p, "m.at200", "cup")
	run(p, 0.01, plcio.Image{})
	for name, want := range map[string]float64{"m.side.distance": 80, "m.sideLow.distance": 87.5, "m.slant.distance": 57.5 * math.Sqrt2} {
		if d := state(t, p, plan, name); math.Abs(d-want) > 1e-6 {
			t.Errorf("%s is %v, not %v", name, d, want)
		}
	}
	p.parts[cup].marks = map[string]float64{"coins": 5}
	run(p, 0.01, plcio.Image{})
	if d := state(t, p, plan, "m.slant.distance"); math.Abs(d-52*math.Sqrt2) > 1e-6 {
		t.Errorf("slanting into the filled cup, it meets the coins 13 mm up: %v", d)
	}
}

// An ultrasonic sensor sees a peg beside where it points, within its cone, which a sensor
// with a single ray misses.
func TestAnUltrasonicSensorSeesWithinItsCone(t *testing.T) {
	p, plan := lab(t)
	put(t, p, "m.at630", "peg")
	run(p, 0.01, plcio.Image{})
	if d := state(t, p, plan, "m.sonar.distance"); math.Abs(d-75/math.Cos(20*math.Pi/180)) > 1e-6 || state(t, p, plan, "m.sonar.detected") != 1 {
		t.Errorf("the cone meets the peg's top at its edge: %v", d)
	}
	if d := state(t, p, plan, "m.spot.distance"); d != 100 || state(t, p, plan, "m.spot.detected") != 0 {
		t.Errorf("the single ray sees the table: %v", d)
	}
}

// A coin that falls through a beam faster than its thickness each step is seen all the same.
func TestASensorSeesWhatPassesWithinAStep(t *testing.T) {
	p, plan := lab(t)
	drop(p, "coin", model.Point{X: 800, Z: 2500})
	seen, fast := false, 0.0
	for range 400 {
		before := p.world(&p.parts[0]).Z
		p.Step(0.002, plcio.Image{})
		if len(p.parts) == 0 {
			break
		}
		if z := p.world(&p.parts[0]).Z; z < 500 && before > 502 {
			fast = before - z
		}
		seen = seen || state(t, p, plan, "m.fall.detected") == 1
	}
	if fast <= 2 || !seen {
		t.Errorf("the coin, falling %v mm in the step it passes, is seen", fast)
	}
}

// An inductive sensor sees steel 8 mm away within its range of 10 mm, but not aluminium,
// which it sees only within 4 mm (K29).
func TestAnInductiveSensorSeesMetalByItsRange(t *testing.T) {
	for kind, want := range map[string]float64{"steel": 1, "alu": 0, "cup": 0} {
		p, plan := lab(t)
		put(t, p, "m.b100", kind)
		run(p, 0.01, plcio.Image{})
		if got := state(t, p, plan, "m.probe.detected"); got != want {
			t.Errorf("a %s cup: %v", kind, got)
		}
	}
}

// Under a cup lying with its opening down, a capacitive sensor sees the cup by its outline,
// as its field takes in the rim, where a diffuse one looks into the opening at a floor beyond
// its reach (K27, K30).
func TestACapacitiveSensorSeesABodyByItsOutline(t *testing.T) {
	p, plan := lab(t)
	put(t, p, "m.b300", "cup!")
	run(p, 0.01, plcio.Image{})
	if state(t, p, plan, "m.under.detected") != 1 || state(t, p, plan, "m.underEye.detected") != 0 {
		t.Errorf("the capacitive sensor sees the cup, the diffuse one does not: %v %v", state(t, p, plan, "m.under.detected"), state(t, p, plan, "m.underEye.detected"))
	}
}

// A capacitive sensor tuned to water looks through the wall of a cup and sees water in it
// once the water stands above its height (K30).
func TestACapacitiveSensorSeesThroughAWall(t *testing.T) {
	for units, want := range map[float64]float64{0: 0, 2: 0, 5: 1} {
		p, plan := lab(t)
		i := put(t, p, "m.b500", "cup")
		p.parts[i].marks = map[string]float64{"water": units}
		run(p, 0.01, plcio.Image{})
		if got := state(t, p, plan, "m.level.detected"); got != want {
			t.Errorf("with water %v mm up, it is %v", 3+2*units, got)
		}
	}
}

// A colour sensor says which of its taught colours the first surface it sees has: a cup's,
// the water in it, or none for a peg (K31).
func TestAColourSensorTellsItsTaughtColours(t *testing.T) {
	for _, c := range []struct {
		kind  string
		water float64
		want  float64
	}{{"cup", 0, 1}, {"coin", 0, 2}, {"cup", 3, 3}, {"peg", 0, 0}} {
		p, plan := lab(t)
		i := put(t, p, "m.b700", c.kind)
		p.parts[i].marks = map[string]float64{"water": c.water}
		run(p, 0.01, plcio.Image{})
		got := state(t, p, plan, "m.colour.value")
		if got != c.want || state(t, p, plan, "m.colour.detected") != b2f(c.want > 0) {
			t.Errorf("a %s with water %v: colour %v", c.kind, c.water, got)
		}
		for k := 1; k <= 3; k++ {
			if state(t, p, plan, fmt.Sprintf("m.colour.colour%d", k)) != b2f(float64(k) == c.want) {
				t.Errorf("a %s with water %v: colour%d is wrong", c.kind, c.water, k)
			}
		}
	}
}

// A light grid says which of its beams a workpiece breaks, how many, and the highest, as a
// grid that measures heights does (K33).
func TestALightGridSaysWhichBeamsAreBroken(t *testing.T) {
	for kind, highest := range map[string]float64{"cup": 4, "coin": 1} {
		p, plan := lab(t)
		put(t, p, "m.b850", kind)
		run(p, 0.01, plcio.Image{})
		if got := state(t, p, plan, "m.grid.highest"); got != highest || state(t, p, plan, "m.grid.count") != highest || state(t, p, plan, "m.grid.detected") != 1 {
			t.Errorf("a %s breaks beams 1 to %v: highest %v, count %v", kind, highest, got, state(t, p, plan, "m.grid.count"))
		}
		for k := 1; k <= 6; k++ {
			if got := state(t, p, plan, fmt.Sprintf("m.grid.beam%d", k)); got != b2f(float64(k) <= highest) {
				t.Errorf("a %s: beam %d is %v", kind, k, got)
			}
		}
	}
	p, plan := lab(t)
	run(p, 0.01, plcio.Image{})
	if state(t, p, plan, "m.grid.free") != 1 || state(t, p, plan, "m.grid.count") != 0 {
		t.Error("with nothing there, no beam is broken")
	}
	// The builder shows where the grid sees workpieces on the bench.
	if !slices.ContainsFunc(Marks(plan), func(m Mark) bool {
		return m.Label == "A sensor sees workpieces here" && math.Abs(m.At.X-850) < 1 && math.Abs(m.At.Y-300) < 1e-9
	}) {
		t.Error("the builder marks where the grid sees workpieces")
	}
}

// A scale weighs what stands on its pan, with what was filled into it and what stands on it
// in turn (K34).
func TestAScaleWeighsAllThatItCarries(t *testing.T) {
	p, plan := lab(t)
	i := put(t, p, "m.onPan", "cup")
	run(p, 0.01, plcio.Image{})
	if m := state(t, p, plan, "m.scale.mass"); m != 30 || state(t, p, plan, "m.scale.detected") != 0 {
		t.Errorf("an empty cup weighs 30 g, below the switching point: %v", m)
	}
	p.parts[i].marks = map[string]float64{"water": 4}
	p.parts[i].loads = append(p.parts[i].loads, load{kind: "coin", on: -1, off: model.Point{Z: 3}})
	run(p, 0.01, plcio.Image{})
	if m := state(t, p, plan, "m.scale.mass"); m != 58 || state(t, p, plan, "m.scale.detected") != 1 || math.Abs(state(t, p, plan, "m.scale.value")-0.58) > 1e-9 {
		t.Errorf("with 20 g of water and a coin of 8 g it weighs 58 g: %v, %v V", m, state(t, p, plan, "m.scale.value"))
	}
}

// set gives a state of the lab a value, as what drives it would.
func set(t *testing.T, p *Plant, plan *model.Plan, name string, value float64) {
	t.Helper()
	for i, n := range plan.States {
		if n == name {
			p.v[i] = value
			return
		}
	}
	t.Fatalf("no state %s", name)
}

// A code reader gives the code of the kind of the first workpiece it sees, or its id, and
// nothing for a kind without a code (K35).
func TestACodeReaderReadsTheCodeOrTheID(t *testing.T) {
	for kind, code := range map[string]float64{"cup": 11, "coin": 22, "bead": 0} {
		p, plan := lab(t)
		i := put(t, p, "m.b400", kind)
		run(p, 0.01, plcio.Image{})
		if got := state(t, p, plan, "m.code.value"); got != code || state(t, p, plan, "m.code.detected") != b2f(code > 0) {
			t.Errorf("a %s reads as %v", kind, got)
		}
		if got := state(t, p, plan, "m.id.value"); got != float64(p.parts[i].id) || state(t, p, plan, "m.id.detected") != 1 {
			t.Errorf("a %s has the id %d, not %v", kind, p.parts[i].id, got)
		}
	}
}

// An RFID reader sees no tag on a peg. It reads the tag of a cup through the bench, writes a word to it as write comes
// on, once, and reads it back; the word stays with the cup. A word beyond the tag is neither
// read nor written (K36).
func TestAnRFIDReaderReadsAndWritesATag(t *testing.T) {
	p, plan := lab(t)
	put(t, p, "m.b600", "peg")
	run(p, 0.01, plcio.Image{})
	if state(t, p, plan, "m.rfid.present") != 0 {
		t.Error("a peg carries no tag")
	}
	if err := p.RunAction("m.clear", nil); err != nil {
		t.Fatal(err)
	}
	i := put(t, p, "m.b600", "cup")
	set(t, p, plan, "m.rfid.address", 2)
	set(t, p, plan, "m.rfid.store", 7)
	run(p, 0.01, plcio.Image{})
	if state(t, p, plan, "m.rfid.present") != 1 || state(t, p, plan, "m.rfid.tag") != float64(p.parts[i].id) || state(t, p, plan, "m.rfid.data") != 0 {
		t.Errorf("the cup's empty tag is present: %v", p.parts[i].data)
	}
	set(t, p, plan, "m.rfid.write", 1)
	run(p, 0.01, plcio.Image{})
	set(t, p, plan, "m.rfid.store", 9)
	run(p, 0.01, plcio.Image{})
	if got := state(t, p, plan, "m.rfid.data"); got != 7 || !slices.Equal(p.Workpieces()[0].Data, []float64{0, 0, 7, 0}) {
		t.Errorf("it wrote 7 once, as write came on: %v, %v", got, p.Workpieces()[0].Data)
	}
	set(t, p, plan, "m.rfid.write", 0)
	set(t, p, plan, "m.rfid.address", 4)
	run(p, 0.01, plcio.Image{})
	set(t, p, plan, "m.rfid.write", 1)
	run(p, 0.01, plcio.Image{})
	if got := state(t, p, plan, "m.rfid.data"); got != 0 || len(p.parts[i].data) != 4 {
		t.Errorf("a word beyond the tag is neither read nor written: %v, %v", got, p.parts[i].data)
	}
}

// What is written to the tag of a part stays with it as it is set onto another one and taken
// off again.
func TestATagKeepsItsDataThroughJoining(t *testing.T) {
	p, _ := lab(t)
	o := put(t, p, "m.b100", "peg")
	w := put(t, p, "m.b600", "cup")
	p.parts[w].data = []float64{1, 2, 3, 4}
	p.attach(&p.parts[o], &p.parts[w], load{on: -1, off: model.Point{Z: 25}, dir: model.Point{X: 1}, bond: rests})
	if got := p.Workpieces()[0].Loads[0].Data; !slices.Equal(got, []float64{1, 2, 3, 4}) {
		t.Errorf("joined, the cup keeps its words: %v", got)
	}
	n, _, _ := p.detach(o, 0, []bool{true})
	if !slices.Equal(p.parts[n].data, []float64{1, 2, 3, 4}) {
		t.Errorf("taken off, the cup keeps its words: %v", p.parts[n].data)
	}
}
