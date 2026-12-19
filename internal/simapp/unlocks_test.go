package simapp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/internal/model"
)

// unlockedExercise makes an exercise on the pallet station that opens two input pins of the
// conveyor's I/O block, one spare and one with the end sensor, the name of that sensor, and the
// conveyor's speed, as a teacher does, and leaves expert mode off, as a student has it.
func unlockedExercise(t *testing.T) *Service {
	t.Helper()
	s, _ := newService(t)
	expertOn(t)
	if _, err := s.NewExercise("Wire the end sensor"); err != nil {
		t.Fatal(err)
	}
	for _, it := range [][2]string{
		{OpenPin, "conveyor/io.T.I2"}, {OpenPin, "conveyor/io.T.I5"},
		{OpenName, "conveyor/end.W.out"}, {OpenSetting, "conveyor.speed"},
	} {
		if _, err := s.SetOpen(it[0], it[1], true); err != nil {
			t.Fatal(err)
		}
	}
	studentOn(t)
	return s
}

func studentOn(t *testing.T) {
	t.Helper()
	if err := (SettingsService{}).SetExpertMode(false); err != nil {
		t.Fatal(err)
	}
}

// facts are the values of the items of the open project's station, as its file has them.
func stationFacts(t *testing.T, s *Service) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(s.proj.dir(), StationFile))
	if err != nil {
		t.Fatal(err)
	}
	v, err := viewOf(s.library(), data)
	if err != nil {
		t.Fatal(err)
	}
	return v.facts()
}

