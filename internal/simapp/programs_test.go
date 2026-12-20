package simapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/internal/plcprog"
)

// The reference station comes with an example program, which the programming tool offers and
// puts in place of the project's program, where it builds.
func TestTheExampleProgramOfTheReferenceStation(t *testing.T) {
	s, _ := newService(t)
	p := NewProgramService(s)
	proj, err := p.Open("", "")
	if err != nil {
		t.Fatal(err)
	}
	if proj.PLC != "cabinet" || len(proj.Example) != 1 || proj.Example[0] != "PLC_PRG.st" {
		t.Fatalf("the project offers the example: %+v", proj)
	}
	if res, err := p.Build("", ""); err != nil || !res.OK {
		t.Fatalf("the template builds: %+v %v", res, err)
	}
	written, err := p.LoadExample("", "")
	if err != nil || len(written) != 1 {
		t.Fatalf("loading the example: %v %v", written, err)
	}
	src, err := p.ReadFile("", "", "PLC_PRG.st")
	if err != nil || !strings.Contains(src, "two layers of four") {
		t.Fatalf("the main program is the example's: %v", err)
	}
	if res, err := p.Build("", ""); err != nil || !res.OK {
		t.Fatalf("the example builds: %+v %v", res, err)
	}
}

// A new program has the I/O list: a row for every input and output of the PLC under its
// connector, named as the station suggests. A name changed there is what the program sees,
// and the project is of the format that older apps refuse, as they would not read the names.
func TestANewProgramHasTheIOList(t *testing.T) {
	s, _ := newService(t)
	p := NewProgramService(s)
	proj, err := p.Open("", "")
	if err != nil {
		t.Fatal(err)
	}
	if !proj.UsesIO || proj.Files[0].Name != plcprog.IOFile {
		t.Fatalf("the program has the I/O list first: %+v", proj.Files)
	}
	rows, err := p.IOList("", "")
	if err != nil || len(rows) == 0 {
		t.Fatalf("rows: %v %v", rows, err)
	}
	first := rows[0]
	if !first.Input || first.At != "%IX0.0" || !strings.HasSuffix(first.Group, " · inputs, byte 0") || first.Variable == "" || first.Variable != first.Suggested {
		t.Errorf("the first row: %+v", first)
	}
	if err := p.SetIO("", "", first.At, "firstIn"); err != nil {
		t.Fatal(err)
	}
	if src, _ := p.ReadFile("", "", plcprog.IOFile); !strings.Contains(src, "firstIn AT %IX0.0") {
		t.Errorf("the program sees the name:\n%s", src)
	}
	if res, err := p.Build("", ""); err != nil || !res.OK {
		t.Fatalf("it builds: %+v %v", res, err)
	}
	def, _, err := readProject(s.proj.dir())
	if err != nil || def.Format != ProjectFormat {
		t.Errorf("a project with the I/O list is of format %d: %v", def.Format, err)
	}
}

// A project made before the I/O list keeps the Bits list, and its format, so that older apps
// still open it, until Use the I/O list moves its program on.
func TestAProgramMadeBeforeMovesOntoTheIOList(t *testing.T) {
	s, _ := newService(t)
	p := NewProgramService(s)
	proj, err := p.Open("", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(proj.Folder); err != nil {
		t.Fatal(err)
	}
	old, err := plcprog.Open(proj.Folder, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := old.Replace(map[string][]byte{"StepChain.st": []byte("PROGRAM StepChain\nEND_PROGRAM\n")}); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	err = s.saveProject()
	s.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if def, _, _ := readProject(s.proj.dir()); def.Format != OldestProjectFormat {
		t.Errorf("a project with the Bits list is of format %d", def.Format)
	}
	if again, _ := p.Open("", ""); again.UsesIO || again.Files[0].Name != plcprog.BitsFile {
		t.Fatalf("the program keeps the Bits list: %+v", again.Files)
	}
	if err := p.UseIOList("", ""); err != nil {
		t.Fatal(err)
	}
	if again, _ := p.Open("", ""); !again.UsesIO {
		t.Fatal("the program has moved onto the I/O list")
	}
	if def, _, _ := readProject(s.proj.dir()); def.Format != ProjectFormat {
		t.Errorf("and the project is of format %d", def.Format)
	}
	if res, err := p.Build("", ""); err != nil || !res.OK {
		t.Fatalf("it builds: %+v %v", res, err)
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

// Run in the programming tool loads the program only when it has to: the first time, and after
// the files changed, but not when the program was only held, which then goes on with its
// variables. The tool can tell when what runs is older than the files.
func TestRunLoadsTheProgramOnlyWhenItChanged(t *testing.T) {
	s, _ := newService(t)
	p := NewProgramService(s)
	proj, err := p.Open("", "")
	if err != nil {
		t.Fatal(err)
	}
	r, err := p.RunLatest("", "")
	if err != nil || !r.OK || !r.Loaded {
		t.Fatalf("the first Run loads: %+v %v", r, err)
	}
	if st, _ := p.Status(""); !st.Connected || st.State != "running" {
		t.Fatalf("and runs, connected: %+v", st)
	}
	if changed, err := p.Changed("", ""); err != nil || changed {
		t.Fatalf("what runs is what is saved: %v %v", changed, err)
	}
	if err := p.Stop(""); err != nil {
		t.Fatal(err)
	}
	if r, err := p.RunLatest("", ""); err != nil || r.Loaded {
		t.Fatalf("a held program goes on: %+v %v", r, err)
	}
	src, err := p.ReadFile("", "", "PLC_PRG.st")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.SaveFile(proj.Project, proj.PLC, "", "PLC_PRG.st", strings.Replace(src, "currentStep := 10;", "currentStep := 20;", 1)); err != nil {
		t.Fatal(err)
	}
	if changed, _ := p.Changed("", ""); !changed {
		t.Fatal("a saved change is not loaded yet")
	}
	if r, err := p.RunLatest("", ""); err != nil || !r.OK || !r.Loaded {
		t.Fatalf("Run loads the change: %+v %v", r, err)
	}
	if st, _ := p.Status(""); st.State != "running" {
		t.Fatalf("and runs it: %+v", st)
	}
	if changed, _ := p.Changed("", ""); changed {
		t.Fatal("after Run, the change is loaded")
	}
}

// The program editor lists the station's PLCs by their modules, with their names and how the
// project means each to connect, so that it shows a program for each soft PLC.
func TestTheEditorListsTheStationsPLCs(t *testing.T) {
	s, _ := newService(t)
	p := NewProgramService(s)
	st, err := p.Station()
	if err != nil {
		t.Fatal(err)
	}
	if len(st.PLCs) != 1 || st.PLCs[0].ID == "" || st.PLCs[0].Name == "" || st.Name == "" {
		t.Fatalf("one PLC, named: %+v", st)
	}
	if err := s.SetPLC(PLCConfig{Mode: PLCSoft}); err != nil {
		t.Fatal(err)
	}
	if st, _ := p.Station(); st.PLCs[0].Mode != PLCSoft {
		t.Fatalf("the PLC runs in the soft PLC: %+v", st.PLCs[0])
	}
}
