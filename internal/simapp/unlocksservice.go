package simapp

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/toblu96/taktwin/internal/model"
)

// solutionOpenFile keeps the values the solution gives the items its exercise opens.
const solutionOpenFile = solutionDir + "open.json"

// UnlockItem is an item that the open project's exercise opens to students: what it is, the box
// of the wiring or the module it is on, its start as handed out, what it is now, and what the
// solution gives it where that differs from the start. Problem says why it cannot be found,
// such as a module taken off since it was opened.
type UnlockItem struct {
	Kind     string `json:"kind"`
	Ref      string `json:"ref"`
	Label    string `json:"label"`
	Where    string `json:"where"`
	Start    string `json:"start"`
	Now      string `json:"now"`
	Changed  bool   `json:"changed"`
	Solution string `json:"solution,omitempty"`
	Problem  string `json:"problem,omitempty"`
}

// UnlocksInfo is what the open project's exercise opens to students. Student says that only
// those items can change here. Wiring and Station say whether the wiring, or the station's
// settings, have items open, where students may edit. Folds says that the exercise sets the
// station up with changes of its own, which opening an item first writes into the station.
type UnlocksInfo struct {
	Items   []UnlockItem `json:"items"`
	Student bool         `json:"student"`
	Wiring  bool         `json:"wiring"`
	Station bool         `json:"station"`
	Folds   bool         `json:"folds"`
}

// projectExercise is the open project's exercise, under s.mu; nil for none.
func (s *Service) projectExercise() *model.ExerciseDef {
	id := s.proj.def.Base.Exercise
	if s.proj.dir() == "" || id == "" {
		return nil
	}
	ex, err := libraryOf(s.proj).Exercise(id)
	if err != nil {
		return nil
	}
	return ex
}

