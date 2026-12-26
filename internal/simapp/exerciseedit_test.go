package simapp

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/internal/model"
)

// expertOn switches expert mode on for a test.
func expertOn(t *testing.T) {
	t.Helper()
	if err := (SettingsService{}).SetExpertMode(true); err != nil {
		t.Fatal(err)
	}
}

// A new exercise is a project file of its own, copied from the station's project it is made
// in: the same station, settings and programs, an empty exercise with an id no exercise has,
// and an original with the hash of the exercise and its station. The station's project stays.
func TestANewExerciseIsACopyOfTheStationsProject(t *testing.T) {
	s, _ := newService(t)
	if _, err := s.NewExercise("Load a pallet"); err == nil {
		t.Fatal("a new exercise was made without expert mode")
	}
	expertOn(t)
	station := s.Project()
	program := filepath.Join(s.proj.dir(), "programs", "cabinet", "Marker.st")
	if err := os.MkdirAll(filepath.Dir(program), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(program, []byte("(* the teacher's *)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stationJSON, err := os.ReadFile(filepath.Join(s.proj.dir(), StationFile))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.NewExercise("Load a pallet"); err != nil {
		t.Fatal(err)
	}
	p := s.Project()
	if p.Path == station.Path || p.Name != "Load a pallet" || p.Station != "pallet-loading" {
		t.Fatalf("the new exercise's project: %+v", p)
	}
	// The reference collection has an exercise load-a-pallet already.
	if p.Exercise != "load-a-pallet-2" || p.ExerciseName != "Load a pallet" || p.ExerciseChanged || p.Problem != "" {
		t.Errorf("its exercise: %+v", p)
	}
	if got, _ := os.ReadFile(filepath.Join(s.proj.dir(), StationFile)); !bytes.Equal(got, stationJSON) {
		t.Error("the station is not the one it was made from")
	}
	if _, err := os.Stat(filepath.Join(s.proj.dir(), "programs", "cabinet", "Marker.st")); err != nil {
		t.Error("the programs were not taken along")
	}
	if s.proj.def.Original == "" || s.proj.def.ExerciseHash == "" {
		t.Errorf("project: %+v", s.proj.def)
	}
	d, err := s.ExerciseDraft()
	if err != nil {
		t.Fatal(err)
	}
	if !d.Own || d.Exercise.Station != "pallet-loading" || len(d.Exercise.Steps) != 0 || d.Instructions != "" || len(d.Problems) != 0 {
		t.Errorf("draft: %+v", d)
	}
	if got := s.Exercises(); len(got) == 0 || !strings.HasPrefix(got[0].ID, "load-a-pallet") {
		t.Errorf("exercises: %+v", got)
	}
	if _, err := s.NewExercise("Again"); err == nil {
		t.Error("an exercise was made from an exercise's project")
	}
	if _, err := os.Stat(station.Path); err != nil {
		t.Error("the station's project is gone")
	}
}

// An exercise for a test goes without the mentor: the project says so as soon as it is saved, and
// what else the exercise has stays.
func TestAnExerciseCanGoWithoutTheMentor(t *testing.T) {
	s, _ := newService(t)
	expertOn(t)
	if _, err := s.NewExercise("A test"); err != nil {
		t.Fatal(err)
	}
	d, err := s.ExerciseDraft()
	if err != nil || s.Project().NoMentor {
		t.Fatalf("it starts with the mentor: %+v %v", s.Project(), err)
	}
	for _, off := range []bool{true, false} {
		d.Exercise.NoMentor = off
		if d, err = s.SaveExercise(d.Exercise, "Load it."); err != nil {
			t.Fatal(err)
		}
		if s.Project().NoMentor != off || d.Exercise.NoMentor != off || d.Instructions != "Load it." {
			t.Errorf("without the mentor is %v: %+v, %+v", off, s.Project(), d)
		}
	}
}

// What a teacher writes of an exercise, or builds of its station, its original follows, so that
// the project never says that it is not as handed out, and putting everything back keeps it.
// A student, without expert mode, cannot change either.
func TestTheOriginalFollowsTheTeachersEdits(t *testing.T) {
	s, _ := newService(t)
	expertOn(t)
	if _, err := s.NewExercise("Sort"); err != nil {
		t.Fatal(err)
	}
	d, err := s.ExerciseDraft()
	if err != nil {
		t.Fatal(err)
	}
	ex := d.Exercise
	ex.Description = "Put a pallet on."
	ex.Rules = []model.RuleDef{{Kind: "pallet", EndsOn: "conveyor.surface"}}
	ex.Steps = []model.StepDef{{Place: "conveyor.put", Kind: "pallet"}, {Line: "It is on", Until: `count("conveyor.surface") == 1 && rules()`, Within: 2}}
	if d, err = s.SaveExercise(ex, "# Sort\n\nPut a pallet on.\n"); err != nil {
		t.Fatal(err)
	}
	if d.Exercise.Description != "Put a pallet on." || len(d.Exercise.Steps) != 2 || len(d.Problems) != 0 {
		t.Errorf("saved: %+v", d)
	}
	if s.Project().ExerciseChanged {
		t.Error("the teacher's own exercise is not as handed out")
	}
	if got := s.Instructions(); !strings.Contains(got, "Put a pallet on.") {
		t.Errorf("instructions: %q", got)
	}

	b := NewBuilderService(s)
	if _, err := b.Edit(); err != nil {
		t.Fatalf("the teacher cannot build on the exercise's station: %v", err)
	}
	if _, err := b.SetStation("Pallets", "Built for the exercise."); err != nil {
		t.Fatal(err)
	}
	b.Close()
	if s.Project().ExerciseChanged {
		t.Error("the teacher's own station is not as handed out")
	}
	if _, err := s.PutBack(PartEverything, ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.ExerciseDraft(); got.Exercise.Description != "Put a pallet on." || s.Project().ExerciseChanged {
		t.Errorf("put back, the exercise is %+v", got.Exercise)
	}
	if data, _ := os.ReadFile(filepath.Join(s.proj.dir(), StationFile)); !strings.Contains(string(data), "Built for the exercise.") {
		t.Error("put back, the station lost the teacher's change")
	}

	if err := (SettingsService{}).SetExpertMode(false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveExercise(ex, ""); err == nil {
		t.Error("a student changed the exercise")
	}
	if _, err := NewBuilderService(s).Edit(); err == nil {
		t.Error("a student builds on the exercise's station")
	}
}

// An exercise that could not be read again is refused as it is written, and the file stays
// as it was: one without a name, or with a rule that says neither where a workpiece ends nor
// where it waits. One that does not fit the station is kept, with its problems.
func TestAnExerciseThatWouldNotLoadIsRefused(t *testing.T) {
	s, _ := newService(t)
	expertOn(t)
	if _, err := s.NewExercise("Sort"); err != nil {
		t.Fatal(err)
	}
	d, _ := s.ExerciseDraft()
	before, _ := os.ReadFile(filepath.Join(s.proj.dir(), ExerciseFile))
	bad := d.Exercise
	bad.Rules = []model.RuleDef{{Kind: "pallet"}}
	if _, err := s.SaveExercise(bad, ""); err == nil || !strings.Contains(err.Error(), "ends or where it waits") {
		t.Errorf("a rule without a place: %v", err)
	}
	nameless := d.Exercise
	nameless.Name = " "
	if _, err := s.SaveExercise(nameless, ""); err == nil {
		t.Error("an exercise without a name was kept")
	}
	if after, _ := os.ReadFile(filepath.Join(s.proj.dir(), ExerciseFile)); !bytes.Equal(before, after) {
		t.Error("a refused exercise was written")
	}
	odd := d.Exercise
	odd.Steps = []model.StepDef{{Press: "console.go"}}
	got, err := s.SaveExercise(odd, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Problems) != 1 || got.Problems[0].Path != "1" || !strings.Contains(got.Problems[0].Text, "console.go") {
		t.Errorf("problems: %+v", got.Problems)
	}
	// Its id, station and changes stay as the file has them.
	odd.ID, odd.Station = "other", "other"
	if got, _ := s.SaveExercise(odd, ""); got.Exercise.ID != d.Exercise.ID || got.Exercise.Station != "pallet-loading" {
		t.Errorf("saved as: %+v", got.Exercise)
	}
}

// An exercise of a collection is made the project's own before a teacher changes it: it gets
// an id of its own, keeps its instructions, and the collection's stays as it was.
func TestMakingAnExerciseYourOwnGivesItANewID(t *testing.T) {
	s, _ := newService(t)
	expertOn(t)
	if _, err := s.NewProject("", Base{Exercise: "load-a-pallet"}); err != nil {
		t.Fatal(err)
	}
	d, err := s.ExerciseDraft()
	if err != nil {
		t.Fatal(err)
	}
	if d.Own || d.Collection == "" {
		t.Fatalf("a collection's exercise is the project's own: %+v", d)
	}
	if _, err := s.SaveExercise(d.Exercise, d.Instructions); err == nil {
		t.Error("a collection's exercise was changed")
	}
	own, err := s.OwnExercise()
	if err != nil {
		t.Fatal(err)
	}
	if !own.Own || own.Exercise.ID != "load-a-pallet-2" || own.Exercise.Name != d.Exercise.Name || own.Instructions != d.Instructions || len(own.Exercise.Steps) != len(d.Exercise.Steps) {
		t.Errorf("made its own: %+v", own)
	}
	if p := s.Project(); p.Exercise != "load-a-pallet-2" || p.ExerciseChanged || p.Problem != "" {
		t.Errorf("project: %+v", p)
	}
	if got := s.Exercises(); len(got) == 0 || !got[0].Open {
		t.Errorf("it is not there to check: %+v", got)
	}
	if ex, err := Library().Exercise("load-a-pallet"); err != nil || ex.Name != d.Exercise.Name {
		t.Errorf("the collection's: %+v, %v", ex, err)
	}
	if _, err := s.SaveExercise(own.Exercise, "Changed."); err != nil {
		t.Error(err)
	}
}

// The names of the running station that an exercise can use are offered to pick from, and an
// expression is worked out on it with the exercise's conditions as they are being written.
func TestAnExerciseIsWrittenWithTheStationsNames(t *testing.T) {
	s, _ := newService(t)
	names, err := s.ExerciseNames()
	if err != nil {
		t.Fatal(err)
	}
	has := func(list []ExerciseName, name string) bool {
		for _, n := range list {
			if n.Name == name {
				return true
			}
		}
		return false
	}
	if !has(names.Places, "conveyor.put") || has(names.Places, "conveyor.takeAway") || !has(names.Kinds, "pallet") || len(names.Signals) == 0 {
		t.Errorf("names: %+v", names)
	}
	if !strings.HasPrefix(names.Signals[0].Name, "in.") || len(names.Controls) == 0 || len(names.Transports) == 0 || len(names.Families) == 0 {
		t.Errorf("names: %+v", names)
	}
	got, err := s.EvaluateExpressions(model.ExerciseDef{Conditions: map[string]string{"two": "1 + 1"}}, []string{"two * 2", "nothing"})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Value != 4 || got[1].Error == "" {
		t.Errorf("values: %+v", got)
	}
}

// An exercise that sets the station up with docks of its own becomes the project's own as it
// is: its widgets are written without the values they do not give, and read back.
func TestAnExerciseWithItsOwnDocksCanBeMadeYourOwn(t *testing.T) {
	s, _ := newService(t)
	expertOn(t)
	if _, err := s.NewProject("", Base{Exercise: "sort-parcels-by-rules"}); err != nil {
		t.Fatal(err)
	}
	own, err := s.OwnExercise()
	if err != nil {
		t.Fatal(err)
	}
	if !own.Own || own.Exercise.Changes == nil || len(own.Exercise.Changes.Docks) != 1 || len(own.Exercise.Rules) != 4 {
		t.Fatalf("made its own: %+v", own.Exercise)
	}
	if p := s.Project(); p.Problem != "" {
		t.Errorf("project: %+v", p)
	}
}

// An exercise being written has its problems before it is saved: a step that is not complete
// yet leaves the rest to be looked at, so that rules no step uses are still said to be unused.
func TestAnExerciseNotCompleteYetStillHasItsProblems(t *testing.T) {
	s, _ := sorting(t)
	d, err := s.ExerciseDraft()
	if err != nil {
		t.Fatal(err)
	}
	def := d.Exercise
	def.Rules = []model.RuleDef{{Kind: "parcel-b", EndsOn: "chuteB.rollers"}}
	def.Steps = []model.StepDef{{Line: "Not written yet", Until: ""}, {Line: "A name the station lacks", Until: "in.NOPE", Within: 1}}
	got, err := s.ExerciseProblems(def)
	if err != nil {
		t.Fatal(err)
	}
	var unused, unknown bool
	for _, p := range got {
		unused = unused || p.Section == "rules" && p.Path == "1" && strings.Contains(p.Text, "no step uses the rules")
		unknown = unknown || p.Section == "steps" && p.Path == "2"
		if p.Section == "steps" && p.Path == "1" {
			t.Errorf("the step not written yet has a problem of the station's: %+v", p)
		}
	}
	if !unused || !unknown {
		t.Errorf("the problems of an exercise not complete yet: %+v", got)
	}
}