// A student changes only what the exercise opens: two open pins swap, the open name and
// setting change, and a locked pin, a swap with a locked pin, a locked name and setting, and
// adding a module are refused, saying what is locked. What they changed shows as such, and
// the project is still as handed out.
func TestAStudentChangesOnlyWhatIsOpen(t *testing.T) {
	s := unlockedExercise(t)
	b := NewBuilderService(s)
	st, err := b.Edit()
	if err != nil {
		t.Fatalf("a student cannot edit what the exercise opens: %v", err)
	}
	if st.Open == nil || !st.Open.Student || len(st.Open.Items) != 4 {
		t.Errorf("open: %+v", st.Open)
	}
	if _, err := b.MovePin("conveyor/io.T", "I2", "I5"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.MovePin("conveyor/io.T", "I0", "I6"); err == nil || !strings.Contains(err.Error(), "Pin I0 at T of I/O block, Pallet conveyor is locked") {
		t.Errorf("a locked pin: %v", err)
	}
	if _, err := b.MovePin("conveyor/io.T", "I5", "I6"); err == nil {
		t.Error("an open pin swapped with a locked one")
	}
	if _, err := b.SetSignal("", "%IX0.5", "B3_END"); err != nil {
		t.Fatalf("the open name, which went along with its sensor: %v", err)
	}
	if _, err := b.SetSignal("", "%IX0.0", "START"); err == nil || !strings.Contains(err.Error(), "locked") {
		t.Errorf("a locked name: %v", err)
	}
	if _, err := b.SetParam("conveyor", "speed", "150"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.SetParam("conveyor", "length", "3000"); err == nil || !strings.Contains(err.Error(), "Length of Pallet conveyor is locked") {
		t.Errorf("a locked setting: %v", err)
	}
	if _, err := b.Add("pallet-conveyor"); err == nil {
		t.Error("a student added a module")
	}
	b.Close()

	f := stationFacts(t, s)
	if !strings.Contains(f["pin:conveyor/io.T.I5"], "B3") || f["pin:conveyor/io.T.I2"] != "" || f["name:conveyor/end.W.out"] != "B3_END" || f["setting:conveyor.speed"] != "150" {
		t.Errorf("the station as the student made it: %v", f)
	}
	if s.Project().ExerciseChanged {
		t.Error("the open parts count as changed")
	}
	info, err := s.Unlocks()
	if err != nil {
		t.Fatal(err)
	}
	changed := 0
	for _, it := range info.Items {
		if it.Changed {
			changed++
		}
	}
	if !info.Student || !info.Wiring || !info.Station || len(info.Items) != 4 || changed != 4 {
		t.Errorf("unlocks: %+v", info)
	}
}

// A cable moves at an end that is open: with two sockets of the cabinet open, a student moves
// the conveyor's cable from one to the other, and the names of its signals go along. A socket
// that is locked takes no cable, a cable locked at both ends stays, and taking a cable off,
// which would leave the open name of its sensor behind, is refused.
func TestACableMovesAtItsOpenEnd(t *testing.T) {
	s := unlockedExercise(t)
	expertOn(t)
	for _, ref := range []string{"cabinet.X1", "cabinet.X7"} {
		if _, err := s.SetOpen(OpenCable, ref, true); err != nil {
			t.Fatal(err)
		}
	}
	studentOn(t)
	b := NewBuilderService(s)
	if _, err := b.Edit(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Plug("cabinet.X1", "cabinet.X8"); err == nil || !strings.Contains(err.Error(), "X8 of Control cabinet is locked") {
		t.Errorf("a cable plugged into a locked socket: %v", err)
	}
	if _, err := b.Unplug("conveyor.X1"); err == nil || !strings.Contains(err.Error(), "rather than taking it off") {
		t.Errorf("a cable taken off, which leaves the open name of its sensor behind: %v", err)
	}
	if _, err := b.Plug("cabinet.X1", "cabinet.X7"); err != nil {
		t.Fatalf("a cable moved from an open socket to another: %v", err)
	}
	if _, err := b.Plug("magazine.X1", "cabinet.X1"); err == nil {
		t.Error("a cable locked at both ends moved")
	}
	b.Close()
	if f := stationFacts(t, s); f["cable:conveyor.X1"] != "cabinet.X7" || f["cable:cabinet.X1"] != "" || f["name:conveyor/end.W.out"] == "" {
		t.Errorf("the cables as the student plugged them: %v", f)
	}
	if s.Project().ExerciseChanged {
		t.Error("a cable moved at its open ends counts as changed")
	}
}

// What students change of the open items does not count as changed, while a locked item
// changed in the file does, and putting the open items back gives them their start and keeps
// the rest.
func TestOpenPartsDoNotCountAsChanged(t *testing.T) {
	s := unlockedExercise(t)
	b := NewBuilderService(s)
	if _, err := b.Edit(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.SetParam("conveyor", "speed", "120"); err != nil {
		t.Fatal(err)
	}
	b.Close()
	if s.Project().ExerciseChanged {
		t.Error("an open setting counts as changed")
	}
	path := filepath.Join(s.proj.dir(), StationFile)
	data, _ := os.ReadFile(path)
	d := &draft{}
	if err := json.Unmarshal(data, d); err != nil {
		t.Fatal(err)
	}
	if err := setParamIn(d, "conveyor", "length", "3000"); err != nil {
		t.Fatal(err)
	}
	edited, _ := d.bytes()
	if err := os.WriteFile(path, edited, 0o644); err != nil {
		t.Fatal(err)
	}
	if !s.Project().ExerciseChanged {
		t.Error("a locked setting changed in the file does not count")
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PutBack(PartOpen, ""); err != nil {
		t.Fatal(err)
	}
	if f := stationFacts(t, s); f["setting:conveyor.speed"] != "" {
		t.Errorf("put back, the speed is %q", f["setting:conveyor.speed"])
	}
	if s.Project().ExerciseChanged {
		t.Error("put back, the project is not as handed out")
	}
}

// The check runs on the station as the student wired it: once the station loads again, the
// end sensor reaches the PLC at its new input.
func TestACheckRunsOnTheStudentsWiring(t *testing.T) {
	s := unlockedExercise(t)
	b := NewBuilderService(s)
	if _, err := b.Edit(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.MovePin("conveyor/io.T", "I2", "I5"); err != nil {
		t.Fatal(err)
	}
	b.Close()
	if _, err := s.ReloadStation(); err != nil {
		t.Fatal(err)
	}
	for _, sig := range s.engine.Plan().Scene.PLC.Inputs {
		if sig.Name == "B3" && sig.Address != "%IX0.5" {
			t.Errorf("B3 runs at %s", sig.Address)
		}
	}
}

// The teacher's changes to the open items are their solution's: the original keeps the start,
// what is handed out has it, and the solution's check runs with what the teacher kept. A
// locked item the teacher changes goes into the original and what is handed out.
func TestHandingOutGivesTheStart(t *testing.T) {
	s := unlockedExercise(t)
	expertOn(t)
	b := NewBuilderService(s)
	st, err := b.Edit()
	if err != nil {
		t.Fatal(err)
	}
	if st.Open == nil || !st.Open.Teacher {
		t.Errorf("the teacher's open state: %+v", st.Open)
	}
	if _, err := b.MovePin("conveyor/io.T", "I2", "I5"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.SetParam("conveyor", "length", "4000"); err != nil {
		t.Fatal(err)
	}
	b.Close()
	if s.Project().ExerciseChanged {
		t.Error("the teacher's own station is not as handed out")
	}
	orig, _ := os.ReadFile(filepath.Join(s.proj.dir(), filepath.FromSlash(originalDir+StationFile)))
	v, err := viewOf(s.library(), orig)
	if err != nil {
		t.Fatal(err)
	}
	if f := v.facts(); !strings.Contains(f["pin:conveyor/io.T.I2"], "B3") || f["setting:conveyor.length"] != "4000" {
		t.Errorf("the original: %v", f)
	}
	info, err := s.Unlocks()
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range info.Items {
		if it.Ref == "conveyor/io.T.I5" && (!it.Changed || it.Start != "spare" || !strings.Contains(it.Now, "B3")) {
			t.Errorf("the teacher's own wiring: %+v", it)
		}
	}

	// Kept as the solution, the open items go with the programs.
	program := filepath.Join(s.proj.dir(), "programs", "cabinet", "Main.st")
	if err := os.MkdirAll(filepath.Dir(program), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(program, []byte("PROGRAM Main\nEND_PROGRAM\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.KeepSolution(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PutBack(PartOpen, ""); err != nil {
		t.Fatal(err)
	}
	files, err := readTree(s.proj.dir())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := programSources(files, solutionDir)["open.json"]; ok {
		t.Error("the open items count as a program")
	}
	solved, err := solvedStation(files, s.proj.def)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := viewOf(s.library(), solved[StationFile]); err != nil || !strings.Contains(v.facts()["pin:conveyor/io.T.I5"], "B3") {
		t.Errorf("the solution's station: %v", err)
	}
	if _, err := s.UseSolution(); err != nil {
		t.Fatal(err)
	}
	if f := stationFacts(t, s); !strings.Contains(f["pin:conveyor/io.T.I5"], "B3") {
		t.Errorf("using the solution leaves the wiring at the start: %v", f)
	}

	to := filepath.Join(t.TempDir(), "Handed out"+ProjectExtension)
	if err := handOut(files, to, false); err != nil {
		t.Fatal(err)
	}
	pf, err := readProjectFile(to)
	if err != nil {
		t.Fatal(err)
	}
	out := pf.all()
	v, err = viewOf(s.library(), out[StationFile])
	if err != nil {
		t.Fatal(err)
	}
	if f := v.facts(); !strings.Contains(f["pin:conveyor/io.T.I2"], "B3") || f["setting:conveyor.length"] != "4000" {
		t.Errorf("handed out: %v", f)
	}
}

// An exercise that opens nothing is written in the format before, with the hash it always had,
// so that older apps read it and files handed out before stay as handed out; one that opens
// something is written in the newest format.
func TestAnExerciseWithoutUnlocksKeepsItsFormatAndHash(t *testing.T) {
	s, _ := newService(t)
	expertOn(t)
	if _, err := s.NewExercise("Plain"); err != nil {
		t.Fatal(err)
	}
	format := func() int {
		var ex model.ExerciseDef
		data, _ := os.ReadFile(filepath.Join(s.proj.dir(), ExerciseFile))
		if err := json.Unmarshal(data, &ex); err != nil {
			t.Fatal(err)
		}
		return ex.Format
	}
	if f := format(); f != model.OpenExerciseFormat {
		t.Errorf("an exercise that opens nothing is format %d", f)
	}
	ex, _ := os.ReadFile(filepath.Join(s.proj.dir(), ExerciseFile))
	station, _ := os.ReadFile(filepath.Join(s.proj.dir(), StationFile))
	if got, want := exerciseHash(dirReader(s.proj.dir()), s.proj.def), filesHash(map[string][]byte{ExerciseFile: ex, StationFile: station}); got != want {
		t.Error("the hash of an exercise that opens nothing changed")
	}
	if _, err := s.SetOpen(OpenPin, "conveyor/io.T.I5", true); err != nil {
		t.Fatal(err)
	}
	if f := format(); f != model.ExerciseFormat {
		t.Errorf("an exercise that opens a pin is format %d", f)
	}
	if _, err := s.SetOpen(OpenPin, "conveyor/io.T.I5", false); err != nil {
		t.Fatal(err)
	}
	if f := format(); f != model.OpenExerciseFormat {
		t.Errorf("an exercise that opens nothing again is format %d", f)
	}
}

// How an exercise of a collection sets its station up is written into the station, with the
// same result, before it opens anything.
func TestChangesFoldIntoTheStation(t *testing.T) {
	s, _ := newService(t)
	expertOn(t)
	if _, err := s.NewProject("Reject", Base{Station: "assembly-cell", Exercise: "reject-parts"}); err != nil {
		t.Fatal(err)
	}
	before := s.engine.Plan().Scene
	if _, err := s.OwnExercise(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetOpen(OpenSetting, "inspect.code", true); err == nil {
		t.Error("an item was opened before the changes were folded in")
	}
	info, err := s.FoldChanges()
	if err != nil {
		t.Fatal(err)
	}
	if info.Folds {
		t.Error("the exercise still has changes")
	}
	if f := stationFacts(t, s); f["setting:inspect.code"] != "7" {
		t.Errorf("the station's code: %q", f["setting:inspect.code"])
	}
	after := s.engine.Plan().Scene
	if len(after.Instances) != len(before.Instances) || s.Project().ExerciseChanged {
		t.Error("the station is not the same with the changes folded in")
	}
	if _, err := s.SetOpen(OpenSetting, "inspect.code", true); err != nil {
		t.Fatal(err)
	}
}

// An item opened on a module that the teacher then takes off shows as a problem, and does not
// keep anything from being written.
func TestAnOpenItemTheStationNoLongerHasIsAProblem(t *testing.T) {
	s, _ := newService(t)
	expertOn(t)
	if _, err := s.NewExercise("Cartons"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetOpen(OpenSetting, "cartons.speed", true); err != nil {
		t.Fatal(err)
	}
	b := NewBuilderService(s)
	if _, err := b.Edit(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Remove("cartons"); err != nil {
		t.Fatal(err)
	}
	b.Close()
	info, err := s.Unlocks()
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Items) != 1 || info.Items[0].Problem == "" {
		t.Errorf("unlocks: %+v", info.Items)
	}
}

// A solution edited in place keeps the open items of the station as they are when asked, and
// its programs stay as they are.
func TestTheSolutionKeepsTheOpenItemsWhenAsked(t *testing.T) {
	s := unlockedExercise(t)
	expertOn(t)
	if _, err := s.KeepSolutionOpen(); err == nil {
		t.Error("open items kept with no solution to keep them in")
	}
	program := filepath.Join(s.proj.dir(), "programs", "cabinet", "Main.st")
	if err := os.MkdirAll(filepath.Dir(program), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(program, []byte("PROGRAM Main\nEND_PROGRAM\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.KeepSolution(); err != nil {
		t.Fatal(err)
	}
	solved := filepath.Join(s.proj.dir(), "solution", "cabinet", "Main.st")
	if err := os.WriteFile(solved, []byte("PROGRAM Main\n(* solved *)\nEND_PROGRAM\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := NewBuilderService(s)
	if _, err := b.Edit(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.MovePin("conveyor/io.T", "I2", "I5"); err != nil {
		t.Fatal(err)
	}
	b.Close()
	if _, err := s.KeepSolutionOpen(); err != nil {
		t.Fatal(err)
	}
	files, err := readTree(s.proj.dir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(files["solution/cabinet/Main.st"]), "solved") {
		t.Error("keeping the open items changed the solution's programs")
	}
	station, err := solvedStation(files, s.proj.def)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := viewOf(s.library(), station[StationFile]); err != nil || !strings.Contains(v.facts()["pin:conveyor/io.T.I5"], "B3") {
		t.Errorf("the solution's station: %v", err)
	}
}
