package sim

import (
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
