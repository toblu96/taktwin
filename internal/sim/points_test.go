package sim

// Modules declare the points where they stop, pick, set down, sense, work on and hand on
// workpieces. The builder shows them, and checks and lines up the points where workpieces
// are handed on (ADR 0003, K44).

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
)

// handing is a belt 60 mm wide along x with a plate that declares that it hands shells on
// off the belt's left side halfway along, 50 mm off the belt's middle, as a plate that
// steers them off would. It also declares where a probe on a slide senses a shell. Beside the belt
// stand the modules given, such as a chute 44 mm wide that runs away from the belt 10 mm
// lower.
func handing(t *testing.T, beside string) *model.Plan {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":6,"id":"s","name":"S","workpieces":"test-forms","modules":[
			{"id":"belt","module":"belt","at":[0,0,20]},{"id":"plate","module":"plate","at":[0,0,20]}` + beside + `]}`)},
		"modules/belt/module.json": {Data: []byte(`{"format":3,"id":"belt","version":1,"name":"Belt",
			"transport":[{"id":"surface","open":true,"width":60,"speed":100,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}]}`)},
		"modules/plate/module.json": {Data: []byte(`{"format":3,"id":"plate","version":1,"name":"Plate",
			"model":[{"name":"probe","position":[100,0,40]}],
			"joints":[{"node":"probe","type":"prismatic","axis":[1,0,0],"range":[0,50],"driver":"move.position"}],
			"devices":[{"type":"cylinder","id":"move","valve":"monostable","rest":"retracted","stroke":50,"speed":100},
				{"type":"point","id":"out","kind":"handOn","origin":[150,50,0]},
				{"type":"point","id":"probe","kind":"sense","label":"Probes a shell here","node":"probe","origin":[0,0,-40]}]}`)},
		"modules/chute/module.json": {Data: []byte(`{"format":3,"id":"chute","version":1,"name":"Chute",
			"transport":[{"id":"bed","static":true,"width":44,"path":{"line":{"from":[0,0,0],"to":[0,200,0]}}}]}`)},
	}, testLayer, forms, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

// chuteAt is a chute that starts 10 mm off the belt's side and 10 mm lower, off along the
// belt by off from the point where the plate hands shells on.
func chuteAt(off float64) string {
	return fmt.Sprintf(`,{"id":"chute","module":"chute","at":[%g,40,10]}`, 150+off)
}

// A point where a module hands workpieces on must be over another module's transport. A
// chute right under it takes them, and so does one up to half its width off. Without a
// chute, or with one further off, the station check says so. Alignment tells how far the
// point is off the middle of the chute, so that the builder can line them up.
func TestAPointThatHandsOnNeedsATransportThatTakesItsWorkpieces(t *testing.T) {
	handsOn := func(plan *model.Plan) bool {
		for _, c := range CheckLayout(plan) {
			if strings.Contains(c.Text, "Plate hands workpieces on where no other module's transport takes them") {
				return false
			}
		}
		return true
	}
	if plan := handing(t, ""); handsOn(plan) {
		t.Errorf("without a chute, the check should say that nothing takes the plate's shells: %v", CheckLayout(plan))
	}
	for _, c := range []struct {
		off   float64
		takes bool
	}{{0, true}, {1.5, true}, {-21.5, true}, {23, false}, {-30, false}} {
		plan := handing(t, chuteAt(c.off))
		if got := handsOn(plan); got != c.takes {
			t.Errorf("a chute %g mm off: taken %v, want %v (%v)", c.off, got, c.takes, CheckLayout(plan))
		}
		if a := Alignment(plan); c.takes && math.Abs(a-math.Abs(c.off)) > 1e-9 {
			t.Errorf("a chute %g mm off should be %g mm out of line, not %g", c.off, math.Abs(c.off), a)
		}
	}
}

// The points a module declares are marked where they are, labelled by their kind or by
// their own label. One on a moving node is marked at each end of its joint.
func TestDeclaredPointsAreMarked(t *testing.T) {
	plan := handing(t, chuteAt(0))
	want := map[model.Point]string{
		{X: 150, Y: 50, Z: 20}: "Hands workpieces on here",
		{X: 100, Y: 0, Z: 20}:  "Probes a shell here",
		{X: 150, Y: 0, Z: 20}:  "Probes a shell here",
	}
	for _, m := range Marks(plan) {
		if m.Owner != "plate" {
			continue
		}
		at := model.Point{X: math.Round(m.At.X), Y: math.Round(m.At.Y), Z: math.Round(m.At.Z)}
		if want[at] != m.Label {
			t.Errorf("unexpected mark %q at %v", m.Label, m.At)
		}
		delete(want, at)
	}
	for at, label := range want {
		t.Errorf("no mark %q at %v", label, at)
	}
}

// The builder shows where a module hands workpieces on as a handover of the transport that
// carries them there: from the belt's middle beside the point onto the chute
// under it, where the point is. Without a chute, nothing takes them, and there is none.
func TestAPointThatHandsOnShowsAsAHandover(t *testing.T) {
	steers := func(plan *model.Plan) []Handover {
		var out []Handover
		for _, path := range Paths(plan) {
			for _, h := range path.Handovers {
				if h.How == "steers" {
					if path.Owner != "belt" {
						t.Errorf("only the belt carries workpieces to the plate's point, not %s", path.Owner)
					}
					out = append(out, h)
				}
			}
		}
		return out
	}
	got := steers(handing(t, chuteAt(0)))
	want := Handover{From: model.Point{X: 150, Y: 0, Z: 20}, To: model.Point{X: 150, Y: 50, Z: 10}, Onto: "chute", How: "steers", By: "plate"}
	if len(got) != 1 || got[0] != want {
		t.Errorf("the belt should hand shells onto the chute where the plate's point is: %+v", got)
	}
	if got := steers(handing(t, "")); len(got) != 0 {
		t.Errorf("without a chute, nothing is handed on: %+v", got)
	}
}
