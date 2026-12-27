package simapp

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/toblu96/taktwin/internal/version"
)

// SettingsService holds the app-wide settings, such as where the user's own stations are.
type SettingsService struct{}

// ServiceStartup creates the user folder, so that it is there to put stations into.
func (SettingsService) ServiceStartup(context.Context, application.ServiceOptions) error {
	if _, err := MakeUserFolder(); err != nil {
		log.Printf("cannot create the user folder: %v", err)
	}
	return nil
}

// ExpertMode says whether the app offers building stations and writing exercises, which a
// teacher switches on in the settings.
func (SettingsService) ExpertMode() bool { return readSettings().Expert }

// SetExpertMode switches expert mode on or off, kept between runs.
func (SettingsService) SetExpertMode(on bool) error {
	set := readSettings()
	set.Expert = on
	return writeSettings(set)
}

// MentorEvent tells every window whether the mentor was switched on or off in one of them.
const MentorEvent = "mentor:changed"

// Mentor says whether the app offers its mentor, which is on until it is switched off.
func (SettingsService) Mentor() bool {
	on := readSettings().Mentor
	return on == nil || *on
}

// SetMentor switches the mentor on or off in every window, kept between runs.
func (SettingsService) SetMentor(on bool) error {
	set := readSettings()
	set.Mentor = &on
	if err := writeSettings(set); err != nil {
		return err
	}
	if app := application.Get(); app != nil {
		app.Event.Emit(MentorEvent, on)
	}
	return nil
}

// StepRules says whether the mentor looks at step chains too when it looks a program over: that
// each step says what happens before it says when to go on, and has a name and a way on.
func (SettingsService) StepRules() bool {
	on := readSettings().StepRules
	return on == nil || *on
}

// SetStepRules switches the rules for step chains on or off, kept between runs.
func (SettingsService) SetStepRules(on bool) error {
	set := readSettings()
	set.StepRules = &on
	return writeSettings(set)
}

// The looks of the app. As the system does is how it starts, until another is chosen.
const (
	LookSystem = "system"
	LookDark   = "dark"
	LookLight  = "light"
)

// LookEvent tells every window the look that was chosen in one of them.
const LookEvent = "look:changed"

// Look is the chosen look: dark, light, or system for as the system does.
func (SettingsService) Look() string {
	if look := readSettings().Look; look == LookDark || look == LookLight {
		return look
	}
	return LookSystem
}

// SetLook changes the look in every window, kept between runs.
func (s SettingsService) SetLook(look string) error {
	if look != LookSystem && look != LookDark && look != LookLight {
		return fmt.Errorf("there is no look called %q", look)
	}
	set := readSettings()
	set.Look = look
	if err := writeSettings(set); err != nil {
		return err
	}
	if app := application.Get(); app != nil {
		app.Event.Emit(LookEvent, look)
		paintWindows(app)
	}
	return nil
}

// Details are what someone who helps wants to know, as text to copy: the app's version, the
// system, and the collections with their versions. It names no folder, whose path may hold a name.
func (SettingsService) Details() string {
	lines := []string{"Taktwin " + version.Version, "System: " + systemName()}
	if readSettings().Expert {
		lines = append(lines, "Expert mode: on")
	}
	lines = append(lines, "Collections:")
	for _, c := range (&LibraryService{}).Collections() {
		line := "- " + strings.TrimSpace(c.Name+" "+c.Version)
		switch {
		case c.Error != "":
			line += " (does not load)"
		case c.Shadowed:
			line += " (another one is used instead)"
		case c.Hidden:
			line += " (switched off)"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n") + "\n"
}

// systemName says which system the app runs on, such as macOS 27.3 (arm64).
func systemName() string {
	name := runtime.GOOS
	if app := application.Get(); app != nil {
		if info := app.Env.Info().OSInfo; info != nil {
			// Windows says what people call it, such as Windows 11 Pro, only as its branding.
			if name = cmpOr(info.Branding, info.Name); runtime.GOOS == "darwin" {
				name = "macOS"
			}
			name = strings.TrimSpace(name + " " + info.Version)
		}
	}
	return name + " (" + runtime.GOARCH + ")"
}

// UserFolder is where the app reads the user's own stations and packages from.
func (SettingsService) UserFolder() string { return UserFolder() }

// FolderInfo says where the user folder is, whether it is the default one, and whether the
// environment fixes it, so that it cannot be changed in the app.
type FolderInfo struct {
	Path    string `json:"path"`
	Default bool   `json:"default"`
	Fixed   bool   `json:"fixed"`
}

// Folder describes the user folder.
func (SettingsService) Folder() FolderInfo {
	return FolderInfo{Path: UserFolder(), Default: readSettings().UserFolder == "", Fixed: os.Getenv("TAKTWIN_HOME") != ""}
}

// SetUserFolder makes a folder the user folder, creating its stations folder in it, or goes
// back to the default one for an empty path. The stations already in the old one stay there.
func (s SettingsService) SetUserFolder(path string) (FolderInfo, error) {
	if os.Getenv("TAKTWIN_HOME") != "" {
		return s.Folder(), errors.New("TAKTWIN_HOME sets the folder, so it cannot be changed here")
	}
	if path != "" {
		if !filepath.IsAbs(path) {
			return s.Folder(), fmt.Errorf("%q is not a full path", path)
		}
		if err := os.MkdirAll(filepath.Join(path, "stations"), 0o755); err != nil {
			return s.Folder(), fmt.Errorf("cannot use %s: %w", path, err)
		}
	}
	set := readSettings()
	set.UserFolder = path
	if err := writeSettings(set); err != nil {
		return s.Folder(), err
	}
	return s.Folder(), nil
}

// ChooseUserFolder lets the user pick another user folder in the system's dialog. Cancelling
// it changes nothing.
func (s SettingsService) ChooseUserFolder() (FolderInfo, error) {
	path, err := pickUserFolder()
	if err != nil || path == "" {
		return s.Folder(), err
	}
	return s.SetUserFolder(path)
}

// OpenUserFolder shows the user folder in the system's file manager, creating it first.
func (SettingsService) OpenUserFolder() error {
	dir, err := MakeUserFolder()
	if err != nil {
		return err
	}
	return application.Get().Env.OpenFileManager(dir, false)
}
