package simapp

import (
	"strings"

	"github.com/toblu96/taktwin/internal/plcprog"
	"github.com/toblu96/taktwin/internal/review"
)

// ReviewResult is what looking a program over found, the most useful first. OK is false while the
// program has a mistake it cannot be read for.
type ReviewResult struct {
	OK       bool             `json:"ok"`
	Findings []review.Finding `json:"findings"`
}

// Review looks a PLC's program over, with the files being typed as they are now, by name, and says
// what would make it easier to read and to change. It changes nothing, and says nothing of whether
// the program is right.
func (p *ProgramService) Review(plc, version string, texts map[string]string) (ReviewResult, error) {
	proj, _, _, _, err := p.project(plc, version)
	if err != nil {
		return ReviewResult{}, err
	}
	return lookOver(proj, texts, SettingsService{}.StepRules())
}

func lookOver(proj *plcprog.Project, texts map[string]string, steps bool) (ReviewResult, error) {
	files, err := proj.Files()
	if err != nil {
		return ReviewResult{}, err
	}
	in := review.Program{Files: map[string]string{}, Called: proj.Meta.Programs, Steps: steps}
	if _, name, ok := strings.Cut(proj.Meta.Step, "."); ok {
		in.Read = []string{name}
	}
	for _, f := range files {
		text, typed := texts[f.Name]
		if !typed {
			if text, err = proj.Read(f.Name); err != nil {
				return ReviewResult{}, err
			}
		}
		in.Files[f.Name] = text
		if !f.ReadOnly {
			in.Own = append(in.Own, f.Name)
		}
	}
	found, ok := review.Look(in)
	return ReviewResult{OK: ok, Findings: found}, nil
}
