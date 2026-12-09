package exercise_test

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcprog"
	"github.com/toblu96/taktwin/internal/softplc"
)

// runCell runs the assembly cell, set up as one of its exercises says, with its example
// program on the soft PLC through that exercise.
func runCell(t *testing.T, exerciseID string) []exercise.Check {
	return runWithProgram(t, exerciseID, "programs/assembly-cell/cabinet")
}

// runWithProgram runs the station of an exercise of the app's own collection, set up as the
// exercise says, with the example program in the folder example on the soft PLC through
// that exercise.
func runWithProgram(t *testing.T, exerciseID, example string) []exercise.Check {
	t.Helper()
	e, ex, soft := withProgram(t, exerciseID, example)
	checks, err := exercise.Run(e, ex, exercise.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("simulated %.1f s", e.Snapshot().Time)
	if !exercise.Passed(checks) {
		for _, c := range checks {
			t.Log(c)
		}
		for _, w := range e.Snapshot().Workpieces {
			t.Logf("%s on %s at %v loads %v", w.Kind, w.On, w.At, w.Loads)
		}
		t.Logf("hits: %v; lost %d; step %+v", e.Snapshot().Hits, e.Snapshot().FellOff, soft.Step())
		for i, name := range e.Scene().States {
			if strings.HasSuffix(name, ".taken.count") || strings.HasSuffix(name, ".bin.count") {
				t.Logf("%s = %v", name, e.Snapshot().States[i])
			}
		}
	}
	return checks
}

// withProgram makes the station of an exercise of the app's own collection, set up as the
// exercise says, with the example program in the folder example running on its soft PLC.
func withProgram(t *testing.T, exerciseID, example string) (*engine.Engine, *model.ExerciseDef, *clocked) {
	t.Helper()
	lib := model.NewLibrary(catalog.Reference, catalog.Base)
	bundle, ex, err := lib.LoadExercise(exerciseID)
	if err != nil {
		t.Fatal(err)
	}
	probe, err := engine.New(bundle, softplc.Idle{})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	proj, err := plcprog.Open(dir, plcprog.Signals(probe.Scene().PLC))
	if err != nil {
		t.Fatal(err)
	}
	files, err := fs.ReadDir(catalog.Reference, example)
	if err != nil || len(files) == 0 {
		t.Fatalf("the collection has an example program in %s: %v", example, err)
	}
	for _, f := range files {
		data, err := fs.ReadFile(catalog.Reference, path.Join(example, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f.Name()), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	prog, diags, err := proj.Build()
	if err != nil {
		t.Fatal(err)
	}
	if prog == nil {
		t.Fatalf("the example does not build: %v", diags)
	}
	soft := &clocked{Soft: plcprog.NewSoft("Soft PLC")}
	soft.UseClock(func() time.Duration { return time.Duration(soft.scans) * prog.Cycle() })
	if err := soft.Download(prog, proj.Meta.Step); err != nil {
		t.Fatal(err)
	}
	if err := soft.Start(); err != nil {
		t.Fatal(err)
	}
	e, err := engine.New(bundle, soft)
	if err != nil {
		t.Fatal(err)
	}
	return e, ex, soft
}

// The example program of the assembly cell assembles the housings in its magazine: each is
// loaded into a nest, marked, gets a bushing pressed in, is checked and leaves on a carrier.
func TestTheExampleProgramAssemblesParts(t *testing.T) {
	if !exercise.Passed(runCell(t, "assemble-parts")) {
		t.Fatal("the example does not assemble the parts")
	}
}

// With the code reader taught another code, the example program pushes every part out at
// the reject station, down the chute into the bin, and sets none onto a carrier.
func TestTheExampleProgramRejectsParts(t *testing.T) {
	if !exercise.Passed(runCell(t, "reject-parts")) {
		t.Fatal("the example does not reject the parts")
	}
}
