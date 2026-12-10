package sim

// A vehicle drives along the tracks of the floor, takes a branch by its input, keeps its
// distance by its own sensor, and carries what is on it and screwed onto it (ADR 0003, K42).

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// hall is a floor with a loop of tracks: a, 1000 mm along x from the origin, a half circle b of
// 500 mm round to d, which runs back along y 1000, and a half circle e back to a. At the end of
// a, the branch c goes on along x to 2000 and ends there. Further on, f along x from 3000 and g
// at a slant from y 500 both lead onto h at x 4000, which runs on to 5000. Carts drive on it at 1000 mm/s,
// getting up to speed in 0.2 s: each has a body, a deck that carries a workpiece, a plate on
// its top, and an eye at its front that sees 1000 mm ahead and switches within 300 mm. A cart
// set to auto drives on as long as its eye sees nothing. A gate across d at x 500 sees what
// passes, and a flag can be screwed onto the plate of a cart.
func hall(t *testing.T, modules string) (*Plant, *model.Plan) {
	t.Helper()
	return turnedHall(t, 0, modules)
}

// turnedHall is a hall whose floor, with its tracks, is turned by a number of degrees about z.
func turnedHall(t *testing.T, turn int, modules string) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-flow",
			"modules":[{"id":"floor","module":"floor","at":[0,0,0],"rotateZ":` + strconv.Itoa(turn) + `},{"id":"gate","module":"gate"},` + modules + `]}`)},
		"modules/floor/module.json": {Data: []byte(`{"format":2,"id":"floor","version":1,"name":"Floor","sites":[
			{"id":"a","type":"track","path":[{"line":{"from":[0,0,0],"to":[1000,0,0]}}],"next":"b","branch":"c"},
			{"id":"b","type":"track","path":[{"arc":{"center":[1000,500],"radius":500,"start":-90,"sweep":180}}],"next":"d"},
			{"id":"c","type":"track","path":[{"line":{"from":[1000,0,0],"to":[2000,0,0]}}]},
			{"id":"d","type":"track","path":[{"line":{"from":[1000,1000,0],"to":[0,1000,0]}}],"next":"e"},
			{"id":"e","type":"track","path":[{"arc":{"center":[0,500],"radius":500,"start":90,"sweep":180}}],"next":"a"},
			{"id":"f","type":"track","path":[{"line":{"from":[3000,0,0],"to":[4000,0,0]}}],"next":"h"},
			{"id":"g","type":"track","path":[{"line":{"from":[3000,500,0],"to":[4000,0,0]}}],"next":"h"},
			{"id":"h","type":"track","path":[{"line":{"from":[4000,0,0],"to":[5000,0,0]}}]}]}`)},
		"modules/gate/module.json": {Data: []byte(`{"format":2,"id":"gate","version":1,"name":"Gate",
			"devices":[{"type":"sensor","id":"beam","detect":"beam","origin":[500,800,100],"direction":[0,1,0],"reach":400,"threshold":50}]}`)},
		"modules/cart/module.json": {Data: []byte(`{"format":2,"id":"cart","version":1,"name":"Cart",
			"parameters":[{"id":"auto","default":1}],
			"mounts":[{"id":"track","type":"track","at":[0,0,0]}],
			"sites":[{"id":"top","type":"plate","from":[0,0,210],"range":[0,0]}],
			"devices":[
				{"type":"vehicle","id":"drive","speed":1000,"ramp":0.2},
				{"type":"logic","id":"pilot","expr":"auto && !eye.detected","drives":"drive.forward"},
				{"type":"solid","id":"body","label":"The cart","box":{"from":[-150,-100,0],"to":[150,100,200]}},
				{"type":"distanceSensor","id":"eye","origin":[160,0,100],"direction":[1,0,0],"min":0,"reach":1000,"surface":1000,"threshold":300}],
			"transport":[{"id":"deck","static":true,"width":200,"path":{"line":{"from":[-100,0,200],"to":[100,0,200]}}}],
			"actions":[{"id":"load","type":"placeWorkpiece","transport":"deck","at":100}]}`)},
		"modules/flag/module.json": {Data: []byte(`{"format":2,"id":"flag","version":1,"name":"Flag",
			"mounts":[{"id":"plate","type":"plate","at":[0,0,0]}],
			"devices":[{"type":"solid","id":"pole","label":"The flag","box":{"from":[-5,-5,0],"to":[5,5,300]}}]}`)},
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

// A cart drives round the loop, through the half circles, and comes back onto a. With its
// branch on it goes onto c at the end of a instead, and stops at its end.
func TestAVehicleDrivesRoundItsTracks(t *testing.T) {
	p, plan := hall(t, `{"id":"cart","module":"cart","place":{"on":"floor.a","at":100}}`)
	if state(t, p, plan, "cart.drive.track") != 1 || state(t, p, plan, "cart.drive.value") != 100 {
		t.Fatal("it stands on a at 100 mm")
	}
	// Round the loop, 2000 + 2 π 500 mm long, in 5.2 s, of which it loses 0.1 s ramping up.
	run(p, 5.2, plcio.Image{})
	if tr, v := state(t, p, plan, "cart.drive.track"), state(t, p, plan, "cart.drive.value"); tr != 1 || math.Abs(v-(100+5100-2000-1000*math.Pi)) > 2 {
		t.Errorf("after 5.2 s it is back on a: track %v at %v", tr, v)
	}
	body := &plan.Solids[solidNamed(plan, "cart.body")]
	set(t, p, plan, "cart.drive.branch", 1)
	run(p, 3, plcio.Image{})
	if tr, v := state(t, p, plan, "cart.drive.track"), state(t, p, plan, "cart.drive.value"); tr != 3 || v != 1000 || state(t, p, plan, "cart.drive.moving") != 0 {
		t.Errorf("with its branch on it goes onto c and stops at its end: track %v at %v", tr, v)
	}
	if c := body.Chain.Apply(model.Point{}, p.v); math.Abs(c.X-2000) > 1e-6 || math.Abs(c.Y) > 1e-6 {
		t.Errorf("its body is at the end of c: %+v", c)
	}
}

// solidNamed finds a solid of the plan by its name.
func solidNamed(plan *model.Plan, name string) int {
	for i := range plan.Solids {
		if plan.Solids[i].Name == name {
			return i
		}
	}
	return -1
}

// Half way round the first half circle, a cart has turned by 90° with all it has: its body,
// its eye and the flag on its plate.
func TestAVehicleTurnsWithItsTrack(t *testing.T) {
	p, plan := hall(t, `{"id":"cart","module":"cart","place":{"on":"floor.b","at":0},"params":{"auto":0}},{"id":"flag","module":"flag","place":{"on":"cart.top"}}`)
	set(t, p, plan, "cart.drive.value", 500*math.Pi/2)
	p.Step(dt, plcio.Image{})
	body, flag := &plan.Solids[solidNamed(plan, "cart.body")], &plan.Solids[solidNamed(plan, "flag.pole")]
	if c := body.Chain.Apply(model.Point{X: 150}, p.v); math.Abs(c.X-1500) > 1e-6 || math.Abs(c.Y-650) > 1e-6 {
		t.Errorf("the front of its body points along y: %+v", c)
	}
	if c := flag.Chain.Apply(model.Point{}, p.v); math.Abs(c.X-1500) > 1e-6 || math.Abs(c.Y-500) > 1e-6 || math.Abs(c.Z-210) > 1e-6 {
		t.Errorf("the flag on its top rides along: %+v", c)
	}
	if d := p.dists[0]; math.Abs(d.Origin.Y-660) > 1e-6 || math.Abs(d.Dir.Y-1) > 1e-6 {
		t.Errorf("its eye looks along y: %+v", d)
	}
}

// A cart that drives up behind one that stands sees it with its eye and stops in time, short
// of it, without running into it.
func TestAVehicleKeepsItsDistance(t *testing.T) {
	p, plan := hall(t, `{"id":"one","module":"cart","place":{"on":"floor.a","at":0}},{"id":"two","module":"cart","place":{"on":"floor.a","at":800},"params":{"auto":0}}`)
	run(p, 2, plcio.Image{})
	v := state(t, p, plan, "one.drive.value")
	if state(t, p, plan, "one.drive.moving") != 0 || v < 150 || v+150 > 800-150 {
		t.Errorf("it stops short of the other one: at %v", v)
	}
	if hits := strings.Join(p.Hits(), "; "); hits != "" {
		t.Errorf("nothing runs into anything: %s", hits)
	}
}

// A workpiece on a cart's deck goes round with it, and the gate across d sees the cart pass.
func TestAVehicleCarriesItsLoad(t *testing.T) {
	p, plan := hall(t, `{"id":"cart","module":"cart","place":{"on":"floor.a","at":100}}`)
	put(t, p, "cart.load", "blank")
	seen := false
	steps(p, 3.5, func() {
		seen = seen || state(t, p, plan, "gate.beam.detected") == 1
	})
	w := p.Workpieces()
	if len(w) != 1 || w[0].On != "cart.deck" || p.FellOff() != 0 {
		t.Fatalf("the blank stays on the deck: %+v", w)
	}
	if body := plan.Solids[solidNamed(plan, "cart.body")].Chain.Apply(model.Point{}, p.v); math.Abs(w[0].At.X-body.X) > 1 || math.Abs(w[0].At.Y-body.Y) > 1 || math.Abs(w[0].At.Z-200) > 1e-6 {
		t.Errorf("over the middle of the cart: %+v and %+v", w[0].At, body)
	}
	if !seen {
		t.Error("the gate saw the cart pass")
	}
}

// What a cart carries turns with it: a crate on its deck that points along x on a, at the
// start of the half circle b, points along y half way round it and along -x at its end.
func TestAVehicleTurnsItsLoadWithIt(t *testing.T) {
	p, plan := hall(t, `{"id":"cart","module":"cart","place":{"on":"floor.b","at":0},"params":{"auto":0}}`)
	put(t, p, "cart.load", "crate")
	p.Step(dt, plcio.Image{})
	for _, c := range []struct {
		along float64
		want  model.Point
	}{{0, model.Point{X: 1}}, {500 * math.Pi / 2, model.Point{Y: 1}}, {500 * math.Pi, model.Point{X: -1}}} {
		set(t, p, plan, "cart.drive.value", c.along)
		p.Step(dt, plcio.Image{})
		w := p.Workpieces()
		if len(w) != 1 || w[0].On != "cart.deck" {
			t.Fatalf("%.0f mm round b, the crate is on the deck: %+v", c.along, w)
		}
		if h := w[0].Heading; math.Abs(h.X-c.want.X) > 1e-6 || math.Abs(h.Y-c.want.Y) > 1e-6 {
			t.Errorf("%.0f mm round b, the crate points along %+v: %+v", c.along, c.want, h)
		}
	}
}

// Tracks turn with the floor they are on: with the floor turned by 90°, the half circle b runs
// round from y 1000, and a cart half way round it points along -x.
func TestTracksTurnWithTheirModule(t *testing.T) {
	p, plan := turnedHall(t, 90, `{"id":"cart","module":"cart","place":{"on":"floor.b","at":0},"params":{"auto":0}}`)
	set(t, p, plan, "cart.drive.value", 500*math.Pi/2)
	p.Step(dt, plcio.Image{})
	if c := plan.Solids[solidNamed(plan, "cart.body")].Chain.Apply(model.Point{X: 150}, p.v); math.Abs(c.X+650) > 1e-6 || math.Abs(c.Y-1500) > 1e-6 {
		t.Errorf("the front of its body points along -x: %+v", c)
	}
}

// Going back, a cart crosses the start of a onto the half circle e that leads onto it, and
// from the branch c back onto a. Where f and g both lead onto h, it goes back onto f, or onto g
// while its branch is on.
func TestAVehicleGoesBackOntoTheTrackBefore(t *testing.T) {
	back := func(on string, branch bool) (*Plant, *model.Plan) {
		p, plan := hall(t, `{"id":"cart","module":"cart","place":{"on":"floor.`+on+`","at":100},"params":{"auto":0}}`)
		set(t, p, plan, "cart.drive.branch", b2f(branch))
		set(t, p, plan, "cart.drive.backward", 1)
		run(p, 0.5, plcio.Image{})
		set(t, p, plan, "cart.drive.backward", 0)
		run(p, 0.5, plcio.Image{})
		return p, plan
	}
	where := func(p *Plant, plan *model.Plan) (float64, float64) {
		return state(t, p, plan, "cart.drive.track"), state(t, p, plan, "cart.drive.value")
	}
	p, plan := back("a", false)
	if tr, v := where(p, plan); tr != 5 || math.Abs(v-(500*math.Pi-400)) > 2 {
		t.Errorf("500 mm back from 100 mm along a, it is 400 mm short of the end of e: track %v at %v", tr, v)
	}
	p, plan = back("c", false)
	if tr, v := where(p, plan); tr != 1 || math.Abs(v-600) > 2 {
		t.Errorf("and from c onto a, 400 mm short of its end: track %v at %v", tr, v)
	}
	p, plan = back("h", false)
	if tr, _ := where(p, plan); tr != 6 {
		t.Errorf("from h it goes back onto f: track %v", tr)
	}
	p, plan = back("h", true)
	if tr, _ := where(p, plan); tr != 7 {
		t.Errorf("with its branch on, from h it goes back onto g: track %v", tr)
	}
	if c := plan.Solids[solidNamed(plan, "cart.body")].Chain.Apply(model.Point{}, p.v); c.Y <= 0 {
		t.Errorf("up the slant of g: %+v", c)
	}
}
