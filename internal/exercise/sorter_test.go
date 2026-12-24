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

// A PLC outside the app keeps its own time: at 5×, with a cycle of 20 ms, it sees the station only
// every 100 ms of its time, and its timers run 20 ms a scan. The PLC's fast counter counts the encoder in every step of the
// simulation all the same, so the example program still sorts every parcel.
func TestTheExampleProgramSortsParcelsAtFiveTimesTheSpeedOutsideTheApp(t *testing.T) {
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

// With nothing taking the parcels away, each stays where the station sorts it, and the
// exercise's rules say where that is: a check line with rules() finds every parcel in its
// place, {place} names it, and Take away takes the parcels that wait at the end of the branch
// belt.
func TestTheExampleProgramSortsParcelsWhereTheRulesSay(t *testing.T) {
	checks := runWithProgram(t, "sort-parcels-by-rules", "programs/parcel-sorting/cabinet")
	if !exercise.Passed(checks) {
		t.Fatalf("the example does not sort the parcels where the rules say: %+v", checks[len(checks)-1])
	}
	if checks[3].Line != "The parcel reaches the end of the branch belt, and every one before it is still where it belongs" {
		t.Fatalf("{place} is not the rule's place: %q", checks[3].Line)
	}
}

// A rule that wants parcels B in the chute at the rear fails the check at the first parcel B,
// which the program sorts into the chute at the front: the steps read where each parcel
// belongs from the rules alone.
func TestARuleSaysWhereAParcelBelongs(t *testing.T) {
	e, ex, _ := withProgram(t, "sort-parcels-by-rules", "programs/parcel-sorting/cabinet")
	ex.Rules[1].EndsOn, ex.Rules[1].Place = "chuteC.rollers", "the chute at the rear"
	checks, err := exercise.Run(e, ex, exercise.Options{})
	if err != nil {
		t.Fatal(err)
	}
	last := checks[len(checks)-1]
	if last.OK || last.Line != "The parcel reaches the chute at the rear, and every one before it is still where it belongs" || len(checks) != 5 {
		t.Fatalf("the check goes on as if parcel B were in its place: %+v", last)
	}
}
