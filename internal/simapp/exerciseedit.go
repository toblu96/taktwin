package simapp

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/model"
)

// Writing an exercise in the app: a teacher, in expert mode, makes one from a station's
// project and writes its task, instructions, rules, conditions and steps in Exercise › Edit.
// What students cannot change of an exercise project (the exercise, its instructions and its
// station) the teacher can, and the project's original follows each such change, so that the
// project never warns its own author that it is not as handed out.

var (
	errNotExpert  = errors.New("writing exercises needs expert mode, which the settings switch on")
	errNoExercise = errors.New("the project is on no exercise")
)

// ExerciseDraft is the open project's exercise as Exercise › Edit writes it.
type ExerciseDraft struct {
	Exercise     model.ExerciseDef `json:"exercise"`
	Instructions string            `json:"instructions"`
	// Own says that the exercise is the project's own, with an id no collection has. One that a
	// collection has is made the project's own before it is changed, so that a teacher's check
	// never puts the collection's in its place.
	Own bool `json:"own"`
	// Collection says where an exercise that is not the project's own comes from, such as
	// "the collection Taktwin".
	Collection string `json:"collection,omitempty"`
	// Changes say how the exercise sets the station up, one line each, which only its file
	// changes.
	Changes []string `json:"changes"`
	// Problems are what in the exercise does not fit the station as it runs.
	Problems []exercise.Problem `json:"problems"`
}

// ExerciseName is a name an exercise can use, with what it is to people.
type ExerciseName struct {
	Name   string `json:"name"`
	Detail string `json:"detail,omitempty"`
}

// ExerciseNames are the names of the running station that an exercise's steps, rules and
// expressions can use, for pickers and completion.
type ExerciseNames struct {
	// Signals are the PLC's inputs and outputs as expressions name them, in.B1 and out.M1.
	Signals []ExerciseName `json:"signals"`
	// States are the station's states, such as gate1.solenoid.position.
	States []string `json:"states"`
	// Transports are where workpieces travel, for rules and count, at and loads.
	Transports []string `json:"transports"`
	// Places are the actions that put a workpiece in, and Controls the buttons and switches.
	Places   []ExerciseName `json:"places"`
	Controls []string       `json:"controls"`
	// Kinds are the workpieces of the station, and Families what they come in.
	Kinds    []ExerciseName `json:"kinds"`
	Families []string       `json:"families"`
}

// expertOnly refuses what only expert mode does.
func expertOnly() error {
	if !readSettings().Expert {
		return errNotExpert
	}
	return nil
}

// freeExerciseID makes an exercise id from a name that no exercise has, of the collections
// here or of the libraries given: the name in lower case with dashes, and a number added
// where that is taken.
func freeExerciseID(name string, libs ...*model.Library) string {
	base := cmpOr(slug(name), "exercise")
	taken := func(id string) bool {
		for _, lib := range libs {
			if slices.Contains(lib.Exercises(), id) {
				return true
			}
		}
		return false
	}
	id := base
	for n := 2; taken(id); n++ {
		id = fmt.Sprintf("%s-%d", base, n)
	}
	return id
}

// exerciseJSON is an exercise.json as the app writes it: in the newest format only where it
// opens parts of its station, so that older apps read the others.
func exerciseJSON(def model.ExerciseDef) ([]byte, error) {
	def.Format = def.Written()
	if def.Unlocks.Empty() {
		def.Unlocks = nil
	}
	if def.Steps == nil {
		def.Steps = []model.StepDef{}
	}
	data, err := json.MarshalIndent(def, "", "  ")
	return def.Keep(append(data, '\n')), err
}

