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

// The encoder's track B changes a quarter of a pulse after track A, 62 ms at the sorting
// belt's speed, and the example program counts both edges of A: it still sorts every parcel
// when the PLC sees the station only every 50 ms, as on a busy computer.
func TestTheExampleProgramSortsParcelsWithASlowPLC(t *testing.T) {
	_, ex, soft := withProgram(t, "sort-parcels", "programs/parcel-sorting/cabinet")
	bundle, _, err := model.NewLibrary(catalog.Reference, catalog.Base).LoadExercise("sort-parcels")
	if err != nil {
		t.Fatal(err)
	}
	every := 50 * time.Millisecond
	soft.UseClock(func() time.Duration { return time.Duration(soft.scans) * every })
	e, err := engine.New(bundle, &seldom{clocked: soft, every: every})
	if err != nil {
		t.Fatal(err)
	}
	checks, err := exercise.Run(e, ex, exercise.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !exercise.Passed(checks) {
		t.Fatalf("with the PLC seeing the station every 50 ms: %+v", checks[len(checks)-1])
	}
}
