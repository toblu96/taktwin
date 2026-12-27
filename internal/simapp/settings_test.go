package simapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/internal/version"
)

// The user folder can be moved to another folder, which then holds a stations folder, and
// back to the default one; the settings keep it between runs.
func TestChangingTheUserFolder(t *testing.T) {
	t.Setenv("TAKTWIN_HOME", "")
	os.Unsetenv("TAKTWIN_HOME")
	t.Setenv("TAKTWIN_CONFIG", t.TempDir())
	var s SettingsService
	if info := s.Folder(); !info.Default || info.Fixed {
		t.Fatalf("it starts at the default folder: %+v", info)
	}
	if _, err := s.SetUserFolder("relative/path"); err == nil {
		t.Error("a folder must be given in full")
	}
	dir := filepath.Join(t.TempDir(), "My stations")
	info, err := s.SetUserFolder(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info.Path != dir || info.Default || UserFolder() != dir {
		t.Errorf("the folder is the chosen one: %+v", info)
	}
	if st, err := os.Stat(filepath.Join(dir, "stations")); err != nil || !st.IsDir() {
		t.Errorf("it has a stations folder: %v", err)
	}
	if readSettings().UserFolder != dir {
		t.Error("the settings keep it")
	}
	if info, err := s.SetUserFolder(""); err != nil || !info.Default || info.Path != DefaultUserFolder() {
		t.Errorf("an empty path goes back to the default: %+v %v", info, err)
	}
	t.Setenv("TAKTWIN_HOME", t.TempDir())
	if _, err := s.SetUserFolder(dir); err == nil || !s.Folder().Fixed {
		t.Error("TAKTWIN_HOME fixes the folder")
	}
}

// The app looks as the system does until a look is chosen, which the settings keep. A look there is
// not, as in settings changed by hand, counts as none.
func TestTheLookIsKeptBetweenRuns(t *testing.T) {
	t.Setenv("TAKTWIN_CONFIG", t.TempDir())
	var s SettingsService
	if got := s.Look(); got != LookSystem {
		t.Fatalf("it starts as %q", got)
	}
	for _, look := range []string{LookLight, LookDark, LookSystem} {
		if err := s.SetLook(look); err != nil || s.Look() != look {
			t.Errorf("%s: %v, and it is %q", look, err, s.Look())
		}
	}
	if err := s.SetLook("blue"); err == nil || s.Look() != LookSystem {
		t.Errorf("a look there is not was taken: %q", s.Look())
	}
	if err := writeSettings(settings{Look: "blue"}); err != nil || s.Look() != LookSystem {
		t.Errorf("an unknown look in the file gives %q", s.Look())
	}
}

// Expert mode is off until it is switched on, and the settings keep it between runs.
func TestExpertModeIsKeptBetweenRuns(t *testing.T) {
	t.Setenv("TAKTWIN_CONFIG", t.TempDir())
	var s SettingsService
	if s.ExpertMode() {
		t.Fatal("it starts off")
	}
	if err := s.SetExpertMode(true); err != nil {
		t.Fatal(err)
	}
	if !s.ExpertMode() || !readSettings().Expert {
		t.Error("the settings keep it on")
	}
	if err := s.SetExpertMode(false); err != nil || s.ExpertMode() {
		t.Errorf("it switches off again: %v", err)
	}
}

// The mentor is there until it is switched off, and the settings keep that between runs.
func TestTheMentorIsOnUntilItIsSwitchedOff(t *testing.T) {
	t.Setenv("TAKTWIN_CONFIG", t.TempDir())
	var s SettingsService
	if !s.Mentor() {
		t.Fatal("it starts on")
	}
	for _, on := range []bool{false, true} {
		if err := s.SetMentor(on); err != nil || s.Mentor() != on {
			t.Errorf("switched to %v, it is %v: %v", on, s.Mentor(), err)
		}
	}
}

// So are the rules for step chains, on their own.
func TestTheRulesForStepChainsAreOnUntilSwitchedOff(t *testing.T) {
	t.Setenv("TAKTWIN_CONFIG", t.TempDir())
	var s SettingsService
	if !s.StepRules() {
		t.Fatal("they start on")
	}
	if err := s.SetStepRules(false); err != nil || s.StepRules() || !s.Mentor() {
		t.Errorf("switched off, they are %v and the mentor %v: %v", s.StepRules(), s.Mentor(), err)
	}
}

// The details to copy name the app, the system and the collections, and never a folder, as its
// path may hold a person's name.
func TestTheDetailsNameNoFolder(t *testing.T) {
	t.Setenv("TAKTWIN_CONFIG", t.TempDir())
	home := t.TempDir()
	t.Setenv("TAKTWIN_HOME", home)
	got := SettingsService{}.Details()
	for _, want := range []string{"Taktwin " + version.Version, "System: ", "Collections:\n- "} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing in:\n%s", want, got)
		}
	}
	if strings.Contains(got, home) || strings.Contains(got, "/") {
		t.Errorf("the details name a folder:\n%s", got)
	}
}
