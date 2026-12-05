package sim

// The builder shows which way each transport runs, where it hands its workpieces on, and
// where sensors look, all worked out by the same rules the simulation runs by.

import (
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
)

// line is a row of belts 300 mm long: a and b meet end to start, b and c have a gap of 20 mm
// between them, and d runs across the end of c, 20 mm past it, at right angles. Belt e, beside
// them, has an end stop of its own, 10 mm before its open end, and on belt f a guide takes
// every workpiece off at 200 mm. An ejector pushes workpieces from beside b onto it at 350
// mm. A gate takes
// workpieces off a, halfway along, while it is open. A light barrier looks across b at 450
// mm, and a distance sensor down onto it at 500 mm. The gate's chute goes on into an exit of
// its own.
func line(t *testing.T) *model.Plan {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-cups","modules":[
			{"id":"a","module":"belt","at":[0,0,0]},
			{"id":"b","module":"belt","at":[300,0,0]},
			{"id":"c","module":"belt","at":[620,0,0]},
			{"id":"d","module":"belt","at":[940,-150,0],"rotateZ":90},
			{"id":"e","module":"belt","at":[0,300,0],"params":{"stop":1}},
			{"id":"f","module":"belt","at":[0,600,0]},
			{"id":"guide","module":"guide"},
			{"id":"ejector","module":"ejector"},
			{"id":"gate","module":"gate"},
			{"id":"eye","module":"eye"}]}`)},
		"modules/belt/module.json": {Data: []byte(`{"format":2,"id":"belt","version":1,"name":"Belt","parameters":[{"id":"stop","default":0}],
			"devices":[{"type":"logic","id":"run","expr":"1"},{"type":"logic","id":"back","expr":"0"},
				{"type":"solid","id":"end","label":"End stop","when":"stop","box":{"from":[290,-30,0],"to":[300,30,30]}}],
			"transport":[{"id":"surface","open":true,"drive":"run.on","reverse":"back.on","speed":100,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}]}`)},
		"modules/gate/module.json": {Data: []byte(`{"format":2,"id":"gate","version":1,"name":"Gate",
			"devices":[{"type":"logic","id":"open","expr":"0"}],
			"transport":[{"id":"chute","speed":100,"branch":{"when":"open.on"},"path":{"line":{"from":[150,0,0],"to":[150,100,-20]}}},
				{"id":"exit","speed":100,"path":{"line":{"from":[150,100,-20],"to":[150,150,-20]}}}],
			"links":[{"type":"continue","transport":"chute","to":"exit"}]}`)},
		"modules/guide/module.json": {Data: []byte(`{"format":2,"id":"guide","version":1,"name":"Guide",
			"transport":[{"id":"off","speed":100,"branch":{},"path":{"line":{"from":[200,600,0],"to":[200,700,-20]}}}]}`)},
		"modules/ejector/module.json": {Data: []byte(`{"format":2,"id":"ejector","version":1,"name":"Ejector",
			"devices":[{"type":"cylinder","id":"push","valve":"monostable","rest":"retracted","stroke":100,"speed":200},
				{"type":"pusher","id":"pusher","cylinder":"push","to":"out"}],
			"transport":[{"id":"out","static":true,"path":{"line":{"from":[350,-100,0],"to":[350,0,0]}}}]}`)},
		"modules/eye/module.json": {Data: []byte(`{"format":2,"id":"eye","version":1,"name":"Eye","devices":[
			{"type":"sensor","id":"beam","origin":[450,-50,10],"direction":[0,1,0],"reach":100,"detect":"beam","threshold":50},
			{"type":"distanceSensor","id":"height","origin":[500,0,70],"min":30,"reach":100,"surface":70,"threshold":50}]}`)},
	}, testLayer, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

// pathOf returns the path of a module's transport.
func pathOf(t *testing.T, paths []Path, owner string) Path {
	t.Helper()
	for _, p := range paths {
		if p.Owner == owner {
			return p
		}
	}
	t.Fatalf("no path of %s in %+v", owner, paths)
	return Path{}
}

func same(a, b model.Point) bool { return dist(a, b) < 1e-6 }

// Each transport runs from its start to its end, and hands its workpieces on as the
// simulation does: end to start, over a gap, over the side of a belt across it, off to a
// branch while that is open, and off an open end where nothing takes them.
func TestPathsShowWhereWorkpiecesGo(t *testing.T) {
	paths := Paths(line(t))
	a := pathOf(t, paths, "a")
	if a.Moves != "driven" || !a.Reverses || !same(a.Points[0], model.Point{}) || !same(a.Points[len(a.Points)-1], model.Point{X: 300}) {
		t.Errorf("a runs from 0 to 300 mm while its drive runs, and back: %+v", a)
	}
	if pathOf(t, paths, "gate").Moves != "gravity" {
		t.Error("the gate's chute moves workpieces by gravity")
	}
	type want struct {
		owner, how, onto string
		from, to         model.Point
	}
	for _, w := range []want{
		{"a", "next", "b", model.Point{X: 300}, model.Point{X: 300}},
		{"a", "branch", "gate", model.Point{X: 150}, model.Point{X: 150}},
		{"b", "gap", "c", model.Point{X: 600}, model.Point{X: 620}},
		{"c", "corner", "d", model.Point{X: 920}, model.Point{X: 940}},
		{"d", "falls", "", model.Point{X: 940, Y: 150}, model.Point{X: 940, Y: 150}},
		{"ejector", "pushes", "b", model.Point{X: 350}, model.Point{X: 350}},
	} {
		found := false
		for _, h := range pathOf(t, paths, w.owner).Handovers {
			if h.How == w.how && h.Onto == w.onto && same(h.From, w.from) && same(h.To, w.to) {
				found = true
				if w.how == "branch" && !strings.HasSuffix(h.When, "open.on") {
					t.Errorf("the branch follows the gate's open state, not %q", h.When)
				}
			}
		}
		if !found {
			t.Errorf("%s hands on %s to %q from %v to %v: %+v", w.owner, w.how, w.onto, w.from, w.to, pathOf(t, paths, w.owner).Handovers)
		}
	}
	if b := pathOf(t, paths, "b"); len(b.Handovers) != 1 {
		t.Errorf("b only hands on over the gap: %+v", b.Handovers)
	}
	for _, p := range paths {
		for _, h := range p.Handovers {
			if p.Owner == "gate" && h.Onto == "gate" {
				t.Errorf("the gate's chute going on into its own exit is no handover: %+v", h)
			}
		}
	}
	for _, h := range pathOf(t, paths, "f").Handovers {
		if same(h.From, model.Point{X: 300, Y: 600}) {
			t.Errorf("nothing gets past the guide on f to fall off its end: %+v", h)
		}
	}
	for _, h := range pathOf(t, paths, "e").Handovers {
		if same(h.From, model.Point{X: 300, Y: 300}) {
			t.Errorf("nothing gets past e's end stop to fall off its end: %+v", h)
		}
	}
}

// A part that stays put in a transport, as an end stop, is marked where it holds a
// workpiece, also on the module it belongs to.
func TestAnEndStopIsMarked(t *testing.T) {
	for _, m := range Marks(line(t)) {
		if m.Owner == "e" && m.Label == "Holds a workpiece here" && same(m.At, model.Point{X: 270, Y: 300}) {
			return
		}
	}
	t.Error("e's end stop holds a workpiece 20 mm before it, at 270 mm")
}

// A light barrier is marked where its beam crosses a belt, and a distance sensor where it
// looks down onto one, so that sensors can be lined up with what they are to see.
func TestSensorsAreMarkedWhereTheyLook(t *testing.T) {
	marks := Marks(line(t))
	has := func(label string, at model.Point) bool {
		for _, m := range marks {
			if m.Owner == "eye" && m.Label == label && math.Hypot(m.At.X-at.X, m.At.Y-at.Y) < 1 && math.Abs(m.At.Z-at.Z) < 1e-6 {
				return true
			}
		}
		return false
	}
	if !has("A sensor sees workpieces here", model.Point{X: 450}) {
		t.Errorf("the light barrier is marked where it crosses b: %+v", marks)
	}
	if !has("A distance sensor measures here", model.Point{X: 500}) {
		t.Errorf("the distance sensor is marked below it on b: %+v", marks)
	}
}
