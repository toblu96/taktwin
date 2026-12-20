package plcprog

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toblu96/taktwin/internal/link"
	"github.com/toblu96/taktwin/internal/link/opcua"
	"github.com/toblu96/taktwin/internal/opcsim"
	"github.com/toblu96/taktwin/internal/plcio"
)

var signals = []Signal{
	{Name: "B1", Address: "IB0Bit00", Variable: "partThere", Description: "Workpiece there", Input: true},
	{Name: "S1", Address: "IB1Bit00", Variable: "start", Description: "Start button", Input: true, Byte: 1},
	{Name: "G1KF1-2", Address: "QB0Bit00", Description: "Conveyor forward"},
}

// A new project has the I/O list, which names the station's signals as it suggests, and
// PLC_PRG with an empty step chain, and it builds as it is.
func TestANewProjectHasTheIOListAndAStepChain(t *testing.T) {
	p, err := Open(t.TempDir(), signals)
	if err != nil {
		t.Fatal(err)
	}
	files, err := p.Files()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name+":"+f.Kind)
	}
	if got := strings.Join(names, " "); got != "IO.st:IO PLC_PRG.st:PROGRAM" {
		t.Errorf("files: %s", got)
	}
	io, _ := p.Read(IOFile)
	for _, want := range []string{"partThere AT %IX0.0 : BOOL; (* B1: Workpiece there *)", "G1KF1_2 AT %QX0.0 : BOOL; (* G1KF1-2: Conveyor forward *)"} {
		if !strings.Contains(io, want) {
			t.Errorf("the I/O list lacks %s:\n%s", want, io)
		}
	}
	if p.Meta.Step != "PLC_PRG.currentStep" {
		t.Errorf("the simulation shows the step of %q", p.Meta.Step)
	}
	if err := p.Write(IOFile, "x"); err == nil {
		t.Error("the I/O list is no file to write")
	}
	if _, err := os.Stat(filepath.Join(p.Dir, BitsFile)); err == nil {
		t.Error("a project with the I/O list has no Bits list")
	}
	prog, diags, err := p.Build()
	if err != nil || prog == nil {
		t.Fatalf("it builds: %v %v", diags, err)
	}
	if _, err := p.Add("Lamp", "FUNCTION_BLOCK"); err != nil {
		t.Fatal(err)
	}
	if prog, diags, _ := p.Build(); prog == nil {
		t.Errorf("a new function block builds as it is: %v", diags)
	}
}

// The I/O list has a row for every input and output of the PLC, a spare one too, under its
// connector. A name is the program's: it can be changed, or taken away, after which the
// program reads the input by its address. A name stays with its address when the station no
// longer has it.
func TestTheIOListNamesTheAddresses(t *testing.T) {
	table := append(slices.Clone(signals), Signal{Address: "IB0Bit01", At: "%IX0.1", Input: true, Bit: 1, Connector: "X1", Pin: "I1"})
	table[0].Connector, table[0].Pin = "X1", "I0"
	p, err := Open(t.TempDir(), table)
	if err != nil {
		t.Fatal(err)
	}
	rows := p.Channels()
	spare := rows[slices.IndexFunc(rows, func(c Channel) bool { return c.At == "%IX0.1" })]
	if spare.Variable != "" || spare.Signal != "" || spare.Group != "X1 · inputs, byte 0" || spare.Pin != "I1" {
		t.Errorf("the spare input: %+v", spare)
	}
	for _, bad := range []struct{ at, name, why string }{
		{"%IX0.1", "start", "a name twice"},
		{"%IX0.1", "if", "a word of the language"},
		{"%IX0.1", "2nd", "no name"},
		{"%IX0.1", "PLC_PRG", "a POU's name"},
		{"%IX9.0", "far", "an address the PLC does not have"},
	} {
		if err := p.SetIO(bad.at, bad.name); err == nil {
			t.Errorf("%s is refused", bad.why)
		}
	}
	if err := p.SetIO("%IX0.1", "spareIn"); err != nil {
		t.Fatal(err)
	}
	if err := p.SetIO("%IX0.0", ""); err != nil {
		t.Fatal(err)
	}
	if err := p.Write("PLC_PRG.st", "PROGRAM PLC_PRG\nG1KF1_2 := %IX0.0 AND spareIn;\nEND_PROGRAM\n"); err != nil {
		t.Fatal(err)
	}
	if prog, diags, _ := p.Build(); prog == nil {
		t.Fatalf("an address without a name is read by its address: %v", diags)
	}
	again, err := Open(p.Dir, table[:2])
	if err != nil {
		t.Fatal(err)
	}
	rows = again.Channels()
	gone := rows[len(rows)-1]
	if !gone.Gone || gone.At != "%QX0.0" || gone.Variable != "G1KF1_2" {
		t.Errorf("a name stays with an address the station no longer has: %+v", gone)
	}
	if io, _ := again.Read(IOFile); !strings.Contains(io, "G1KF1_2 AT %QX0.0 : BOOL; (* not on the station *)") {
		t.Errorf("and the program still has it:\n%s", io)
	}
}

