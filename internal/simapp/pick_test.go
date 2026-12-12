package simapp

import "testing"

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
