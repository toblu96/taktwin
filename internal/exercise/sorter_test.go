package exercise_test

import (
	"testing"
	"time"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/model"
)

// The example program of the parcel sorting station tracks each parcel by the encoder from
// where it comes in, and sorts it by the code the scanner reads: A, B and C each to their
// own place, and a parcel with a torn label to the reject chute.
func TestTheExampleProgramSortsParcels(t *testing.T) {
	if !exercise.Passed(runWithProgram(t, "sort-parcels", "programs/parcel-sorting/cabinet")) {
		t.Fatal("the example does not sort the parcels")
	}
}

// seldom is a PLC that sees the station only every so often, as one behind a link does when
// its computer is busy.
type seldom struct {
	*clocked
	every time.Duration
}

func (s *seldom) Cycle() time.Duration { return s.every }

// At 5×, a PLC with a cycle of 20 ms sees the station only every 100 ms of its time, and its
// timers run 20 ms a scan. The PLC's fast counter counts the encoder in every step of the
// simulation all the same, so the example program still sorts every parcel.
func TestTheExampleProgramSortsParcelsAtFiveTimesTheSpeed(t *testing.T) {
	_, ex, soft := withProgram(t, "sort-parcels", "programs/parcel-sorting/cabinet")
	bundle, _, err := model.NewLibrary(catalog.Reference, catalog.Base).LoadExercise("sort-parcels")
	if err != nil {
		t.Fatal(err)
	}
	soft.UseClock(func() time.Duration { return time.Duration(soft.scans) * 20 * time.Millisecond })
	e, err := engine.New(bundle, &seldom{clocked: soft, every: 100 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	checks, err := exercise.Run(e, ex, exercise.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !exercise.Passed(checks) {
		t.Fatalf("at 5×: %+v", checks[len(checks)-1])
	}
}