// A project made before the I/O list keeps its Bits list, IO_Mapping and GVL. Use the I/O
// list moves it on: the names IO_Mapping gives become the I/O list's, they leave the GVL, and
// code that read the Bits list reads the names, so that it builds and runs as before.
func TestAProjectMadeBeforeMovesOntoTheIOList(t *testing.T) {
	p := &Project{Dir: t.TempDir(), signals: signals}
	if err := p.Replace(map[string][]byte{"StepChain.st": []byte(`PROGRAM StepChain
CASE currentStep OF
	0: G1KF1_2 := GVL.partThere AND IB1Bit00;
END_CASE
END_PROGRAM
`)}); err != nil {
		t.Fatal(err)
	}
	if p.UsesIO() {
		t.Fatal("a program without a task gets the template before the I/O list")
	}
	if prog, diags, _ := p.Build(); prog == nil {
		t.Fatalf("it builds with the Bits list: %v", diags)
	}
	if err := p.UseIOList(); err != nil {
		t.Fatal(err)
	}
	files, _ := p.Files()
	var names []string
	for _, f := range files {
		names = append(names, f.Name)
	}
	if got := strings.Join(names, " "); got != "IO.st GVL.st PLC_PRG.st StepChain.st StepHandler.st" {
		t.Errorf("files: %s", got)
	}
	if want := map[string]string{"%IX0.0": "partThere", "%IX1.0": "start", "%QX0.0": "G1KF1_2"}; !maps.Equal(p.Meta.IO, want) {
		t.Errorf("the names: %v", p.Meta.IO)
	}
	gvl, _ := p.Read("GVL.st")
	chain, _ := p.Read("StepChain.st")
	prg, _ := p.Read("PLC_PRG.st")
	if strings.Contains(gvl, "partThere") || !strings.Contains(gvl, "currentStep") {
		t.Errorf("the GVL keeps only the step chain's:\n%s", gvl)
	}
	if !strings.Contains(chain, "G1KF1_2 := partThere AND start;") {
		t.Errorf("the step chain reads the names:\n%s", chain)
	}
	if strings.Contains(prg, "IO_Mapping") {
		t.Errorf("PLC_PRG no longer calls IO_Mapping:\n%s", prg)
	}
	if prog, diags, _ := p.Build(); prog == nil {
		t.Fatalf("it builds with the I/O list: %v", diags)
	}
	if err := p.UseIOList(); err == nil {
		t.Error("it moves once")
	}
}

// A program with a task, as an example program brings, replaces the project's whole, and
// one without names in it gets those the station suggests.
func TestAProgramWithATaskReplacesTheProject(t *testing.T) {
	p, err := Open(t.TempDir(), signals)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Add("Old", "PROGRAM"); err != nil {
		t.Fatal(err)
	}
	if err := p.Replace(map[string][]byte{
		MetaFile:     []byte(`{"programs": ["PLC_PRG"], "cycle": "T#10ms"}`),
		"PLC_PRG.st": []byte("PROGRAM PLC_PRG\nG1KF1_2 := partThere;\nEND_PROGRAM\n"),
	}); err != nil {
		t.Fatal(err)
	}
	files, _ := p.Files()
	if len(files) != 2 || p.Meta.Cycle != "T#10ms" || p.Meta.IO["%IX0.0"] != "partThere" {
		t.Errorf("the program is the one given: %+v %+v", files, p.Meta)
	}
	if prog, diags, _ := p.Build(); prog == nil {
		t.Fatalf("it builds: %v", diags)
	}
}

