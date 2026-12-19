package simapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The reference station comes with an example program, which the programming tool offers and
// copies into the project, where it builds.
func TestTheExampleProgramOfTheReferenceStation(t *testing.T) {
	s, _ := newService(t)
	p := NewProgramService(s)
	proj, err := p.Open("", "")
	if err != nil {
		t.Fatal(err)
	}
	if proj.PLC != "cabinet" || len(proj.Example) != 1 || proj.Example[0] != "StepChain.st" {
		t.Fatalf("the project offers the example: %+v", proj)
	}
	if res, err := p.Build("", ""); err != nil || !res.OK {
		t.Fatalf("the template builds: %+v %v", res, err)
	}
	written, err := p.LoadExample("", "")
	if err != nil || len(written) != 1 {
		t.Fatalf("loading the example: %v %v", written, err)
	}
	src, err := p.ReadFile("", "", "StepChain.st")
	if err != nil || !strings.Contains(src, "two layers of four") {
		t.Fatalf("the step chain is the example's: %v", err)
	}
	if res, err := p.Build("", ""); err != nil || !res.OK {
		t.Fatalf("the example builds: %+v %v", res, err)
	}
}

// Connect on a soft PLC leaves the station ready to work: the project's program is built,
// loaded and started without opening the programming tool, as after the project opens again.
func TestConnectRunsTheSoftPLCsProgram(t *testing.T) {
	s, _ := newService(t)
	p := NewProgramService(s)
	if _, err := p.LoadExample("", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PlanPLCFor("", PLCSoft); err != nil {
		t.Fatal(err)
	}
	if err := s.ConnectPLCFor(""); err != nil {
		t.Fatal(err)
	}
	st, err := p.Status("")
	if err != nil {
		t.Fatal(err)
	}
	if !st.Connected || !st.Loaded || st.State != "running" {
		t.Fatalf("after Connect: %+v", st)
	}
	// Held in the programming tool, it runs again on the next Connect, with what it has loaded.
	if err := p.Stop(""); err != nil {
		t.Fatal(err)
	}
	if err := s.ConnectPLCFor(""); err != nil {
		t.Fatal(err)
	}
	if st, _ := p.Status(""); st.State != "running" {
		t.Fatalf("after Connect again: %+v", st)
	}
}

// A program that does not build is not run by Connect, which says so.
func TestConnectSaysWhenTheProgramDoesNotBuild(t *testing.T) {
	s, _ := newService(t)
	p := NewProgramService(s)
	proj, err := p.Open("", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj.Folder, "Broken.st"), []byte("PROGRAM Broken\nVAR x : INT; END_VAR\nx := ;\nEND_PROGRAM\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PlanPLCFor("", PLCSoft); err != nil {
		t.Fatal(err)
	}
	if err := s.ConnectPLCFor(""); err == nil || !strings.Contains(err.Error(), "does not build") {
		t.Fatalf("Connect with a broken program: %v", err)
	}
}
