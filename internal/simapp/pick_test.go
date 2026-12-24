package simapp

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// In server mode the page is asked for a file and its answer is given back, once: an answer to
// something asked before is ignored, and asking anew cancels what was never answered.
func TestThePageIsAskedForAFile(t *testing.T) {
	var p picks
	if got := p.ask(FilePick{Title: "Open a project"}, func(f FilePick) {
		p.picked(f.ID-1, "/stale")
		p.picked(f.ID, "/a.taktwin-project")
		p.picked(f.ID, "/again")
	}); got != "/a.taktwin-project" {
		t.Errorf("picked %q", got)
	}

	shown, left := make(chan bool), make(chan string)
	go func() { left <- p.ask(FilePick{}, func(FilePick) { close(shown) }) }()
	<-shown
	if got := p.ask(FilePick{}, func(f FilePick) { p.picked(f.ID, "") }); got != "" {
		t.Errorf("cancelled gives %q", got)
	}
	if got := <-left; got != "" {
		t.Errorf("one never answered gives %q", got)
	}
}

// Closing the system's dialog without a choice is no mistake: Windows says so with an error, which
// is taken for no path, as on a Mac. Any other error stays one, and so does what was chosen.
func TestClosingAFileDialogIsNoError(t *testing.T) {
	if path, err := chosen("", errors.New("cancelled by user")); path != "" || err != nil {
		t.Errorf("cancelled: %q %v", path, err)
	}
	if _, err := chosen("", errors.New("access is denied")); err == nil {
		t.Error("another error is lost")
	}
	if path, err := chosen("/a", nil); path != "/a" || err != nil {
		t.Errorf("chosen: %q %v", path, err)
	}
}

// The text that a closed dialog is told by is Wails' own, so a newer Wails that words it another
// way fails here rather than in front of people.
func TestWailsStillSaysCancelledTheSameWay(t *testing.T) {
	dir, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/wailsapp/wails/v3").Output()
	if err != nil {
		t.Skip("no Go modules here")
	}
	src, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(dir)), "internal", "go-common-file-dialog", "cfd", "errors.go"))
	if err != nil || !strings.Contains(string(src), `"`+cancelled+`"`) {
		t.Errorf("Wails says something other than %q: %v", cancelled, err)
	}
}
