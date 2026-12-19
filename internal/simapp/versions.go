package simapp

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// The programs of an exercise come in two versions, which its author works on side by side:
// the start, the project's programs, which students get and change, and the solution, which
// stays with the author and shows that the exercise can be done. Outside an exercise, and for
// students, a PLC has one program, the start.
const (
	VersionStart    = "start"
	VersionSolution = "solution"
)

var errNoSolutionHere = errors.New("only an exercise has a solution, and only in expert mode")

// versionFolder is the folder of the open project that holds a version of its programs, under
// s.mu: programs/ for the start, "" for it, and solution/ for the solution, which only an
// expert has, and only on an exercise.
func (s *Service) versionFolder(version string) (string, error) {
	switch version {
	case "", VersionStart:
		return strings.TrimSuffix(programsDir, "/"), nil
	case VersionSolution:
		if err := expertOnly(); err != nil || s.proj.def.Base.Exercise == "" {
			return "", errNoSolutionHere
		}
		return strings.TrimSuffix(solutionDir, "/"), nil
	}
	return "", errors.New("a program is the start or the solution")
}

// versions says whether the open project's programs have two versions, under s.mu: an
// exercise, in expert mode.
func (s *Service) versions() bool {
	return s.proj.def.Base.Exercise != "" && expertOnly() == nil
}

// otherVersion is the start for the solution, and the solution for the start.
func otherVersion(version string) string {
	if version == VersionSolution {
		return VersionStart
	}
	return VersionSolution
}

// hasVersion says whether a version of the programs of a PLC has any file yet, under s.mu,
// without making it as opening it would.
func (s *Service) hasVersion(version, id string) bool {
	folder, err := s.versionFolder(version)
	if err != nil {
		return false
	}
	entries, err := os.ReadDir(filepath.Join(s.proj.dir(), folder, id))
	return err == nil && len(entries) > 0
}

// seedSolution makes the solution of a PLC from its start the first time it is opened, under
// s.mu, so that its author goes on from the program they have: a copy of the start's files,
// which the project then keeps as the exercise's solution. A solution it has stays as it is.
func (s *Service) seedSolution(id string) error {
	dir := s.proj.dir()
	files, err := readTree(dir)
	if err != nil {
		return err
	}
	if len(under(programSources(files, solutionDir), id+"/")) > 0 {
		return nil
	}
	start := under(programSources(files, programsDir), id+"/")
	for name, data := range start {
		target := filepath.Join(dir, filepath.FromSlash(solutionDir+id+"/"+name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
	}
	if s.proj.def.Solution != nil {
		return nil
	}
	s.proj.def.Solution = &SolutionResult{}
	if err := s.keepSolutionOpen(); err != nil {
		return err
	}
	return s.saveProject()
}

// softVersions says which version of its programs each soft PLC has loaded, by the key of its
// project and its PLC, as softPLCs keeps them.
var softVersions sync.Map

func softKey(key, id string) string { return key + "\x00" + id }

// loadedVersion is the version of the programs a soft PLC was last loaded with: the start
// unless the solution was.
func loadedVersion(key, id string) string {
	if v, ok := softVersions.Load(softKey(key, id)); ok {
		return v.(string)
	}
	return VersionStart
}

func setLoadedVersion(key, id, version string) {
	if version == "" {
		version = VersionStart
	}
	softVersions.Store(softKey(key, id), version)
}
