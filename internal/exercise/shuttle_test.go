package exercise_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/toblu96/taktwin/internal/exercise"
)

// The example program of the shuttle logistics station sends each shuttle with the load it
// takes at the infeed to the dock for it, pallets to P and boxes to A, and lets only one
// shuttle at a time into the zone where the back straights meet.
func TestTheExampleProgramDeliversLoads(t *testing.T) {
	if !exercise.Passed(runWithProgram(t, "deliver-loads", "programs/shuttle-logistics/cabinet")) {
		t.Fatal("the example does not deliver the loads")
	}
}

// With the feeder on, the example program keeps the shuttles busy for five minutes: every
// pallet goes to P and every box to A, nothing is lost and nothing runs into anything, and
// never more than one shuttle is deep in the zone.
func TestTheShuttlesKeepUpWithTheFeeder(t *testing.T) {
	e, _, _ := withProgram(t, "deliver-loads", "programs/shuttle-logistics/cabinet")
	at := map[string]int{}
	for i, n := range e.Scene().States {
		at[n] = i
	}
	value := func(s []float64, name string) float64 {
		i, ok := at[name]
		if !ok {
			t.Fatalf("the station has no state %s", name)
		}
		return s[i]
	}
	e.Advance(time.Second)
	if err := e.SetControl("console.start", true); err != nil {
		t.Fatal(err)
	}
	e.Advance(300 * time.Millisecond)
	if err := e.SetControl("console.start", false); err != nil {
		t.Fatal(err)
	}
	if err := e.SetControl("feeder.run", true); err != nil {
		t.Fatal(err)
	}
	a, p := 0.0, 0.0
	for range 3000 {
		e.Advance(100 * time.Millisecond)
		s := e.Snapshot()
		if n := value(s.States, "dockA.taken.count"); n != a {
			a = n
			if value(s.States, "dockA.taken.value") == 0 {
				t.Errorf("%.1f s: a pallet reaches the box dock", s.Time)
			}
		}
		if n := value(s.States, "dockP.taken.count"); n != p {
			p = n
			if value(s.States, "dockP.taken.value") != 0 {
				t.Errorf("%.1f s: a box reaches the pallet dock", s.Time)
			}
		}
		// Deep in the zone: on the back straight past its entry mark, on the outer one past
		// its, or on the curve back before the exit mark.
		in := 0
		for c := 1; c <= 3; c++ {
			track, v := value(s.States, fmt.Sprintf("cart%d.drive.track", c)), value(s.States, fmt.Sprintf("cart%d.drive.value", c))
			if track == 3 && v > 4100 || track == 4 && v > 5300 || track == 5 && v < 1200 {
				in++
			}
		}
		if in > 1 {
			t.Fatalf("%.1f s: %d shuttles are in the zone", s.Time, in)
		}
		if len(s.Hits) > 0 || s.FellOff > 0 {
			t.Fatalf("%.1f s: hits %v, %d lost", s.Time, s.Hits, s.FellOff)
		}
	}
	if a < 5 || p < 3 {
		t.Errorf("in five minutes the shuttles deliver %v boxes and %v pallets", a, p)
	}
}
