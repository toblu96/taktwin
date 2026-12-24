package simapp

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// legs renames the base plate's setting feet to legs in a version of lab, in the module and
// in lab's stations, as a newer version may rename a setting.
func legs(files map[string][]byte) {
	word := regexp.MustCompile(`\bfeet\b`)
	for name, data := range files {
		switch {
		case name == "accessories/base-plate/module.json":
			files[name] = word.ReplaceAll(data, []byte("legs"))
		case strings.HasPrefix(name, "stations/"):
			files[name] = []byte(strings.ReplaceAll(string(data), `"feet":`, `"legs":`))
		}
	}
}

// A collection is installed only when everything in it loads here, so that one made for a
// newer app, or broken, does not replace a version that works. One that says it needs a newer
// app is refused for that.
func TestACollectionThatDoesNotLoadIsNotInstalled(t *testing.T) {
	newService(t)
	if _, err := InstallCollection(labCollection(t, "1.0.0")); err != nil {
		t.Fatal(err)
	}
	broken := labCollectionWith(t, "1.1.0", func(files map[string][]byte) {
		p := "stations/pallet-loading/station.json"
		files[p] = []byte(strings.Replace(string(files[p]), `"module": "base-plate"`, `"module": "nowhere"`, 1))
	})
	_, err := InstallCollection(broken)
	if err == nil || !strings.Contains(err.Error(), "Lab does not load here, so it is not installed: station pallet-loading") {
		t.Errorf("a broken collection: %v", err)
	}
	newer := labCollectionWith(t, "2.0.0", func(files map[string][]byte) {
		files["collection.json"] = []byte(`{"id":"lab","name":"Lab","version":"2.0.0","app":"99.0.0","later":true}`)
	})
	if _, err := InstallCollection(newer); err == nil || !strings.Contains(err.Error(), "Lab needs Taktwin 99.0.0 or newer") {
		t.Errorf("a collection for a newer app: %v", err)
	}
	if got := installed()["lab"].Installed; got != "1.0.0" {
		t.Errorf("installed is %s, want 1.0.0 kept", got)
	}
}

// An update whose station does not load leaves the project as it was, still on its version
// and still offered the update, as its own station keeps a setting the newer version renamed.
func TestAFailedUpdateIsOfferedAgain(t *testing.T) {
	s, _ := newService(t)
	if _, err := InstallCollection(labCollection(t, "1.0.0")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NewProject("Lab", Base{Station: "pallet-loading"}); err != nil {
		t.Fatal(err)
	}
	b := NewBuilderService(s)
	t.Cleanup(b.Close)
	if _, err := b.Edit(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.SetStation("Mine", ""); err != nil {
		t.Fatal(err)
	}
	b.Close()
	if _, err := InstallCollection(labCollectionWith(t, "1.1.0", legs)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateCollections(); err == nil || !strings.Contains(err.Error(), "feet") {
		t.Fatalf("the update should fail on the renamed setting: %v", err)
	}
	if p := s.Project(); len(p.Updates) != 1 || p.Updates[0].Version != "1.0.0" || p.Updates[0].Installed != "1.1.0" {
		t.Errorf("updates after it failed: %+v", p.Updates)
	}
	if s.Scene().Name != "Mine" {
		t.Errorf("the station is %s", s.Scene().Name)
	}
	s.SaveProject()
	if got := carriedIn(t, s.Project().Path); got["lab"] != "1.0.0" {
		t.Errorf("carried: %v", got)
	}
}

// An update to a version with files of a newer format says so, as an older app that opens
// the project now will not open it after the update. One of the same formats does not.
func TestAnUpdateSaysWhenOlderAppsCanNoLongerOpenTheProject(t *testing.T) {
	s, _ := newService(t)
	older := regexp.MustCompile(`"format":\s*[34]\b`)
	if _, err := InstallCollection(labCollectionWith(t, "1.0.0", func(files map[string][]byte) {
		for name, data := range files {
			if strings.HasPrefix(name, "modules/") || strings.HasPrefix(name, "accessories/") || strings.HasPrefix(name, "parts/") || strings.HasPrefix(name, "workpieces/") {
				files[name] = older.ReplaceAll(data, []byte(`"format": 2`))
			}
		}
	})); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NewProject("Lab", Base{Station: "pallet-loading"}); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallCollection(labCollection(t, "1.1.0")); err != nil {
		t.Fatal(err)
	}
	if p := s.Project(); len(p.Updates) != 1 || !p.Updates[0].Raises {
		t.Errorf("an update to newer formats: %+v", p.Updates)
	}
	if _, err := s.UpdateCollections(); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallCollection(labCollection(t, "1.2.0")); err != nil {
		t.Fatal(err)
	}
	if p := s.Project(); len(p.Updates) != 1 || p.Updates[0].Raises {
		t.Errorf("an update of the same formats: %+v", p.Updates)
	}
}

// A project that carries a collection for a newer app does not open, and says which app it
// needs.
func TestAProjectForANewerAppSaysWhichItNeeds(t *testing.T) {
	s, _ := newService(t)
	if _, err := InstallCollection(labCollection(t, "1.0.0")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NewProject("Lab", Base{Station: "pallet-loading"}); err != nil {
		t.Fatal(err)
	}
	file := s.Project().Path
	s.SaveProject()
	s.CloseProject()
	files := map[string][]byte{}
	for name, data := range zipFiles(t, file) {
		files[name] = []byte(data)
	}
	newer, err := os.ReadFile(labCollectionWith(t, "2.0.0", func(files map[string][]byte) {
		files["collection.json"] = []byte(`{"id":"lab","name":"Lab","version":"2.0.0","app":"99.0.0"}`)
	}))
	if err != nil {
		t.Fatal(err)
	}
	files[collectionsDir+"lab.taktwin"] = newer
	if err := writeZipOver(file, files); err != nil {
		t.Fatal(err)
	}
	if _, err := s.OpenProjectFile(file, OpenOptions{}); err == nil || !strings.Contains(err.Error(), "Lab needs Taktwin 99.0.0 or newer") {
		t.Errorf("got %v", err)
	}
}
