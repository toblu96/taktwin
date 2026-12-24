package simapp

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/toblu96/taktwin/internal/model"
)

// Picking a file or a folder is the system's: its dialog reaches network drives and the user's
// own places, and on a Mac it is also what lets the app open what was picked. Wails' server
// mode has no such dialog, so there the page asks for a path, which lets everything that picks
// a file be tried in a browser.

// FilePickEvent asks the page for a file or folder, with a FilePick, in server mode.
const FilePickEvent = "file:pick"

// FilePick is a file or folder to ask for: one to open, one to write with Save, or a Folder.
type FilePick struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Save   bool   `json:"save,omitempty"`
	Folder bool   `json:"folder,omitempty"`
	// Path is what is offered: the folder there is now, or the file to write.
	Path string `json:"path"`
	// kind is what the files are called, and extension theirs.
	kind, extension string
}

var errNoWindow = errors.New("no window to choose a file in")

func pickProject() (string, error) {
	return pick(FilePick{Title: "Open a project", kind: "Taktwin project", extension: ProjectExtension})
}

func pickCollection() (string, error) {
	return pick(FilePick{Title: "Import a collection", kind: "Taktwin collection", extension: model.PackageExtension})
}

func pickUserFolder() (string, error) {
	return pick(FilePick{Title: "Folder for your stations", Folder: true, Path: UserFolder()})
}

// pickNewProject asks for a project file to write, offering a name.
func pickNewProject(title, name string) (string, error) {
	return pick(FilePick{Title: title, Save: true, Path: name + ProjectExtension, kind: "Taktwin project", extension: ProjectExtension})
}

// cancelled is what Wails says on Windows when a dialog is closed without a choice, for which a
// Mac just gives no path. The error itself is in a package of Wails' own, so only its text can be
// told.
const cancelled = "cancelled by user"

// chosen is what the system's dialog gave: closing it without a choice is no path, and no error.
func chosen(path string, err error) (string, error) {
	if err != nil && strings.Contains(err.Error(), cancelled) {
		return "", nil
	}
	return path, err
}

// pick asks for a file or folder and gives its path, "" if cancelled.
func pick(p FilePick) (string, error) {
	app := application.Get()
	if app == nil {
		return "", errNoWindow
	}
	if pageAsks {
		if p.Save {
			p.Path = filepath.Join(projectsDir(), p.Path)
		}
		return pagePicks.ask(p, func(p FilePick) { app.Event.Emit(FilePickEvent, p) }), nil
	}
	if p.Save {
		return chosen(app.Dialog.SaveFile().SetMessage(p.Title).SetFilename(p.Path).
			AddFilter(p.kind, "*"+p.extension).PromptForSingleSelection())
	}
	d := app.Dialog.OpenFile().SetTitle(p.Title)
	if p.Folder {
		return chosen(d.CanChooseDirectories(true).CanChooseFiles(false).CanCreateDirectories(true).SetDirectory(p.Path).PromptForSingleSelection())
	}
	return chosen(d.AddFilter(p.kind, "*"+p.extension).CanChooseFiles(true).PromptForSingleSelection())
}

// picks are what the page was asked for in server mode, one at a time.
type picks struct {
	mu     sync.Mutex
	last   int
	answer chan string
}

var pagePicks picks

// ask asks the page with show and waits for its answer. One asked before and not answered, as
// when the page was loaded again, counts as cancelled.
func (p *picks) ask(f FilePick, show func(FilePick)) string {
	p.mu.Lock()
	p.settle("")
	p.last++
	f.ID = p.last
	answer := make(chan string, 1)
	p.answer = answer
	p.mu.Unlock()
	show(f)
	return <-answer
}

// settle answers what is asked, if anything, under p.mu.
func (p *picks) settle(path string) {
	if p.answer != nil {
		p.answer <- path
		p.answer = nil
	}
}

func (p *picks) picked(id int, path string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if id == p.last {
		p.settle(path)
	}
}

// PickedFile answers a FilePickEvent with the path given, or "" when it was cancelled.
func (s *Service) PickedFile(id int, path string) { pagePicks.picked(id, path) }
