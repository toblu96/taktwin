package sim

// A module screwed onto a site of a moving node rides along with all it has, also several
// levels deep (ADR 0003, K5).

import (
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// slideCell is a slide whose carriage, 100 mm over a table along x, drives to x 0 or 300, with
// a plate for a tool on it. A picker is screwed onto that plate: a cylinder with a pressure
// regulator takes its head down 90 mm, where a suction cup and the picker's body, a solid,
// ride, and its eye, a distance sensor 10 mm beside the cup, rides on the head too.
func slideCell(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-stacks",
			"modules":[{"id":"slide","module":"slide"},{"id":"picker","module":"picker","place":{"on":"slide.plate"}}]}`)},
		"modules/slide/module.json": {Data: []byte(`{"format":2,"id":"slide","version":1,"name":"Slide",
			"model":[{"name":"carriage","position":[0,0,100]}],
			"joints":[{"node":"carriage","type":"prismatic","axis":[1,0,0],"range":[0,400],"driver":"x.position"}],
			"sites":[{"id":"plate","type":"tool-plate","node":"carriage","from":[0,0,100],"range":[0,0]}],
			"devices":[{"type":"axis","id":"x","stroke":400,"speed":400,"targets":[0,300]}],
			"transport":[{"id":"table","static":true,"path":{"line":{"from":[-100,0,0],"to":[600,0,0]}}}],
			"actions":[{"id":"at300","type":"placeWorkpiece","transport":"table","at":400}]}`)},
		"modules/picker/module.json": {Data: []byte(`{"format":2,"id":"picker","version":1,"name":"Picker",
			"mounts":[{"id":"plate","type":"tool-plate","at":[0,0,0]}],
			"model":[{"name":"head","position":[0,0,0]}],
			"joints":[{"node":"head","type":"prismatic","axis":[0,0,-1],"range":[0,90],"driver":"z.position"}],
			"modules":[{"id":"eye","module":"eye","mountedOn":"head","at":[10,0,0]}],
			"devices":[
				{"type":"cylinder","id":"z","valve":"monostable","rest":"retracted","stroke":90,"speed":300,"limited":true},
				{"type":"gripper","id":"cup","tip":"head","reach":4,"cup":20},
				{"type":"solid","id":"body","label":"The picker","node":"head","box":{"from":[-10,-10,0],"to":[10,10,30]}}]}`)},
		"modules/eye/module.json": {Data: []byte(`{"format":2,"id":"eye","version":1,"name":"Eye",
			"devices":[{"type":"distanceSensor","id":"d","origin":[0,0,0],"min":0,"reach":200,"surface":200,"threshold":0}]}`)},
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

// to drives the slide's carriage to x 0 or 300.
func to(t *testing.T, p *Plant, plan *model.Plan, x float64) {
	t.Helper()
	set(t, p, plan, "slide.x.record0", b2f(x == 300))
	set(t, p, plan, "slide.x.go", 0)
	p.Step(dt, plcio.Image{})
	set(t, p, plan, "slide.x.go", 1)
	run(p, 1.2, plcio.Image{})
	if v := state(t, p, plan, "slide.x.value"); v != x {
		t.Fatalf("the carriage drives to %v: %v", x, v)
	}
}

// The picker on the carriage takes a workpiece off the table at x 300 and sets it down at x 0:
// its cup and its head ride with the carriage, and the eye on its head sees the workpiece
// under it there.
func TestAModuleOnAMovingSiteRidesAlong(t *testing.T) {
	p, plan := slideCell(t)
	put(t, p, "slide.at300", "base")
	run(p, 0.1, plcio.Image{})
	if d := state(t, p, plan, "picker/eye.d.distance"); d != 200 {
		t.Errorf("over the empty table the eye sees nothing: %v", d)
	}
	to(t, p, plan, 300)
	if d := state(t, p, plan, "picker/eye.d.distance"); math.Abs(d-80) > 0.01 {
		t.Errorf("at x 300 the eye sees the top of the workpiece 80 mm below: %v", d)
	}
	set(t, p, plan, "picker.z.extend", 1)
	run(p, 0.5, plcio.Image{})
	set(t, p, plan, "picker.cup.on", 1)
	run(p, 0.1, plcio.Image{})
	if state(t, p, plan, "picker.cup.holding") != 1 {
		t.Fatalf("the cup comes down onto the workpiece and holds it: z at %v", state(t, p, plan, "picker.z.position"))
	}
	set(t, p, plan, "picker.z.extend", 0)
	run(p, 0.5, plcio.Image{})
	to(t, p, plan, 0)
	set(t, p, plan, "picker.cup.on", 0)
	run(p, 0.5, plcio.Image{})
	w := p.Workpieces()
	if len(w) != 1 || w[0].On != "slide.table" || math.Abs(w[0].S-100) > 0.5 {
		t.Errorf("it sets the workpiece down at x 0: %+v", w)
	}
	if len(p.Hits()) > 0 {
		t.Errorf("nothing hits anything: %v", p.Hits())
	}
}

// The picker's body rides with the carriage, and runs into a workpiece it is driven against.
func TestASolidOnAMovingSiteHitsWhatItRunsInto(t *testing.T) {
	p, plan := slideCell(t)
	put(t, p, "slide.at300", "base")
	set(t, p, plan, "picker.z.extend", 1)
	run(p, 0.5, plcio.Image{})
	set(t, p, plan, "slide.x.record0", 1)
	set(t, p, plan, "slide.x.go", 1)
	run(p, 1.2, plcio.Image{})
	if hits := strings.Join(p.Hits(), "; "); !strings.Contains(hits, "The picker") {
		t.Errorf("the picker's body runs into the workpiece: %q", hits)
	}
	if v := state(t, p, plan, "slide.x.value"); v > 290 {
		t.Errorf("and the carriage stops there: %v", v)
	}
}

// carriedCell is a lift whose deck rises 100 mm from 100 mm up, out of a frame 100 mm square
// and as high, with a box screwed onto a plate on the deck. A skirt of the box hangs down into
// the box around the frame, 10 mm deep, as into a slot of it, and its body sits 5 mm deep in
// the deck's solid. A jaw on the deck closes from x 100 onto the box, 10 mm into its body. With post, a post of another module stands over the box, 20 mm above it
// at rest.
func carriedCell(t *testing.T, post bool) (*Plant, *model.Plan) {
	t.Helper()
	modules := `{"id":"lift","module":"lift"},{"id":"box","module":"box","place":{"on":"lift.top"}}`
	if post {
		modules += `,{"id":"post","module":"post","at":[0,0,180]}`
	}
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-forms","modules":[` + modules + `]}`)},
		"modules/lift/module.json": {Data: []byte(`{"format":2,"id":"lift","version":1,"name":"Lift",
			"model":[{"name":"frame","position":[0,0,50],"geometry":{"type":"BoxGeometry","width":100,"height":100,"depth":100},"material":"rubber"},
				{"name":"deck","position":[0,0,100],"children":[{"name":"jaw","position":[100,0,15]}]}],
			"joints":[{"node":"deck","type":"prismatic","axis":[0,0,1],"range":[0,100],"driver":"up.position"},
				{"node":"jaw","type":"prismatic","axis":[-1,0,0],"range":[0,70],"driver":"clamp.position"}],
			"devices":[{"type":"cylinder","id":"up","valve":"monostable","rest":"retracted","stroke":100,"speed":200},
				{"type":"cylinder","id":"clamp","valve":"monostable","rest":"retracted","stroke":70,"speed":350},
				{"type":"solid","id":"plate","label":"Deck","node":"deck","box":{"from":[-50,-50,0],"to":[50,50,10]}},
				{"type":"solid","id":"jaw","label":"Jaw","node":"jaw","box":{"from":[0,-20,0],"to":[20,20,20]}}],
			"sites":[{"id":"top","type":"plate","node":"deck","from":[0,0,110],"range":[0,0]}]}`)},
		"modules/box/module.json": {Data: []byte(`{"format":2,"id":"box","version":1,"name":"Box",
			"mounts":[{"id":"m","type":"plate","at":[0,0,0]}],
			"devices":[{"type":"solid","id":"body","label":"Box","box":{"from":[-40,-40,-5],"to":[40,40,50]}},
				{"type":"solid","id":"skirt","label":"Skirt","box":{"from":[40,-40,-60],"to":[55,40,0]}}]}`)},
		"modules/post/module.json": {Data: []byte(`{"format":2,"id":"post","version":1,"name":"Post",
			"model":[{"name":"post","position":[0,0,50],"geometry":{"type":"BoxGeometry","width":20,"height":20,"depth":100},"material":"rubber"}]}`)},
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

// A module screwed onto a moving site moves as part of the module that carries it: its skirt
// slides in the lift's own frame, its body sits in the deck, and the lift's jaw closes on it,
// none of which is a collision. What
// stands in its way in another module it still hits.
func TestACarriedModuleIsPartOfItsCarrier(t *testing.T) {
	p, plan := carriedCell(t, false)
	set(t, p, plan, "lift.clamp.extend", 1)
	run(p, 0.5, plcio.Image{})
	set(t, p, plan, "lift.up.extend", 1)
	run(p, 1, plcio.Image{})
	set(t, p, plan, "lift.up.extend", 0)
	run(p, 1, plcio.Image{})
	if hits := p.Hits(); len(hits) != 0 {
		t.Errorf("clamped, up and down again, the box meets nothing of the lift: %v", hits)
	}
	p, plan = carriedCell(t, true)
	set(t, p, plan, "lift.up.extend", 1)
	run(p, 1, plcio.Image{})
	if hits := strings.Join(p.Hits(), "; "); !strings.Contains(hits, "Box hits Post") {
		t.Errorf("rising, the box hits the post over it: %v", hits)
	}
}