// NewExercise makes a new project file from the open project, which is on no exercise, and
// opens it: the same station, PLCs, connections and programs, and an empty exercise of that
// name on its station, with an id of its own. The project it is made from stays as it is.
func (s *Service) NewExercise(name string) (model.Scene, error) {
	if err := expertOnly(); err != nil {
		return model.Scene{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return model.Scene{}, errors.New("an exercise needs a name")
	}
	s.mu.Lock()
	key, base := s.proj.key(), s.proj.def.Base
	s.mu.Unlock()
	switch {
	case key == "":
		return model.Scene{}, errNoProject
	case base.Exercise != "":
		return model.Scene{}, errors.New("the project is on an exercise already")
	}
	files, err := s.projectFiles(key)
	if err != nil {
		return model.Scene{}, err
	}
	def, err := parseProject(files[ProjectFile])
	if err != nil {
		return model.Scene{}, err
	}
	for f := range files {
		if strings.HasPrefix(f, originalDir) || f == ProjectFile {
			delete(files, f)
		}
	}
	id := freeExerciseID(name, Library(), s.library())
	def.Base.Exercise = id
	def.LastCheck, def.StoppedCheck, def.Original, def.ExerciseHash = nil, "", "", ""
	if files[ExerciseFile], err = exerciseJSON(model.ExerciseDef{ID: id, Name: name, Station: base.Station}); err != nil {
		return model.Scene{}, err
	}
	delete(files, InstructionsFile)
	file, err := newProjectFile(freeName(name), def, files)
	if err != nil {
		return model.Scene{}, err
	}
	// Opening it makes its original, with the hash of its exercise and station.
	return s.openNew(file)
}

// ExerciseDraft gives the open project's exercise to write.
func (s *Service) ExerciseDraft() (ExerciseDraft, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.draft()
}

// draft is the open project's exercise to write, under s.mu.
func (s *Service) draft() (ExerciseDraft, error) {
	p := s.proj
	id := p.def.Base.Exercise
	switch {
	case p.dir() == "":
		return ExerciseDraft{}, errNoProject
	case id == "":
		return ExerciseDraft{}, errNoExercise
	}
	lib := libraryOf(p)
	ex, err := lib.Exercise(id)
	if err != nil {
		return ExerciseDraft{}, err
	}
	d := ExerciseDraft{Exercise: *ex, Changes: describeChanges(ex.Changes), Problems: []exercise.Problem{}}
	if d.Exercise.Steps == nil {
		d.Exercise.Steps = []model.StepDef{}
	}
	d.Instructions = instructionsOf(p)
	d.Collection = s.exerciseCollection()
	d.Own = d.Collection == ""
	d.Problems = s.exerciseProblems(ex)
	return d, nil
}

// exerciseProblems lists what in an exercise does not fit the open project's station, under
// s.mu: in its conditions, rules and steps, and the items it opens to students that the
// station no longer has.
func (s *Service) exerciseProblems(ex *model.ExerciseDef) []exercise.Problem {
	out := []exercise.Problem{}
	if s.engine != nil {
		out = exercise.Problems(s.engine.Plan(), ex)
	}
	if !ex.Unlocks.Empty() {
		if info, err := s.unlocks(); err == nil {
			for _, it := range info.Items {
				if it.Problem != "" {
					out = append(out, exercise.Problem{Section: "unlocks", Path: itemKey(it.Kind, it.Ref), Text: fmt.Sprintf("%s: %s", it.Ref, it.Problem)})
				}
			}
		}
	}
	return out
}

// ExerciseProblems lists what does not fit the station in an exercise as it is being written,
// before it is saved: one that is not complete yet cannot be saved, and the rest of it still
// has its problems. Its items open to students are the saved exercise's.
func (s *Service) ExerciseProblems(def model.ExerciseDef) ([]exercise.Problem, error) {
	if err := expertOnly(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := s.draft()
	if err != nil {
		return nil, err
	}
	def.Unlocks = d.Exercise.Unlocks
	return s.exerciseProblems(&def), nil
}

// exerciseCollection says which collection has the open project's exercise, besides the
// project itself, by its name; "" for one that is the project's own. Under s.mu.
func (s *Service) exerciseCollection() string {
	p := s.proj
	file := path.Join("exercises", p.def.Base.Exercise, "exercise.json")
	others := libraryFrom(sources(), carried(dirReader(p.dir()), p.def))
	if _, err := others.ReadFile(file); err != nil {
		return ""
	}
	id := others.FileCollection(file)
	if id == "" {
		return "your own folder"
	}
	if c, ok := others.Collection(id); ok && c.Name != "" {
		return "the collection " + c.Name
	}
	return "the collection " + id
}

// instructionsOf are what a project's exercise asks for, in Markdown: its own instructions.md,
// or else the one beside the exercise in its collection; "" without.
func instructionsOf(p project) string {
	if data, err := os.ReadFile(filepath.Join(p.dir(), InstructionsFile)); err == nil {
		return string(data)
	}
	if b := p.def.Base; b.Exercise != "" {
		if data, err := libraryOf(p).ReadFile(path.Join("exercises", b.Exercise, InstructionsFile)); err == nil {
			return string(data)
		}
	}
	return ""
}

// SaveExercise writes the open project's exercise as Exercise › Edit has it, with its
// instructions, and gives it back with what does not fit the station. Its id, station,
// changes and what it opens to students stay as the file has them. An exercise that could not
// be read again is refused, and one that a collection has must first be made the project's
// own.
func (s *Service) SaveExercise(def model.ExerciseDef, instructions string) (ExerciseDraft, error) {
	if err := expertOnly(); err != nil {
		return ExerciseDraft{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := s.draft()
	if err != nil {
		return ExerciseDraft{}, err
	}
	if !d.Own {
		return ExerciseDraft{}, errors.New("the exercise comes from a collection: make it your own first")
	}
	def = def.ReadAs(d.Exercise)
	def.Format, def.ID, def.Station, def.Changes, def.Unlocks = d.Exercise.Format, d.Exercise.ID, d.Exercise.Station, d.Exercise.Changes, d.Exercise.Unlocks
	def.Name, def.Description = strings.TrimSpace(def.Name), strings.TrimSpace(def.Description)
	if len(def.Rules) == 0 {
		def.Rules = nil
	}
	if len(def.Conditions) == 0 {
		def.Conditions = nil
	}
	if def.Name == "" {
		return ExerciseDraft{}, errors.New("an exercise needs a name")
	}
	if err := def.Validate(); err != nil {
		return ExerciseDraft{}, err
	}
	data, err := exerciseJSON(def)
	if err != nil {
		return ExerciseDraft{}, err
	}
	dir := s.proj.dir()
	if err := writeIfChanged(filepath.Join(dir, ExerciseFile), data); err != nil {
		return ExerciseDraft{}, err
	}
	if strings.TrimSpace(instructions) == "" {
		err = os.Remove(filepath.Join(dir, InstructionsFile))
		if errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
	} else {
		err = writeIfChanged(filepath.Join(dir, InstructionsFile), []byte(instructions))
	}
	if err != nil {
		return ExerciseDraft{}, err
	}
	if err := s.followOriginal(ExerciseFile, InstructionsFile); err != nil {
		return ExerciseDraft{}, err
	}
	return s.draft()
}

// OwnExercise makes the open project's exercise, which a collection has, the project's own:
// it gets an id no exercise here has, made from its name, and the project keeps its own copy
// of it and its instructions. The collection's exercise stays as it is.
func (s *Service) OwnExercise() (ExerciseDraft, error) {
	if err := expertOnly(); err != nil {
		return ExerciseDraft{}, err
	}
	own, err := func() (bool, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		d, err := s.draft()
		if err != nil || d.Own {
			return d.Own, err
		}
		ex, dir := d.Exercise, s.proj.dir()
		ex.ID = freeExerciseID(ex.Name, Library(), libraryOf(s.proj))
		data, err := exerciseJSON(ex)
		if err != nil {
			return false, err
		}
		if err := writeIfChanged(filepath.Join(dir, ExerciseFile), data); err != nil {
			return false, err
		}
		if d.Instructions != "" {
			if err := writeIfChanged(filepath.Join(dir, InstructionsFile), []byte(d.Instructions)); err != nil {
				return false, err
			}
		}
		s.proj.def.Base.Exercise, s.proj.def.LastCheck, s.proj.def.StoppedCheck = ex.ID, nil, ""
		if err := s.saveProject(); err != nil {
			return false, err
		}
		return false, s.followOriginal(ExerciseFile, InstructionsFile)
	}()
	if err != nil || own {
		return s.ExerciseDraft()
	}
	if _, err := s.reload(true); err != nil {
		return ExerciseDraft{}, err
	}
	return s.ExerciseDraft()
}

// followOriginal makes the original of an exercise project follow what its teacher changed
// of what students cannot change, under s.mu: the files named, of the exercise, its
// instructions or its station, go into the original as the project has them now, or out of it
// where it no longer has them, and the hash of the exercise and its station is summed anew,
// in the project and its original, which also takes the project's exercise. A project on no
// exercise, or without an original, is left as it is.
func (s *Service) followOriginal(names ...string) error {
	dir, def := s.proj.dir(), s.proj.def
	if dir == "" || def.Base.Exercise == "" || def.Original == "" {
		return nil
	}
	origDir := filepath.Join(dir, filepath.FromSlash(originalDir))
	for _, name := range names {
		target := filepath.Join(origDir, filepath.FromSlash(name))
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err == nil && name == StationFile {
			// The items open to students keep their start.
			data = s.originalStation(data)
		}
		switch {
		case errors.Is(err, fs.ErrNotExist):
			if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		case err != nil:
			return err
		default:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := writeIfChanged(target, data); err != nil {
				return err
			}
		}
	}
	s.proj.def.ExerciseHash = exerciseHash(dirReader(dir), s.proj.def)
	orig, has, err := readOriginal(dir)
	if err != nil {
		return err
	}
	if has {
		orig.Base, orig.ExerciseHash = s.proj.def.Base, s.proj.def.ExerciseHash
		if err := writeProject(origDir, originalDef(orig)); err != nil {
			return err
		}
	}
	return s.saveProject()
}

// ExerciseNames gives the names of the running station that an exercise can use.
func (s *Service) ExerciseNames() (ExerciseNames, error) {
	s.mu.Lock()
	e := s.engine
	s.mu.Unlock()
	if e == nil {
		return ExerciseNames{}, errNoProject
	}
	plan := e.Plan()
	scene := plan.Scene
	out := ExerciseNames{Signals: []ExerciseName{}, States: slices.Clone(scene.States), Transports: []string{}, Places: []ExerciseName{}, Controls: []string{}, Kinds: []ExerciseName{}, Families: []string{}}
	for _, sig := range scene.PLC.Inputs {
		out.Signals = append(out.Signals, ExerciseName{Name: "in." + sig.Name, Detail: cmpOr(sig.Description, sig.Shown)})
	}
	for _, sig := range scene.PLC.Outputs {
		out.Signals = append(out.Signals, ExerciseName{Name: "out." + sig.Name, Detail: cmpOr(sig.Description, sig.Shown)})
	}
	if out.States == nil {
		out.States = []string{}
	}
	for _, seg := range plan.Segments {
		out.Transports = append(out.Transports, seg.Name)
	}
	for name, a := range plan.Actions {
		if a.Type == "placeWorkpiece" {
			out.Places = append(out.Places, ExerciseName{Name: name, Detail: a.Label})
		}
	}
	slices.SortFunc(out.Places, func(a, b ExerciseName) int { return strings.Compare(a.Name, b.Name) })
	for name := range plan.Controls {
		out.Controls = append(out.Controls, name)
	}
	slices.Sort(out.Controls)
	for _, k := range scene.Workpieces.Kinds {
		out.Kinds = append(out.Kinds, ExerciseName{Name: k.ID, Detail: k.Label})
		if k.Family != "" && !slices.Contains(out.Families, k.Family) {
			out.Families = append(out.Families, k.Family)
		}
	}
	return out, nil
}

// EvaluateExpressions works expressions out on the running station as it is now, with the
// conditions and rules of an exercise as it is being written, for whoever writes it to see
// what they come to.
func (s *Service) EvaluateExpressions(def model.ExerciseDef, exprs []string) ([]exercise.Value, error) {
	s.mu.Lock()
	e := s.engine
	s.mu.Unlock()
	if e == nil {
		return nil, errNoProject
	}
	return exercise.Evaluate(e, &def, exprs), nil
}
