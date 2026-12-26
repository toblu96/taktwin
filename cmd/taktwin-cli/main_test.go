package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/catalog"
)

// folder is a collection with the marking laser as its own module, changed by replace.
func folder(t *testing.T, replace ...string) string {
	t.Helper()
	data, err := fs.ReadFile(catalog.Reference, "modules/marking-laser/module.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	at := filepath.Join(dir, "modules", "my-laser")
	if err := os.MkdirAll(at, 0o755); err != nil {
		t.Fatal(err)
	}
	text := strings.NewReplacer(append(replace, `"id": "marking-laser"`, `"id": "my-laser"`)...).Replace(string(data))
	if err := os.WriteFile(filepath.Join(at, "module.json"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "collection.json"), []byte(`{"id": "mine", "name": "Mine", "version": "0.1.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestValidateRunsTheHelpOfModules shows that a collection of modules alone is checked too: its
// examples are run, and one that does not work fails the check and says why.
func TestValidateRunsTheHelpOfModules(t *testing.T) {
	var out strings.Builder
	if err := validate(&out, folder(t), nil); err != nil {
		t.Fatalf("%v\n%s", err, &out)
	}
	if !strings.Contains(out.String(), "ok    my-laser") || !strings.Contains(out.String(), "1 module loads") {
		t.Errorf("it says\n%s", &out)
	}
	out.Reset()
	err := validate(&out, folder(t, `"until": { "done": true }`, `"until": { "done": true, "present": false }`), nil)
	if err == nil || !strings.Contains(out.String(), "help  my-laser: The example “Mark a housing” does not work.") {
		t.Errorf("a broken example gives %v and\n%s", err, &out)
	}
}

// TestValidateSaysWhichModuleDoesNotLoad shows that a module that cannot be read fails the
// check, and that a folder with nothing to check does too.
func TestValidateSaysWhichModuleDoesNotLoad(t *testing.T) {
	var out strings.Builder
	if err := validate(&out, folder(t, `"format": 4`, `"format": 99`), nil); err == nil || !strings.Contains(out.String(), "error my-laser") {
		t.Errorf("a module of a newer format gives %v and\n%s", err, &out)
	}
	if err := validate(&out, t.TempDir(), nil); err == nil {
		t.Error("an empty folder passes")
	}
}

// TestValidateNamesUnknownFields shows that a field nothing reads, such as a misspelt one, fails
// the check with its file and where it is in it, though the module loads.
func TestValidateNamesUnknownFields(t *testing.T) {
	var out strings.Builder
	err := validate(&out, folder(t, `"format": 4`, `"format": 4, "descripton": "A laser"`), nil)
	if err == nil || !strings.Contains(out.String(), "ok    1 module loads") || !strings.Contains(out.String(), "field modules/my-laser/module.json: Taktwin does not know descripton\n") {
		t.Errorf("it gives %v and\n%s", err, &out)
	}
}
