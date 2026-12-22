package sim

import (
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
)

// dialCell is a station of the reference index table with the given modules around it, such
// as a pick and place unit and the housing magazine it takes housings from.
func dialCell(t *testing.T, around string) *model.Plan {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":6,"id":"s","name":"S","workpieces":"assembly-parts","modules":[
			{"id":"dial","module":"index-table","at":[0,0,0]}` + around + `]}`)},
	}, catalog.Reference, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

// The layout check knows a nest and a place a gripper picks from. A pick and place unit that
// sets housings into a nest of the dial comes down over that nest, and one that takes them
// where the housing magazine pushes them out takes what the magazine pushes out. Without the
// unit, nothing takes the housings the magazine pushes out.
func TestAGripperSetsIntoANestAndTakesWhatAMagazinePushesOut(t *testing.T) {
	const (
		load     = `,{"id":"load","module":"pick-place","place":{"on":"dial.p1","at":0}}`
		magazine = `,{"id":"magazine","module":"housing-magazine","place":{"on":"dial.p1","at":200}}`
	)
	says := func(plan *model.Plan, what string) bool {
		for _, c := range CheckLayout(plan) {
			if strings.Contains(c.Text, what) {
				return true
			}
		}
		return false
	}
	if plan := dialCell(t, load+magazine); says(plan, "comes down where no transport is") || says(plan, "pushes workpieces out where") {
		t.Errorf("the unit serves the nest and the magazine: %v", CheckLayout(plan))
	}
	if plan := dialCell(t, magazine); !says(plan, "Housing magazine pushes workpieces out where no transport takes them") {
		t.Errorf("without the unit, nothing takes the housings: %v", CheckLayout(plan))
	}
	if plan := dialCell(t, load); !says(plan, "its gripper comes down where no transport is") {
		t.Errorf("without the magazine, the unit comes down on nothing outside the dial: %v", CheckLayout(plan))
	}
}

// A housing put in at a station of the dial goes into the nest there, not onto the path of
// the reject ejector that starts right where the nest stands (ADR 0003, K16). It stays in
// the nest, as a transport that does not move carries nothing on, until the ejector's finger
// pushes it out along that path.
func TestANestKeepsItsPartUntilAPusherTakesIt(t *testing.T) {
	plan := dialCell(t, `,{"id":"ejector","module":"hub-ejector","place":{"on":"dial.h1","at":0}}`)
	p := New(plan)
	put(t, p, "dial.put", "housing")
	on := func() string {
		t.Helper()
		ws := p.Workpieces()
		if len(ws) != 1 {
			t.Fatalf("one housing, not %d", len(ws))
		}
		return ws[0].On
	}
	steps(p, 1, nil)
	if got := on(); got != "dial.nest1" {
		t.Fatalf("the housing should stay in its nest, not go onto %q", got)
	}
	set(t, p, plan, "ejector.eject.extend", 1)
	steps(p, 1.5, nil)
	if got := on(); got != "ejector.out" {
		t.Errorf("the ejector pushes the housing out of the nest, which is on %q", got)
	}
}

// A bushing set onto a housing goes in only its lead-in and stands proud, as an
// interference fit does (K41). The press's ram stops on it, and its pressure switch says so;
// held there for the dwell time, the ram pushes it home, following it down, and it sits
// for good.
func TestAPressPushesABushingHome(t *testing.T) {
	plan := dialCell(t, `,{"id":"press","module":"press","place":{"on":"dial.p1","at":0}}`)
	p := New(plan)
	put(t, p, "dial.put", "housing")
	steps(p, 0.5, nil)
	setDown(t, p, "bushing", 0)
	housing := &p.parts[0]
	if l := housing.loads; len(l) != 1 || l[0].off.Z != 37 || l[0].bond != rests {
		t.Fatalf("the bushing goes 3 mm into the housing, 40 mm high, and rests there: %+v", l)
	}
	set(t, p, plan, "press.ram.extend", 1)
	low := 1.0
	steps(p, 0.4, func() {
		if state(t, p, plan, "press.ram.pressing") == 1 {
			low = min(low, state(t, p, plan, "press.ram.position"))
		}
	})
	if low > 0.32 || low < 0.3 {
		t.Errorf("the ram stops on the bushing standing 21 mm proud, 18.5 mm down its stroke of 60, not at %.3f", low)
	}
	steps(p, 0.5, nil)
	if l := housing.loads; math.Abs(l[0].off.Z-16) > 1e-9 || l[0].bond != pressed {
		t.Fatalf("the press pushes the bushing home and fixes it: %+v", l)
	}
	if pos := state(t, p, plan, "press.ram.position"); math.Abs(pos-39.5/60) > 0.01 || state(t, p, plan, "press.ram.pressing") != 1 {
		t.Errorf("the ram follows it down to 39.5 mm and presses on: %.3f", pos)
	}
	set(t, p, plan, "press.ram.extend", 0)
	set(t, p, plan, "press.ram.retract", 1)
	steps(p, 0.1, nil)
	if state(t, p, plan, "press.ram.pressing") != 0 {
		t.Error("the pressure switch drops as the ram goes up")
	}
}

// A housing whose bore is too tight stops the bushing that a press pushes into it short of
// home, by as much as its kind says, however long the press presses (K41).
func TestATightBoreStopsABushingShortOfHome(t *testing.T) {
	plan := dialCell(t, `,{"id":"press","module":"press","place":{"on":"dial.p1","at":0}}`)
	p := New(plan)
	put(t, p, "dial.put", "housing-burred")
	steps(p, 0.5, nil)
	setDown(t, p, "bushing", 0)
	set(t, p, plan, "press.ram.extend", 1)
	steps(p, 2, nil)
	if l := p.parts[0].loads; math.Abs(l[0].off.Z-22) > 1e-9 || l[0].bond != pressed {
		t.Fatalf("the bushing stays 6 mm proud of home, at 22 mm, and is fixed there: %+v", l)
	}
	if pos := state(t, p, plan, "press.ram.position"); math.Abs(pos-33.5/60) > 0.01 {
		t.Errorf("the ram stops 6 mm short of home, at 33.5 mm: %.3f", pos)
	}
}

// The marking laser makes a marked housing of each kind of housing, by its "{kind}-marked":
// a burred one stays burred. One that is marked already, for which the set has no kind marked
// again, it marks all the same and stays as it is, so that the laser is done with it.
func TestALaserMarksEachKindItsOwnWay(t *testing.T) {
	plan := dialCell(t, `,{"id":"marker","module":"marking-laser","place":{"on":"dial.p1","at":0}}`)
	for kind, want := range map[string]string{"housing": "housing-marked", "housing-burred": "housing-burred-marked", "housing-marked": "housing-marked"} {
		p := New(plan)
		put(t, p, "dial.put", kind)
		steps(p, 0.5, nil)
		set(t, p, plan, "marker.mark.on", 1)
		steps(p, 3, nil)
		if got := p.parts[0].kind; got != want {
			t.Errorf("the laser makes %s of %s, not %s", want, kind, got)
		}
		if done := state(t, p, plan, "marker.mark.done"); done != 1 {
			t.Errorf("the laser is done with %s", kind)
		}
	}
}
