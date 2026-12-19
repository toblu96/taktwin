package simapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The solution of an exercise is a program of its own, which its author opens, changes and
// builds beside the start: opened the first time, it is made from the start, and from then on
// each keeps its own files.
func TestTheSolutionIsAProgramOfItsOwn(t *testing.T) {
	s, file := sorting(t)
	p := NewProgramService(s)
	start, err := p.Open("", VersionStart)
	if err != nil {
		t.Fatal(err)
	}
	if !start.Versions || start.Version != VersionStart {
		t.Fatalf("an exercise for an expert has two versions: %+v", start)
	}
	solution, err := p.Open("", VersionSolution)
	if err != nil {
		t.Fatal(err)
	}
	if solution.Version != VersionSolution || len(solution.Files) != len(start.Files) || !strings.Contains(filepath.ToSlash(solution.Folder), "/solution/cabinet") {
		t.Fatalf("the solution is made from the start: %+v", solution)
	}
	if info, _ := s.Solution(file); !info.Has || !info.Same {
		t.Fatalf("the project keeps it as the solution: %+v", info)
	}
	if err := p.SaveFile(solution.Project, "cabinet", VersionSolution, "Extra.st", "PROGRAM Extra\nEND_PROGRAM\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.proj.dir(), "programs", "cabinet", "Extra.st")); err == nil {
		t.Error("a file of the solution went into the start")
	}
	if src, err := p.ReadFile("", VersionSolution, "Extra.st"); err != nil || !strings.Contains(src, "Extra") {
		t.Errorf("the solution's own file: %q %v", src, err)
	}
	if info, _ := s.Solution(file); info.Same {
		t.Error("the start and the solution differ now")
	}
	if res, err := p.Build("", VersionSolution); err != nil || !res.OK {
		t.Errorf("the solution builds: %+v %v", res, err)
	}
	// What the editor of each was left at is its own.
	if err := p.SetEditorState("", VersionSolution, EditorState{Open: []string{"Extra.st"}, Active: "Extra.st"}); err != nil {
		t.Fatal(err)
	}
	if got := p.EditorState("", VersionStart); got.Active == "Extra.st" {
		t.Errorf("the start's editor has the solution's place: %+v", got)
	}
}

// Only an expert on an exercise has a solution: a station's project and a student have the
// start alone, and no way to the solution's files.
func TestOnlyAnExpertOnAnExerciseHasASolution(t *testing.T) {
	s, _ := newService(t)
	p := NewProgramService(s)
	expertOn(t)
	if _, err := p.Open("", VersionSolution); err == nil {
		t.Error("a station's project has a solution")
	}
	if proj, _ := p.Open("", ""); proj.Versions {
		t.Error("a station's project has two versions")
	}
	if _, err := s.NewProject("Sorting", Base{Exercise: "sort-parcels"}); err != nil {
		t.Fatal(err)
	}
	if err := (SettingsService{}).SetExpertMode(false); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Open("", VersionSolution); err == nil {
		t.Error("a student opens the solution")
	}
	if err := p.SaveFile(s.proj.key(), "cabinet", VersionSolution, "X.st", ""); err == nil {
		t.Error("a student writes into the solution")
	}
	if proj, err := p.Open("", ""); err != nil || proj.Versions || proj.Version != VersionStart {
		t.Errorf("a student's program: %+v %v", proj, err)
	}
}

// A student in an exercise gets no example program, which would solve it; its author and
// anyone on a station's project do.
func TestStudentsHaveNoExampleProgramInAnExercise(t *testing.T) {
	s, _ := newService(t)
	p := NewProgramService(s)
	if _, err := s.NewProject("Sorting", Base{Exercise: "sort-parcels"}); err != nil {
		t.Fatal(err)
	}
	if proj, err := p.Open("", ""); err != nil || len(proj.Example) != 0 {
		t.Fatalf("a student is offered the example: %+v %v", proj.Example, err)
	}
	if _, err := p.LoadExample("", ""); err == nil {
		t.Error("a student loads the example")
	}
	expertOn(t)
	if proj, _ := p.Open("", ""); len(proj.Example) == 0 {
		t.Error("the exercise's author has no example")
	}
}

// Run in simulation loads the version asked for into the soft PLC, connects the simulation and
// runs it, and the soft PLC says which version it has; Connect after it keeps that version.
func TestRunInSimulationRunsTheVersionAskedFor(t *testing.T) {
	s, _ := sorting(t)
	p := NewProgramService(s)
	if _, err := p.Open("", VersionSolution); err != nil {
		t.Fatal(err)
	}
	if res, err := p.Run("", VersionSolution); err != nil || !res.OK {
		t.Fatalf("running the solution: %+v %v", res, err)
	}
	st, err := p.Status("")
	if err != nil {
		t.Fatal(err)
	}
	if !st.Connected || st.State != "running" || st.Version != VersionSolution {
		t.Fatalf("after running the solution: %+v", st)
	}
	if res, err := p.Run("", VersionStart); err != nil || !res.OK {
		t.Fatalf("running the start: %+v %v", res, err)
	}
	if st, _ := p.Status(""); st.State != "running" || st.Version != VersionStart {
		t.Fatalf("after running the start: %+v", st)
	}
}

// The start is checked as the solution is, on a station of its own, and the project keeps how
// it went until its programs change; the files of each version say which differ.
func TestTheStartIsCheckedAsTheSolutionIs(t *testing.T) {
	s, file := sorting(t)
	st, err := s.CheckStart(file)
	if err != nil {
		t.Fatal(err)
	}
	if st.Version != VersionStart || st.Error != "" || !passed(st) {
		t.Fatalf("the example program as the start: %+v", st)
	}
	info, err := s.Solution(file)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Start.Checked || !info.Start.Passed || info.Start.At == "" || info.Checked {
		t.Fatalf("after the start's check: %+v", info)
	}
	if _, err := NewProgramService(s).Open("", VersionSolution); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(s.proj.dir(), "programs", "cabinet", "PLC_PRG.st")
	if err := os.WriteFile(main, []byte("PROGRAM PLC_PRG\nEND_PROGRAM\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, _ = s.Solution(file)
	if info.Start.Checked || !info.Start.Stale {
		t.Errorf("a changed start: %+v", info.Start)
	}
	if len(info.PLCs) != 1 || info.PLCs[0].PLC != "cabinet" || len(info.PLCs[0].Differ) != 1 || info.PLCs[0].Differ[0] != "PLC_PRG.st" {
		t.Errorf("the files of each version: %+v", info.PLCs)
	}
	if st, _ = s.CheckStart(file); passed(st) || st.Version != VersionStart {
		t.Errorf("a start that does nothing passes: %+v", st)
	}
}

// Opening the start of an exercise makes no solution: the solution is made only when it is
// opened itself, so an exercise without one is handed out without a warning.
func TestOpeningTheStartMakesNoSolution(t *testing.T) {
	svc, file := sorting(t)
	prog := NewProgramService(svc)
	p, err := prog.Open("", VersionStart)
	if err != nil {
		t.Fatal(err)
	}
	if p.Other {
		t.Error("the start says it has a solution to compare with before one was made")
	}
	info, err := svc.Solution(file)
	if err != nil {
		t.Fatal(err)
	}
	if info.Has {
		t.Error("opening the start made a solution")
	}
	if _, err := prog.Open("", VersionSolution); err != nil {
		t.Fatal(err)
	}
	if p, _ = prog.Open("", VersionStart); !p.Other {
		t.Error("the start does not see the solution made since")
	}
}