// The soft PLC serves its image over OPC UA, so the simulation reaches it as it would any
// other PLC: what the station sends in, the program answers.
func TestTheSoftPLCAnswersOverOPCUA(t *testing.T) {
	dir := t.TempDir()
	p, err := Open(dir, signals)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Write("PLC_PRG.st", `PROGRAM PLC_PRG
VAR currentStep : INT; END_VAR
G1KF1_2 := partThere AND start;
IF G1KF1_2 THEN currentStep := 42; END_IF
END_PROGRAM`); err != nil {
		t.Fatal(err)
	}
	prog, diags, _ := p.Build()
	if prog == nil {
		t.Fatal(diags)
	}
	s := NewSoft("Soft PLC test")
	s.SetSpace(opcsim.Space{PLC: "cabinet"})
	if err := s.Serve(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Download(prog, p.Meta.Step); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	resolved, err := opcua.SoftPLC(s.Endpoint(), "cabinet").Resolve(link.Image(), nil)
	if err != nil {
		t.Fatal(err)
	}
	l, err := link.Start(context.Background(), link.Options{Name: "test", Connection: resolved, Program: s.LinkProgram()})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	var in plcio.Image
	in.Set(plcio.Addr{Byte: 0, Bit: 0}, true)
	in.Set(plcio.Addr{Byte: 1, Bit: 0}, true)
	conveyor := plcio.Addr{Byte: 0, Bit: 0}
	deadline := time.Now().Add(8 * time.Second)
	for !l.Scan(in).Get(conveyor) {
		if time.Now().After(deadline) {
			t.Fatalf("the conveyor should run: %+v %+v", l.Link(), s.Status())
		}
		time.Sleep(10 * time.Millisecond)
	}
	for step, _ := s.LinkProgram().Step(); step.Number != 42; step, _ = s.LinkProgram().Step() {
		if time.Now().After(deadline) {
			t.Fatalf("the program goes to step 42, which the link shows: %+v", step)
		}
		time.Sleep(10 * time.Millisecond)
	}
	l.Close()
	if st := s.Status(); st.State != "running" || st.Endpoint == "" {
		t.Errorf("closing the link leaves the PLC running: %+v", st)
	}
	if err := s.Force("IO.G1KF1_2", "FALSE"); err != nil {
		t.Fatal(err)
	}
	if st := s.Status(); len(st.Forced) != 1 {
		t.Errorf("the status lists what is forced: %+v", st)
	}
}

// A soft PLC that follows the station runs one cycle in each scan of the station's, whatever
// the wall clock does, and its timers with it: a timer of 1 s is done after 50 cycles of 20 ms.
// The server's scans run nothing then, and afterwards its time goes on from where it was.
func TestASoftPLCFollowsTheStation(t *testing.T) {
	p, err := Open(t.TempDir(), signals)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Write("PLC_PRG.st", `PROGRAM PLC_PRG
VAR wait : TON; currentStep : INT; END_VAR
wait(IN := TRUE, PT := T#1S);
IF wait.Q THEN currentStep := 42; END_IF
END_PROGRAM`); err != nil {
		t.Fatal(err)
	}
	prog, diags, _ := p.Build()
	if prog == nil {
		t.Fatal(diags)
	}
	s := NewSoft("test")
	if err := s.Download(prog, p.Meta.Step); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	l := s.LinkProgram()
	l.Follow(true)
	from := s.now()
	for range 49 {
		l.Scan(plcio.Image{})
		s.Scan(plcio.Image{})
	}
	if got := s.Status().Cycles; got != 49 {
		t.Errorf("the station scanned it 49 times, but it ran %d cycles", got)
	}
	if step, _ := l.Step(); step.Number == 42 {
		t.Error("the timer of 1 s is done before its time")
	}
	for range 4 {
		l.Scan(plcio.Image{})
	}
	if step, _ := l.Step(); step.Number != 42 {
		t.Errorf("the timer of 1 s is not done after 53 cycles of 20 ms: step %d", step.Number)
	}
	l.Follow(false)
	if took := s.now() - from; took < 1060*time.Millisecond || took > 1500*time.Millisecond {
		t.Errorf("53 cycles on, its time went on by %v", took)
	}
	s.Scan(plcio.Image{})
	if got := s.Status().Cycles; got != 54 {
		t.Errorf("let go, it runs on its own again: %d cycles", got)
	}
}

// An analogue channel is in the I/O list at its word, and a program reads its raw value by the
// name the station gives it, and drives an analogue output, in the same cycle.
func TestAProgramReadsAnAnalogueInput(t *testing.T) {
	analog := append(slices.Clone(signals),
		Signal{Name: "H1", Address: "AI0", At: "%IW8", Type: "INT", Description: "Height", Input: true},
		Signal{Name: "Y1", Address: "AQ0", At: "%QW8", Type: "INT", Description: "Speed"},
	)
	p, err := Open(t.TempDir(), analog)
	if err != nil {
		t.Fatal(err)
	}
	io, err := p.Read(IOFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"H1 AT %IW8 : INT;", "Y1 AT %QW8 : INT;", "partThere AT %IX0.0 : BOOL;"} {
		if !strings.Contains(io, want) {
			t.Errorf("the I/O list lacks %s:\n%s", want, io)
		}
	}
	if err := p.Write("PLC_PRG.st", "PROGRAM PLC_PRG\nY1 := H1 / 2;\nEND_PROGRAM"); err != nil {
		t.Fatal(err)
	}
	prog, diags, _ := p.Build()
	if prog == nil {
		t.Fatal(diags)
	}
	s := NewSoft("test")
	if err := s.Download(prog, p.Meta.Step); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	var in plcio.Image
	in.SetRaw(plcio.WordAddress(true, 8), 27648)
	out := s.Scan(in)
	if got := out.Raw(plcio.WordAddress(false, 8)); got != 13824 {
		t.Errorf("the output is %d", got)
	}
}

// Renaming a POU renames it in its file and in the task, but not in comments, and keeps it
// apart from names that only start the same; a copy is named as its file. A name that a file
// has already, in any case, or a word of the language, is refused.
func TestRenamingAPOURenamesItWhereItIsDeclared(t *testing.T) {
	p, err := Open(t.TempDir(), signals)
	if err != nil {
		t.Fatal(err)
	}
	src := "(* PLC_PRG runs the station *)\nPROGRAM PLC_PRG\nVAR\n\tplc_prgCount : INT;\nEND_VAR\nplc_prgCount := plc_prgCount + 1;\nEND_PROGRAM\n"
	if err := p.Write("PLC_PRG.st", src); err != nil {
		t.Fatal(err)
	}
	to, err := p.Rename("PLC_PRG.st", "Main")
	if err != nil || to != "Main.st" {
		t.Fatalf("rename: %q %v", to, err)
	}
	got, _ := p.Read("Main.st")
	if !strings.Contains(got, "PROGRAM Main\n") || !strings.Contains(got, "(* PLC_PRG runs the station *)") || !strings.Contains(got, "plc_prgCount := plc_prgCount + 1;") {
		t.Errorf("the renamed file:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(p.Dir, "PLC_PRG.st")); !os.IsNotExist(err) {
		t.Error("the old file is gone")
	}
	if !slices.Equal(p.Meta.Programs, []string{"Main"}) || p.Meta.Step != "Main.currentStep" {
		t.Errorf("the task follows: %+v", p.Meta)
	}
	if prog, diags, err := p.Build(); err != nil || prog == nil {
		t.Fatalf("it builds: %v %v", diags, err)
	}
	if to, err := p.Duplicate("Main.st", "Second"); err != nil || to != "Second.st" {
		t.Fatalf("duplicate: %q %v", to, err)
	}
	if got, _ := p.Read("Second.st"); !strings.Contains(got, "PROGRAM Second\n") {
		t.Errorf("the copy:\n%s", got)
	}
	for _, name := range []string{"second", "IF", "IO"} {
		if _, err := p.Duplicate("Main.st", name); err == nil {
			t.Errorf("%s is refused", name)
		}
	}
	if _, err := p.Add("main", "PROGRAM"); err == nil {
		t.Error("a new file takes no name another has, in any case")
	}
}
