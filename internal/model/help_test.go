package model

import (
	"encoding/json"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
)

// TestAMistakeInTheHelpCostsOnlyWhatItIsIn shows that a module's help is read piece by piece: a
// table, a note or an example that is wrong is left out with the reason, and the others stay.
func TestAMistakeInTheHelpCostsOnlyWhatItIsIn(t *testing.T) {
	var h HelpDef
	err := json.Unmarshal([]byte(`{
		"tables": [
			{"title": "Good", "signals": ["a"], "rows": {"1": "on"}},
			{"title": "Bad", "signals": "a", "rows": {"1": "on"}},
			{"signals": ["a"], "row": {}}
		],
		"notes": ["Good.", 5],
		"examples": [
			{"name": "Good", "steps": [{"say": "Go", "place": {"on": "belt", "kind": "red"}, "set": {"a": true}, "until": {"b": false}, "for": 0.5}]},
			{"name": "Bad", "steps": [{"set": {"a": 1}}]}
		],
		"exmaples": []
	}`), &h)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Tables) != 1 || h.Tables[0].Title != "Good" || !slices.Equal(h.Notes, []string{"Good."}) || len(h.Examples) != 1 {
		t.Errorf("read %+v", h)
	}
	if s := h.Examples[0].Steps[0]; s.Say != "Go" || s.Place.On != "belt" || !s.Set["a"] || s.Until["b"] || s.For != 0.5 {
		t.Errorf("the step is %+v", s)
	}
	var titles []string
	for _, p := range h.Problems() {
		titles = append(titles, p.Title)
		if p.Text == "" || !strings.HasSuffix(p.Text, ".") || strings.Contains(p.Text, "json") || strings.Contains(p.Text, "Go ") {
			t.Errorf("%s: %q does not read as a sentence", p.Title, p.Text)
		}
	}
	want := []string{"The table “Bad” is left out", "Table 3 is left out", "Note 2 is left out", "The example “Bad” is left out", "“exmaples” in the help is left out"}
	if !slices.Equal(titles, want) {
		t.Errorf("problems\n got %q\nwant %q", titles, want)
	}
}

// TestTheRowsOfAHelpTableKeepTheirOrder shows that a table shows its rows in the order its
// author wrote them, not sorted.
func TestTheRowsOfAHelpTableKeepTheirOrder(t *testing.T) {
	const written = `{"10":"up","01":"down","00":"held","11":"held"}`
	var rows HelpRows
	if err := json.Unmarshal([]byte(written), &rows); err != nil {
		t.Fatal(err)
	}
	if back, err := json.Marshal(rows); err != nil || string(back) != written {
		t.Errorf("came back as %s, %v", back, err)
	}
}

// TestAModuleWithMistakesInItsHelpStillWorks shows that the help never keeps a module from
// loading, not even help that is no help at all.
func TestAModuleWithMistakesInItsHelpStillWorks(t *testing.T) {
	const file = "modules/marking-laser/module.json"
	data, err := fs.ReadFile(catalog.Reference, file)
	if err != nil {
		t.Fatal(err)
	}
	var def map[string]json.RawMessage
	if err := json.Unmarshal(data, &def); err != nil {
		t.Fatal(err)
	}
	load := func(format, help string) *HelpDef {
		def["format"], def["help"] = json.RawMessage(format), json.RawMessage(help)
		own, _ := json.Marshal(def)
		b, err := NewLibrary(fstest.MapFS{file: {Data: own}}, catalog.Reference, catalog.Base).Preview(LevelModule, "marking-laser")
		if err != nil {
			t.Fatalf("format %s, help %s: %v", format, help, err)
		}
		plan, err := b.Resolve(nil)
		if err != nil {
			t.Fatal(err)
		}
		return plan.Help("marking-laser")
	}
	if h := load("4", `"ask me"`); h == nil || len(h.Problems()) != 1 {
		t.Errorf("a text as the help: %+v", h)
	}
	if h := load("4", `{"notes": ["Good."]}`); len(h.Problems()) != 0 || len(h.Notes) != 1 {
		t.Errorf("good help: %+v", h)
	}
	// An app from before the help refuses format 4 with a word about it, but reads format 3 and
	// then stumbles over the help.
	if h := load("3", `{"notes": ["Good."]}`); len(h.Problems()) != 1 || !strings.Contains(h.Problems()[0].Text, "4") {
		t.Errorf("help in a module of format 3: %+v", h.Problems())
	}
}

// TestAWorkpieceCanBePutWhereAModuleWorks shows that a module without a transport of its own,
// such as a laser over a nest, can be tried out: a workpiece it works on goes under it.
func TestAWorkpieceCanBePutWhereAModuleWorks(t *testing.T) {
	b, err := NewLibrary(catalog.Reference, catalog.Base).Preview(LevelModule, "marking-laser")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := b.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range plan.Scene.Instances {
		for _, test := range in.Tests {
			if slices.Contains(test.Kinds, "housing") {
				return
			}
		}
	}
	t.Error("no housing can be put under the laser")
}
