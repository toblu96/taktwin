package simapp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/toblu96/taktwin/internal/plcprog"
)

// A program is looked over as it is being typed, with the station's names for its outputs, and the
// settings can leave out the rules for step chains. What the app makes itself, such as the I/O
// list, is not looked over.
func TestAProgramIsLookedOver(t *testing.T) {
	s, _ := newService(t)
	if _, err := s.NewProject("Review", Base{Station: "practice-stand"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(softPLCs.Close)
	p := NewProgramService(s)
	rules := func(src string) (out []string) {
		t.Helper()
		texts := map[string]string{}
		if src != "" {
			texts["PLC_PRG.st"] = src
		}
		r, err := p.Review("", "", texts)
		if err != nil {
			t.Fatal(err)
		}
		if !r.OK {
			return []string{"broken"}
		}
		for _, f := range r.Findings {
			out = append(out, f.Rule)
		}
		return out
	}
	src := "PROGRAM PLC_PRG\nVAR\n\tcurrentStep : INT;\n\tleft : INT;\nEND_VAR\n\nCASE currentStep OF\n\t0: (* wait *)\n\t\tIF cartonAtStart THEN\n\t\t\tcurrentStep := 10;\n\t\tEND_IF\n\t\tbeltRun := FALSE;\n\n\t10: (* run *)\n\t\tbeltRun := TRUE;\n\t\tIF cartonAtEnd THEN\n\t\t\tcurrentStep := 0;\n\t\tEND_IF\nEND_CASE\nEND_PROGRAM\n"
	if got := rules(src); len(got) != 2 || got[0] != "order" || got[1] != "unused" {
		t.Errorf("it finds %q", got)
	}
	if err := (SettingsService{}).SetStepRules(false); err != nil {
		t.Fatal(err)
	}
	if got := rules(src); len(got) != 1 || got[0] != "unused" {
		t.Errorf("without the rules for step chains, it finds %q", got)
	}
	if got := rules(src + "IF"); len(got) != 1 || got[0] != "broken" {
		t.Errorf("with a mistake, it finds %q", got)
	}
	_ = (SettingsService{}).SetStepRules(true)
	if got := rules(""); len(got) != 1 || got[0] != "stays" {
		t.Errorf("a new program: %q", got)
	}
}

// The programs that come with the app are examples of what the review asks for, so it has nothing
// to say about them.
func TestTheExampleProgramsPassTheReview(t *testing.T) {
	root := filepath.Join("..", "..", "catalog", "reference", "programs")
	stations, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, station := range stations {
		plcs, err := os.ReadDir(filepath.Join(root, station.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for _, plc := range plcs {
			// A copy, as opening a program writes files of its own beside it.
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS(filepath.Join(root, station.Name(), plc.Name()))); err != nil {
				t.Fatal(err)
			}
			proj, err := plcprog.Open(dir, nil)
			if err != nil {
				t.Fatal(err)
			}
			r, err := lookOver(proj, nil, true)
			if err != nil || !r.OK {
				t.Fatalf("%s: it cannot be read: %v", station.Name(), err)
			}
			for _, f := range r.Findings {
				t.Errorf("%s: %s: %v", station.Name(), f.Title, f.Places)
			}
		}
	}
}
