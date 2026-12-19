package simapp

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/internal/model"
)

// sorting opens a project on the parcel sorting exercise with the station's example program,
// in expert mode, and gives its service and file.
func sorting(t *testing.T) (*Service, string) {
	t.Helper()
	s, _ := newService(t)
	expertOn(t)
	if _, err := s.NewProject("Sorting", Base{Exercise: "sort-parcels"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(softPLCs.Close)
	if _, err := NewProgramService(s).LoadExample("", ""); err != nil {
		t.Fatal(err)
	}
	return s, s.Project().Path
}

// formatOf is the format a project file says it has.
func formatOf(t *testing.T, file string) int {
	t.Helper()
	pf, err := readProjectFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return pf.def.Format
}

// The programs of an exercise's project are kept as its solution, which is then checked on a
// station of its own, with no PLC connected and the running station left as it is. The result
// stays with the project until the exercise changes.
func TestASolutionIsCheckedWithoutTheRunningStation(t *testing.T) {
	s, file := sorting(t)
	if info, err := s.Solution(file); err != nil || info.Has || !info.Programs {
		t.Fatalf("a project without a solution: %+v, %v", info, err)
	}
	if _, err := s.CheckSolution(file); err != nil {
		t.Fatal(err)
	}
	if st := s.SolutionCheck(); !strings.Contains(st.Error, "no solution") {
		t.Errorf("checking none: %+v", st)
	}
	info, err := s.KeepSolution()
	if err != nil {
		t.Fatal(err)
	}
	if !info.Has || !info.Same || info.Checked || info.Stale {
		t.Errorf("just kept: %+v", info)
	}
	st, err := s.CheckSolution(file)
	if err != nil {
		t.Fatal(err)
	}
	if st.Running || st.Error != "" || !passed(st) || len(st.Lines) != len(st.Planned) {
		t.Fatalf("the example program as the solution: %+v", st)
	}
	if s.Check().Running || len(s.Check().Lines) > 0 || s.proj.def.LastCheck != nil {
		t.Error("the solution's check shows as the student's")
	}
	if info, err = s.Solution(file); err != nil || !info.Checked || !info.Passed || info.At == "" {
		t.Errorf("after its check: %+v, %v", info, err)
	}
	if _, err := s.OwnExercise(); err != nil {
		t.Fatal(err)
	}
	if info, err = s.Solution(file); err != nil || info.Checked || info.Passed || !info.Stale {
		t.Errorf("after the exercise changed: %+v, %v", info, err)
	}
}

// A solution that does not do what the exercise asks fails with the line and why, one that
// does not build says where, and a check can be stopped, which says nothing about it.
func TestASolutionThatDoesNotWorkSaysWhy(t *testing.T) {
	s, file := sorting(t)
	main := filepath.Join(s.proj.dir(), "programs", "cabinet", "PLC_PRG.st")
	if err := os.WriteFile(main, []byte("PROGRAM PLC_PRG\nEND_PROGRAM\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.KeepSolution(); err != nil {
		t.Fatal(err)
	}
	st, err := s.CheckSolution(file)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(st.Lines); n != 1 || st.Lines[0].OK || len(st.Lines[0].Reasons) == 0 {
		t.Fatalf("a program that does nothing: %+v", st)
	}
	if info, _ := s.Solution(file); !info.Checked || info.Passed {
		t.Errorf("a failed solution: %+v", info)
	}

	if err := os.WriteFile(main, []byte("PROGRAM PLC_PRG\n  nothing := 1;\nEND_PROGRAM\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.KeepSolution(); err != nil {
		t.Fatal(err)
	}
	if st, err = s.CheckSolution(file); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(st.Error, "The solution does not build: PLC_PRG.st, line 2: ") {
		t.Errorf("a program that does not build: %q", st.Error)
	}
}

// What is handed out never has the solution, also when the programs go along. Without the
// programs it stays in the format older apps open, while the project itself is in the newer
// one, which they refuse; with them it is in the newer one too, as its programs have the I/O
// list. Others' copies of the project's original do not have the solution either.
func TestASolutionIsNeverHandedOut(t *testing.T) {
	s, file := sorting(t)
	secret := []byte("(* the solution *)\n")
	marker := filepath.Join(s.proj.dir(), "programs", "cabinet", "Marker.st")
	if err := os.WriteFile(marker, secret, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.KeepSolution(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	if _, err := s.KeepAsOriginal(); err != nil {
		t.Fatal(err)
	}
	if info, _ := s.Solution(file); !info.Has || info.Same {
		t.Errorf("programs changed since the solution was kept: %+v", info)
	}
	files, err := s.projectFiles(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, programs := range []bool{false, true} {
		out := filepath.Join(t.TempDir(), "out"+ProjectExtension)
		if err := handOut(files, out, programs); err != nil {
			t.Fatal(err)
		}
		pf, err := readProjectFile(out)
		if err != nil {
			t.Fatal(err)
		}
		for name, data := range pf.files {
			if strings.Contains(name, "solution") || bytes.Contains(data, secret) {
				t.Errorf("with programs %v, the copy has %s", programs, name)
			}
		}
		want := OldestProjectFormat
		if programs {
			want = ProjectFormat
		}
		if pf.def.Solution != nil || formatOf(t, out) != want {
			t.Errorf("with programs %v, the copy is %+v", programs, pf.def)
		}
	}

	s.CloseProject()
	if got := formatOf(t, file); got != ProjectFormat {
		t.Errorf("the project with a solution is of format %d", got)
	}
	// It is there again when the project is opened, and gone once it is removed.
	if _, err := s.OpenProjectFile(file, OpenOptions{}); err != nil {
		t.Fatal(err)
	}
	if info, err := s.UseSolution(); err != nil || !info.Same {
		t.Fatalf("the solution put into the programs: %+v, %v", info, err)
	}
	if got, _ := os.ReadFile(filepath.Join(s.proj.dir(), "programs", "cabinet", "Marker.st")); !bytes.Equal(got, secret) {
		t.Error("the programs are not the solution")
	}
	if info, err := s.DropSolution(); err != nil || info.Has {
		t.Fatalf("removed: %+v, %v", info, err)
	}
	s.CloseProject()
	if got := formatOf(t, file); got != ProjectFormat {
		t.Errorf("without its solution, the project is of format %d, as its programs have the I/O list", got)
	}
}

// Only a teacher, in expert mode, keeps, uses or removes a solution, and only an exercise has
// one.
func TestOnlyExpertModeKeepsASolution(t *testing.T) {
	s, _ := sorting(t)
	if err := (SettingsService{}).SetExpertMode(false); err != nil {
		t.Fatal(err)
	}
	for name, f := range map[string]func() (SolutionInfo, error){"keep": s.KeepSolution, "use": s.UseSolution, "drop": s.DropSolution} {
		if _, err := f(); err == nil {
			t.Errorf("%s without expert mode", name)
		}
	}
	expertOn(t)
	if _, err := s.NewProject("Station", Base{Station: "parcel-sorting"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.KeepSolution(); err == nil {
		t.Error("a station's project keeps a solution")
	}
}

// Writing an exercise leaves its solution alone: saving it keeps the solution, which then
// counts as not checked.
func TestSavingAnExerciseKeepsItsSolution(t *testing.T) {
	s, file := sorting(t)
	if _, err := s.OwnExercise(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.KeepSolution(); err != nil {
		t.Fatal(err)
	}
	if st, err := s.CheckSolution(file); err != nil || !passed(st) {
		t.Fatalf("%+v, %v", st, err)
	}
	d, err := s.ExerciseDraft()
	if err != nil {
		t.Fatal(err)
	}
	d.Exercise.Steps = append(d.Exercise.Steps, model.StepDef{Line: "More", Until: "lost > 0", Within: 1})
	if _, err := s.SaveExercise(d.Exercise, d.Instructions); err != nil {
		t.Fatal(err)
	}
	if info, err := s.Solution(file); err != nil || !info.Has || !info.Stale {
		t.Errorf("%+v, %v", info, err)
	}
	if st, err := s.CheckSolution(file); err != nil || passed(st) || st.Lines[len(st.Lines)-1].Line != "More" {
		t.Errorf("the new line passes: %+v, %v", st, err)
	}
}
