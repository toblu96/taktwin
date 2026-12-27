package simapp

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// UserFolder is where people keep their own stations, outside the app: a stations folder in
// the same layout as the catalog, and station packages next to it. It is the folder chosen
// in the settings, or else a Taktwin folder in the documents folder the system names, which
// on Windows may be in OneDrive and on Linux has the language of the desktop. TAKTWIN_HOME
// overrides both.
func UserFolder() string {
	if dir := os.Getenv("TAKTWIN_HOME"); dir != "" {
		return dir
	}
	if dir := readSettings().UserFolder; dir != "" {
		return dir
	}
	return DefaultUserFolder()
}

// DefaultUserFolder is the user folder when none is chosen.
func DefaultUserFolder() string {
	return filepath.Join(application.Path(application.PathDocuments), "Taktwin")
}

// settings are what the app remembers between runs, in its folder of the system's config
// folder.
type settings struct {
	// UserFolder is the user folder chosen in the settings, or empty for the default one.
	UserFolder string `json:"userFolder,omitempty"`
	// Hidden are the collections, by id, that the library leaves out.
	Hidden []string `json:"hiddenCollections,omitempty"`
	// CheckUpdates says whether the app looks for an update when it starts; on when unset.
	CheckUpdates *bool `json:"checkUpdates,omitempty"`
	// Expert says whether the app offers what a teacher needs: building stations and writing
	// exercises. It only shows more; it secures nothing.
	Expert bool `json:"expertMode,omitempty"`
	// Mentor says whether the app offers its mentor, which helps when a station does not run as
	// it should; on when unset.
	Mentor *bool `json:"mentor,omitempty"`
	// StepRules says whether the mentor looks at step chains too when it looks a program over,
	// which it does unless it is switched off.
	StepRules *bool `json:"stepRules,omitempty"`
	// Look is how the app looks: LookDark or LookLight, or empty for as the system does.
	Look string `json:"look,omitempty"`
	// Recent are the project files opened, the latest first, for the projects page to list
	// those outside the user folder's projects too.
	Recent []recentProject `json:"recentProjects,omitempty"`
}

// settingsFile is where the settings are kept. TAKTWIN_CONFIG overrides its folder.
func settingsFile() string { return filepath.Join(configDir(), "settings.json") }

func readSettings() settings {
	var s settings
	if data, err := os.ReadFile(settingsFile()); err == nil {
		_ = json.Unmarshal(data, &s)
	}
	return s
}

func writeSettings(s settings) error {
	path := settingsFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// MakeUserFolder creates the user folder with its stations and collections folders, so that
// there is a place to put files into.
func MakeUserFolder() (string, error) {
	dir := UserFolder()
	for _, sub := range []string{"stations", CollectionsFolder} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			return dir, err
		}
	}
	return dir, nil
}
