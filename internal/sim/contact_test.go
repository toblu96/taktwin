package sim

// Sensors and grippers meet the shape of a workpiece: its profile, which way up it lies and
// what was joined onto it.

import (
	"errors"
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// shells are open cups with a floor 3 mm thick, 25 mm high and 40 mm across, and lids with a
// flat top that go onto them. Trays are flat blocks that blocks are put down on anywhere.
var shells = fstest.MapFS{
	"workpieces/test-shells.json": {Data: []byte(`{"format":2,"id":"test-shells","diameter":40,"height":25,
		"points":[[0,0],[20,0],[20,25],[17.5,25],[17.5,3],[0,3]],
		"kinds":[
			{"id":"shell","label":"Shell","family":"shell","material":{"type":"MeshLambertMaterial","color":"#c0392b"}},
			{"id":"lid","label":"Lid","family":"lid","height":10,"points":[[0,0],[17,0],[17,6],[20,6],[20,10],[0,10]],
				"onto":{"family":"shell","depth":6},"material":{"type":"MeshLambertMaterial","color":"#444444"}},
			{"id":"tray","label":"Tray","family":"tray","size":[80,60],"height":10,"material":{"type":"MeshLambertMaterial","color":"#888888"}},
			{"id":"block","label":"Block","family":"block","size":[30,30],"height":20,"onto":{"family":"tray","free":true},
				"material":{"type":"MeshLambertMaterial","color":"#2266aa"}}]}`)},
}

// shellStation is a table with a distance sensor 70 mm above it, and a suction cup with a lip
// 20 mm across on a cylinder that would take it down to 5 mm above the table, or 20 mm
// further over the table with across. limited is whether a pressure regulator turns the
// cylinder down.
func shellStation(t *testing.T, limited bool) (*Plant, *model.Plan) {
	t.Helper()
	return shellCell(t, `"limited":`+map[bool]string{true: "true", false: "false"}[limited])
}

// shellCell is a shellStation with its settings, limited, buildUp, the seconds the vacuum of
// its cup takes to build, and cup, the diameter of its lip.
func shellCell(t *testing.T, params string) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-shells",
			"modules":[{"id":"plc","module":"test-plc"},{"id":"m","module":"cell","params":{` + params + `}}],
			"wires":[{"from":"plc.X1.Q0","to":"m.W.down"},{"from":"plc.X1.Q1","to":"m.W.suck"},{"from":"plc.X1.Q2","to":"m.W.across"},
				{"from":"plc.X1.I0","to":"m.W.near"},{"from":"plc.X1.I1","to":"m.W.vacuum"},{"from":"plc.X1.I2","to":"m.W.downOut"}],
			"plc":{"signals":[{"address":"QB0Bit00","name":"down"},{"address":"QB0Bit01","name":"suck"},{"address":"QB0Bit02","name":"across"},
				{"address":"IB0Bit00","name":"near"},{"address":"IB0Bit01","name":"vacuum"},{"address":"IB0Bit02","name":"downOut"}]}}`)},
		"modules/cell/module.json": {Data: []byte(`{"format":2,"id":"cell","version":1,"name":"Cell",
			"parameters":[{"id":"limited","default":true},{"id":"buildUp","default":0},{"id":"cup","default":20}],
			"model":[{"name":"arm","position":[150,0,60],"children":[{"name":"head"}]}],
			"joints":[{"node":"arm","type":"prismatic","axis":[1,0,0],"range":[0,20],"driver":"x.position"},
				{"node":"head","type":"prismatic","axis":[0,0,-1],"range":[0,55],"driver":"z.position"}],
			"devices":[
				{"type":"distanceSensor","id":"sensor","origin":[50,0,70],"min":30,"reach":100,"surface":70,"threshold":56},
				{"type":"cylinder","id":"x","valve":"monostable","rest":"retracted","stroke":20,"speed":200},
				{"type":"cylinder","id":"z","valve":"monostable","rest":"retracted","stroke":55,"speed":275,"limited":"limited"},
				{"type":"reedSwitch","id":"zOut","cylinder":"z","at":"extended"},
				{"type":"gripper","id":"cup","tip":"head","reach":4,"cup":"cup","buildUp":"buildUp"}],
			"transport":[{"id":"table","static":true,"path":{"line":{"from":[0,0,0],"to":[200,0,0]}}}],
			"actions":[{"id":"place","type":"placeWorkpiece","transport":"table","at":50},
				{"id":"under","type":"placeWorkpiece","transport":"table","at":150},
				{"id":"clear","type":"clearTransport","transport":"table"}],
			"terminal":{"connectors":[{"id":"W","type":"wires","pins":[{"pin":"down","drives":"z.extend"},{"pin":"suck","drives":"cup.on"},
				{"pin":"across","drives":"x.extend"},{"pin":"near","reads":"sensor.detected"},{"pin":"vacuum","reads":"cup.holding"},
				{"pin":"downOut","reads":"zOut.on"}]}]}}`)},
	}, testLayer, shells, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return New(plan), plan
}

// distance is what the distance sensor measures.
func distance(t *testing.T, p *Plant) float64 {
	t.Helper()
	return p.v[p.plan.Distances[0].Distance]
}

// A distance sensor measures down to the surface of a workpiece as its profile has it: the
// floor of a shell with its opening up, its closed bottom when it lies upside down, and the
// lid joined onto it.
func TestADistanceSensorSeesTheShapeOfAWorkpiece(t *testing.T) {
	p, plan := shellStation(t, true)
	if d := distance(t, p); d != 70 || input(t, p, plan, "near") {
		t.Fatalf("with nothing below, it sees the table 70 mm away, not %v", d)
	}
	if err := p.RunAction("m.place", map[string]string{"kind": "shell"}); err != nil {
		t.Fatal(err)
	}
	if d := distance(t, p); math.Abs(d-67) > 1e-9 || input(t, p, plan, "near") {
		t.Errorf("into a shell with its opening up it sees the floor, 67 mm away, not %v", d)
	}
	p.RunAction("m.clear", nil)
	if err := p.RunAction("m.place", map[string]string{"kind": "shell", "upsideDown": "true"}); err != nil {
		t.Fatal(err)
	}
	if d := distance(t, p); math.Abs(d-45) > 1e-9 || !input(t, p, plan, "near") {
		t.Errorf("onto a shell upside down it sees its bottom, 45 mm away, and switches, not %v", d)
	}
	p.RunAction("m.clear", nil)
	if err := p.RunAction("m.place", map[string]string{"kind": "shell"}); err != nil {
		t.Fatal(err)
	}
	p.parts[0].loads = []load{{kind: "lid", off: model.Point{Z: 19}, dir: model.Point{X: 1}}}
	p.updateSensors(0)
	if d := distance(t, p); math.Abs(d-41) > 1e-9 {
		t.Errorf("onto a shell with its lid it sees the lid, 41 mm away, not %v", d)
	}
}

// A cup whose vacuum takes 0.3 s to build holds the lid it lies on, and says so, only after
// that time. Lifted before, it leaves the lid behind, and the time starts again on the next
// touch.
func TestASuctionCupHoldsOnceItsVacuumHasBuilt(t *testing.T) {
	p, plan := shellCell(t, `"buildUp":0.3`)
	if err := p.RunAction("m.under", map[string]string{"kind": "lid"}); err != nil {
		t.Fatal(err)
	}
	run(p, 0.5, outputs(t, plan, "down"))
	run(p, 0.2, outputs(t, plan, "down", "suck"))
	if input(t, p, plan, "vacuum") {
		t.Fatal("after 0.2 s the vacuum has not built yet")
	}
	run(p, 0.5, outputs(t, plan, "suck"))
	if at := p.world(&p.parts[0]); at.Z != 0 || input(t, p, plan, "vacuum") {
		t.Fatalf("lifted too early, the cup leaves the lid on the table: %+v", at)
	}
	run(p, 0.4, outputs(t, plan, "down", "suck"))
	if input(t, p, plan, "vacuum") {
		t.Fatal("down again, about 0.24 s on the lid are not enough: the time starts again")
	}
	run(p, 0.1, outputs(t, plan, "down", "suck"))
	if !input(t, p, plan, "vacuum") {
		t.Fatal("0.1 s later the vacuum has built and the cup holds the lid")
	}
	run(p, 0.5, outputs(t, plan, "suck"))
	if at := p.world(&p.parts[0]); at.Z < 30 {
		t.Errorf("then it lifts the lid: %+v", at)
	}
}

// An empty suction cup comes down onto a lid and stops on it, which is no collision with a
// cylinder whose pressure is turned down. Its whole lip lies on the flat top, so it holds the
// lid and lifts it.
func TestAnEmptySuctionCupStopsOnALidAndHoldsIt(t *testing.T) {
	p, plan := shellStation(t, true)
	if err := p.RunAction("m.under", map[string]string{"kind": "lid"}); err != nil {
		t.Fatal(err)
	}
	run(p, 0.5, outputs(t, plan, "down"))
	if z := p.tips[0].Z; math.Abs(z-10) > 0.05 {
		t.Fatalf("the cup stops on the lid's top, 10 mm up, not at %v", z)
	}
	if input(t, p, plan, "downOut") || len(p.Hits()) != 0 {
		t.Fatalf("it stops short of its end, and runs into nothing: %v", p.Hits())
	}
	run(p, 0.2, outputs(t, plan, "down", "suck"))
	if !input(t, p, plan, "vacuum") {
		t.Fatal("lying flat on the lid, the cup holds it")
	}
	run(p, 0.5, outputs(t, plan, "suck"))
	if at := p.world(&p.parts[0]); at.Z < 30 {
		t.Errorf("it lifts the lid: %+v", at)
	}
}

// A suction cup holds only where its whole lip lies flat. Over the rim of an open shell it
// stops on the rim and the vacuum does not hold. Over the middle of the shell it goes into
// it, onto the floor, and holds it there.
func TestASuctionCupHoldsOnlyWhereItsLipLiesFlat(t *testing.T) {
	p, plan := shellStation(t, true)
	p.parts = append(p.parts, part{id: 1, kind: "shell", seg: p.plan.Actions["m.under"].Segment, s: 150 + 12, dir: model.Point{X: 1}})
	run(p, 0.5, outputs(t, plan, "down", "suck"))
	if z := p.tips[0].Z; math.Abs(z-25) > 0.05 || input(t, p, plan, "vacuum") {
		t.Fatalf("12 mm off the middle, the cup stops on the rim, 25 mm up, and does not hold: %v", z)
	}
	run(p, 0.5, plcio.Image{})
	p.parts[0].s = 150
	run(p, 0.5, outputs(t, plan, "down", "suck"))
	if z := p.tips[0].Z; math.Abs(z-5) > 0.05 || input(t, p, plan, "vacuum") || len(p.Hits()) != 0 {
		t.Fatalf("over the middle, the cup goes into the shell to the end of its stroke, 2 mm above the floor, and holds nothing: %v %v", z, p.Hits())
	}
}

// A suction cup wider than the inside of an open shell, over its middle, comes down onto its
// rim and holds it there, as the shell's floor closes what is under the cup.
func TestASuctionCupHoldsAShellByItsRim(t *testing.T) {
	p, plan := shellCell(t, `"cup":38`)
	put(t, p, "m.under", "shell")
	run(p, 0.5, outputs(t, plan, "down"))
	if z := p.tips[0].Z; math.Abs(z-25) > 0.05 {
		t.Fatalf("the cup stops on the rim, 25 mm up: %v", z)
	}
	run(p, 0.1, outputs(t, plan, "down", "suck"))
	if !input(t, p, plan, "vacuum") {
		t.Fatal("the cup holds the shell")
	}
	run(p, 0.5, outputs(t, plan, "suck"))
	if z := p.world(&p.parts[0]).Z; math.Abs(z-35) > 0.05 {
		t.Errorf("the shell goes up with the cup, 35 mm: %v", z)
	}
}

// A block that was put down on a tray only rests on it. A suction cup that lies flat on the
// block lifts the block off, with its own id, and leaves the tray where it is (K15).
func TestASuctionCupLiftsABlockOffATray(t *testing.T) {
	p, plan := shellStation(t, true)
	if err := p.RunAction("m.under", map[string]string{"kind": "tray"}); err != nil {
		t.Fatal(err)
	}
	p.parts[0].loads = []load{{id: 7, kind: "block", on: -1, off: model.Point{Z: 10}, dir: model.Point{X: 1}}}
	run(p, 0.5, outputs(t, plan, "down"))
	if z := p.tips[0].Z; math.Abs(z-30) > 0.05 {
		t.Fatalf("the cup stops on the block's top, 30 mm up, not at %v", z)
	}
	run(p, 0.2, outputs(t, plan, "down", "suck"))
	if !input(t, p, plan, "vacuum") {
		t.Fatal("the cup holds the block")
	}
	run(p, 0.5, outputs(t, plan, "suck"))
	if len(p.parts) != 2 || len(p.parts[0].loads) != 0 || p.parts[1].id != 7 || p.parts[1].kind != "block" {
		t.Fatalf("the block is a workpiece of its own again, and the tray carries nothing: %+v", p.parts)
	}
	if at, block := p.world(&p.parts[0]), p.world(&p.parts[1]); at.Z > 1e-9 || block.Z < 30 {
		t.Errorf("the tray stays on the table, and the block goes up with the cup: %+v %+v", at, block)
	}
}

// Without a pressure regulator, a cylinder that drives an empty suction cup into a
// workpiece has run into it.
func TestASuctionCupThatHitsAWorkpieceIsACollision(t *testing.T) {
	p, plan := shellStation(t, false)
	if err := p.RunAction("m.under", map[string]string{"kind": "lid"}); err != nil {
		t.Fatal(err)
	}
	run(p, 0.5, outputs(t, plan, "down"))
	if hits := p.Hits(); len(hits) != 1 || !strings.Contains(hits[0], "suction cup") {
		t.Errorf("the cup hits the lid: %v", hits)
	}
}

// Placing a workpiece is refused for what blocks it: a running belt, or a workpiece that a
// sensor still sees.
func TestPlacingSaysWhatIsInTheWay(t *testing.T) {
	p, _ := shellStation(t, true)
	p.plan.Actions["m.place"] = func(a model.ActionPlan) model.ActionPlan {
		a.BlockedBy = p.plan.Distances[0].Detected
		return a
	}(p.plan.Actions["m.place"])
	p.parts = append(p.parts, part{id: 1, kind: "shell", seg: p.plan.Actions["m.place"].Segment, s: 50, dir: model.Point{X: 1}, upsideDown: true})
	p.updateSensors(0)
	if err := p.RunAction("m.place", map[string]string{"kind": "shell"}); !errors.Is(err, ErrInTheWay) {
		t.Errorf("a workpiece under the sensor is in the way: %v", err)
	}
}

// A collision reads as a sentence, whichever way the labels are written: what hits starts
// it with a capital, and what is hit keeps a leading article in lower case.
func TestACollisionReadsAsASentence(t *testing.T) {
	for _, c := range [][3]string{
		{"the dial", "The index bolt", "The dial hits the index bolt"},
		{"The pusher's blade", "Pallet conveyor", "The pusher's blade hits Pallet conveyor"},
		{"A suction cup", "a workpiece", "A suction cup hits a workpiece"},
	} {
		if got := sentence(c[0]) + " hits " + midSentence(c[1]); got != c[2] {
			t.Errorf("got %q, want %q", got, c[2])
		}
	}
}