// studentOpen are the items that the open project's exercise opens, while a student works in
// it; nil for a teacher, on no exercise, or where it opens nothing.
func (s *Service) studentOpen() map[string]bool {
	if readSettings().Expert {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ex := s.projectExercise()
	if ex == nil || ex.Unlocks.Empty() {
		return nil
	}
	return openSet(ex.Unlocks)
}

// teacherOpen are the items that the open project's exercise opens, for a teacher, who can
// open more; false for a student or a project on no exercise.
func (s *Service) teacherOpen() (map[string]bool, bool) {
	if !readSettings().Expert {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ex := s.projectExercise()
	if ex == nil {
		return nil, false
	}
	return openSet(ex.Unlocks), true
}

// stationFiles are the open project's station and its original's, the original's nil without
// one, under s.mu.
func (s *Service) stationFiles() (now, start []byte, err error) {
	dir := s.proj.dir()
	if now, err = os.ReadFile(filepath.Join(dir, StationFile)); err != nil {
		return nil, nil, errors.New("the project has no station of its own")
	}
	start, err = os.ReadFile(filepath.Join(dir, filepath.FromSlash(originalDir+StationFile)))
	if err != nil {
		start = nil
	}
	return now, start, nil
}

// startValues are the values that a station handed out gives the items open: its original's,
// or its own without an original.
func startValues(lib *model.Library, now, start []byte, open map[string]bool) (map[string]string, error) {
	v, err := viewOf(lib, cmpOrBytes(start, now))
	if err != nil {
		return nil, err
	}
	return v.openValues(open), nil
}

func cmpOrBytes(a, b []byte) []byte {
	if a != nil {
		return a
	}
	return b
}

// Unlocks says what the open project's exercise opens to students, and how each item is
// now, as handed out and in the solution.
func (s *Service) Unlocks() (UnlocksInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.unlocks()
}

func (s *Service) unlocks() (UnlocksInfo, error) {
	ex := s.projectExercise()
	if ex == nil {
		return UnlocksInfo{}, errNoExercise
	}
	info := UnlocksInfo{Items: []UnlockItem{}, Student: !readSettings().Expert, Folds: ex.Changes != nil}
	open := openSet(ex.Unlocks)
	if len(open) == 0 {
		return info, nil
	}
	nowData, startData, err := s.stationFiles()
	if err != nil {
		return info, err
	}
	lib := libraryOf(s.proj)
	now, err := viewOf(lib, nowData)
	if err != nil {
		return info, err
	}
	start := now
	if startData != nil {
		if start, err = viewOf(lib, startData); err != nil {
			return info, err
		}
	}
	var solved *BuilderService
	if !info.Student {
		if values, ok := s.solutionOpen(); ok {
			if data, err := withOpen(lib, nowData, values, open); err == nil {
				solved, _ = viewOf(lib, data)
			}
		}
	}
	items, startItems := now.items(), start.items()
	facts, startFacts := now.facts(), start.facts()
	var solvedItems map[string]item
	var solvedFacts map[string]string
	if solved != nil {
		solvedItems, solvedFacts = solved.items(), solved.facts()
	}
	kinds := []string{OpenPin, OpenCable, OpenName, OpenSetting}
	keys := slices.SortedFunc(maps.Keys(open), func(a, b string) int {
		ka, _, _ := strings.Cut(a, ":")
		kb, _, _ := strings.Cut(b, ":")
		return cmp.Or(cmp.Compare(slices.Index(kinds, ka), slices.Index(kinds, kb)), strings.Compare(a, b))
	})
	for _, key := range keys {
		kind, ref, _ := strings.Cut(key, ":")
		it, ok := items[key]
		u := UnlockItem{Kind: kind, Ref: ref, Label: it.Label, Where: it.Where, Now: it.Shown, Start: startItems[key].Shown, Changed: facts[key] != startFacts[key]}
		if !ok {
			u.Label, u.Problem = ref, "The station no longer has it"
		}
		if solved != nil && solvedFacts[key] != startFacts[key] {
			u.Solution = solvedItems[key].Shown
		}
		switch kind {
		case OpenSetting:
			info.Station = true
		default:
			info.Wiring = true
		}
		info.Items = append(info.Items, u)
	}
	return info, nil
}

// SetOpen opens an item of the open project's exercise to students, or locks it again, by
// its kind and how the station names it. A teacher's exercise only; one that a collection
// has is made the project's own first, and one that sets the station up with changes has
// them folded into the station first.
func (s *Service) SetOpen(kind, ref string, open bool) (UnlocksInfo, error) {
	if err := expertOnly(); err != nil {
		return UnlocksInfo{}, err
	}
	if !slices.Contains([]string{OpenPin, OpenCable, OpenName, OpenSetting}, kind) || ref == "" {
		return UnlocksInfo{}, fmt.Errorf("%s %q is nothing an exercise can open", kind, ref)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := s.draft()
	if err != nil {
		return UnlocksInfo{}, err
	}
	switch {
	case !d.Own:
		return UnlocksInfo{}, errors.New("the exercise comes from a collection: make it your own first")
	case d.Exercise.Changes != nil && open:
		return UnlocksInfo{}, errors.New("the exercise sets the station up with changes of its own: write them into the station first")
	}
	set := openSet(d.Exercise.Unlocks)
	if open {
		set[itemKey(kind, ref)] = true
	} else {
		delete(set, itemKey(kind, ref))
	}
	ex := d.Exercise
	ex.Unlocks = unlocksOf(set)
	data, err := exerciseJSON(ex)
	if err != nil {
		return UnlocksInfo{}, err
	}
	if err := writeIfChanged(filepath.Join(s.proj.dir(), ExerciseFile), data); err != nil {
		return UnlocksInfo{}, err
	}
	// An item locked again is as the teacher has it now, in the original too.
	if err := s.followOriginal(ExerciseFile, StationFile); err != nil {
		return UnlocksInfo{}, err
	}
	return s.unlocks()
}

// MakeStart makes what an item of the open project's exercise is now its start, which students
// get handed out, by its kind and how the station names it; every item open for "".
func (s *Service) MakeStart(kind, ref string) (UnlocksInfo, error) {
	if err := expertOnly(); err != nil {
		return UnlocksInfo{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ex := s.projectExercise()
	if ex == nil {
		return UnlocksInfo{}, errNoExercise
	}
	nowData, startData, err := s.stationFiles()
	if err != nil {
		return UnlocksInfo{}, err
	}
	if startData == nil {
		return s.unlocks()
	}
	open := openSet(ex.Unlocks)
	if kind != "" {
		key := itemKey(kind, ref)
		if !open[key] {
			return UnlocksInfo{}, fmt.Errorf("%s is not open", ref)
		}
		open = map[string]bool{key: true}
	}
	lib := libraryOf(s.proj)
	now, err := viewOf(lib, nowData)
	if err != nil {
		return UnlocksInfo{}, err
	}
	data, err := withOpen(lib, startData, now.openValues(open), open)
	if err != nil {
		return UnlocksInfo{}, err
	}
	if err := writeIfChanged(filepath.Join(s.proj.dir(), filepath.FromSlash(originalDir+StationFile)), data); err != nil {
		return UnlocksInfo{}, err
	}
	return s.unlocks()
}

// originalStation is the station that the original of an exercise project takes from what the
// project has now, under s.mu: the same, but for the items the exercise opens, which keep
// their start. A station whose start can no longer be set, such as one without the module an
// item was on, goes in as it is.
func (s *Service) originalStation(now []byte) []byte {
	ex := s.projectExercise()
	if ex == nil || ex.Unlocks.Empty() {
		return now
	}
	start, err := os.ReadFile(filepath.Join(s.proj.dir(), filepath.FromSlash(originalDir+StationFile)))
	if err != nil {
		return now
	}
	open := openSet(ex.Unlocks)
	lib := libraryOf(s.proj)
	values, err := startValues(lib, now, start, open)
	if err != nil {
		return now
	}
	data, err := withOpen(lib, now, values, open)
	if err != nil {
		return now
	}
	return data
}

// putBackOpen gives the items that the open project's exercise opens their start again, and
// leaves the rest of its station as it is, under s.mu.
func (s *Service) putBackOpen() error {
	ex := s.projectExercise()
	if ex == nil || ex.Unlocks.Empty() {
		return errors.New("the exercise opens nothing of its station")
	}
	nowData, startData, err := s.stationFiles()
	if err != nil {
		return err
	}
	open, lib := openSet(ex.Unlocks), libraryOf(s.proj)
	values, err := startValues(lib, nowData, startData, open)
	if err != nil {
		return err
	}
	data, err := withOpen(lib, nowData, values, open)
	if err != nil {
		return err
	}
	return writeIfChanged(filepath.Join(s.proj.dir(), StationFile), data)
}

// solutionOpen are the values that the solution of the open project's exercise gives the
// items it opens, under s.mu.
func (s *Service) solutionOpen() (map[string]string, bool) {
	data, err := os.ReadFile(filepath.Join(s.proj.dir(), filepath.FromSlash(solutionOpenFile)))
	if err != nil {
		return nil, false
	}
	values := map[string]string{}
	if json.Unmarshal(data, &values) != nil {
		return nil, false
	}
	return values, true
}

// keepSolutionOpen keeps what the items of the open project's exercise are now as its
// solution's, beside its programs, under s.mu; nothing for an exercise that opens nothing.
func (s *Service) keepSolutionOpen() error {
	target := filepath.Join(s.proj.dir(), filepath.FromSlash(solutionOpenFile))
	ex := s.projectExercise()
	if ex == nil || ex.Unlocks.Empty() {
		if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	nowData, _, err := s.stationFiles()
	if err != nil {
		return err
	}
	v, err := viewOf(libraryOf(s.proj), nowData)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(v.openValues(openSet(ex.Unlocks)), "", "  ")
	if err != nil {
		return err
	}
	return writeIfChanged(target, append(data, '\n'))
}

// useSolutionOpen gives the items of the open project's exercise what its solution gives
// them, under s.mu, and says whether that changed the station.
func (s *Service) useSolutionOpen() (bool, error) {
	ex := s.projectExercise()
	values, ok := s.solutionOpen()
	if ex == nil || ex.Unlocks.Empty() || !ok {
		return false, nil
	}
	nowData, _, err := s.stationFiles()
	if err != nil {
		return false, err
	}
	data, err := withOpen(libraryOf(s.proj), nowData, values, openSet(ex.Unlocks))
	if err != nil {
		return false, err
	}
	if string(data) == string(nowData) {
		return false, nil
	}
	return true, writeIfChanged(filepath.Join(s.proj.dir(), StationFile), data)
}

// solvedStation is a project's files with its station as the solution has the items its
// exercise opens, for the solution's check.
func solvedStation(files map[string][]byte, def ProjectDef) (map[string][]byte, error) {
	raw, ok := files[solutionOpenFile]
	if !ok {
		return files, nil
	}
	lib := projectLibrary(mapReader(files), def)
	ex, err := lib.Exercise(def.Base.Exercise)
	if err != nil || ex.Unlocks.Empty() {
		return files, nil
	}
	values := map[string]string{}
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("%s: %w", solutionOpenFile, err)
	}
	data, err := withOpen(lib, files[StationFile], values, openSet(ex.Unlocks))
	if err != nil {
		return nil, fmt.Errorf("the solution's %w", err)
	}
	out := maps.Clone(files)
	out[StationFile] = data
	return out, nil
}

// FoldChanges writes how the open project's exercise sets its station up into the station,
// and takes it out of the exercise: settings, pins swapped, places and docks. So the wiring
// and the builder show the station as it runs, and items of it can be opened to students.
func (s *Service) FoldChanges() (UnlocksInfo, error) {
	if err := expertOnly(); err != nil {
		return UnlocksInfo{}, err
	}
	err := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()
		d, err := s.draft()
		if err != nil {
			return err
		}
		if !d.Own {
			return errors.New("the exercise comes from a collection: make it your own first")
		}
		ch := d.Exercise.Changes
		if ch == nil {
			return nil
		}
		nowData, _, err := s.stationFiles()
		if err != nil {
			return err
		}
		v, err := viewOf(libraryOf(s.proj), nowData)
		if err != nil {
			return err
		}
		for _, inst := range slices.Sorted(maps.Keys(ch.Params)) {
			for _, id := range slices.Sorted(maps.Keys(ch.Params[inst])) {
				raw, err := json.Marshal(ch.Params[inst][id])
				if err != nil {
					return err
				}
				if err := setParamIn(v.draft, inst, id, string(raw)); err != nil {
					return err
				}
			}
		}
		if err := v.refresh(); err != nil {
			return err
		}
		for _, p := range ch.Pins {
			if err := v.movePinIn(v.draft, p.Terminal, p.From, p.To); err != nil {
				return err
			}
			if err := v.followNames(v.draft); err != nil {
				return err
			}
			if err := v.refresh(); err != nil {
				return err
			}
		}
		if ch.Placing != nil {
			v.draft.Placing = ch.Placing
		}
		if ch.Docks != nil {
			v.draft.Docks = nil
			for _, dock := range ch.Docks {
				raw, err := json.Marshal(dock)
				if err != nil {
					return err
				}
				v.draft.Docks = append(v.draft.Docks, raw)
			}
		}
		if err := v.refresh(); err != nil {
			return err
		}
		station, err := v.draft.bytes()
		if err != nil {
			return err
		}
		ex := d.Exercise
		ex.Changes = nil
		exData, err := exerciseJSON(ex)
		if err != nil {
			return err
		}
		dir := s.proj.dir()
		if err := writeIfChanged(filepath.Join(dir, StationFile), station); err != nil {
			return err
		}
		if err := writeIfChanged(filepath.Join(dir, ExerciseFile), exData); err != nil {
			return err
		}
		return s.followOriginal(ExerciseFile, StationFile)
	}()
	if err != nil {
		return UnlocksInfo{}, err
	}
	if _, err := s.ReloadStation(); err != nil {
		return UnlocksInfo{}, err
	}
	return s.Unlocks()
}
