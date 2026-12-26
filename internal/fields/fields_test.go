package fields

import (
	"encoding/json"
	"slices"
	"testing"
)

type step struct {
	Line  string  `json:"line,omitempty"`
	Wait  float64 `json:"wait,omitempty"`
	Steps []step  `json:"steps,omitempty"`
}

type module struct {
	ID    string            `json:"id"`
	At    *place            `json:"at,omitempty"`
	Raw   json.RawMessage   `json:"raw,omitempty"`
	Parts map[string]*place `json:"parts,omitempty"`
}

type place struct {
	X float64 `json:"x"`
}

type head struct {
	Name string `json:"name"`
}

type file struct {
	head
	Steps   []step   `json:"steps,omitempty"`
	Modules []module `json:"modules,omitempty"`
}

const newer = `{
  "name": "N",
  "lesson": {"why": "<b>"},
  "steps": [
    {"line": "a", "hint": 1},
    {"line": "b", "steps": [{"wait": 1.5, "hint": 2}]},
    {"line": "c", "hint": 3}
  ],
  "modules": [
    {"id": "belt", "later": true, "at": {"x": 1, "y": 2}, "raw": {"any": 1}},
    {"id": "gate", "parts": {"up": {"x": 1, "z": 3}}}
  ]
}`

// TestUnknownNamesEachField shows that a field is found wherever it is, and named by where. What
// is kept as it is written anyway, and a name in other letters, is not one of them.
func TestUnknownNamesEachField(t *testing.T) {
	want := []string{"lesson", "steps[1].hint", "steps[2].steps[1].hint", "steps[3].hint", "modules[belt].later", "modules[belt].at.y", "modules[gate].parts[up].z"}
	if got := Unknown([]byte(newer), file{}); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	for _, data := range []string{`{"NAME": "x", "modules": null}`, `[1]`, `"x"`, `{`} {
		if got := Unknown([]byte(data), &file{}); len(got) > 0 {
			t.Errorf("%s has %q", data, got)
		}
	}
}

// saved reads the newer file, changes it, and gives which unknown fields it is written with.
func saved(t *testing.T, change func(f *file)) []string {
	t.Helper()
	var f file
	if err := json.Unmarshal([]byte(newer), &f); err != nil {
		t.Fatal(err)
	}
	change(&f)
	now, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	out := Keep([]byte(newer), append(now, '\n'), f)
	var again file
	if err := json.Unmarshal(out, &again); err != nil {
		t.Fatalf("%v in\n%s", err, out)
	}
	if a, _ := json.Marshal(again); string(a) != string(must(json.Marshal(f))) {
		t.Errorf("what is known was changed to\n%s", out)
	}
	return Unknown(out, f)
}

func must(data []byte, _ error) []byte { return data }

// TestKeepFollowsWhatMoved shows that the fields stay with what they belong to: a list's element
// that has moved, was changed in its place, or is found by its id takes them along, and they go
// with one that is gone.
func TestKeepFollowsWhatMoved(t *testing.T) {
	all := Unknown([]byte(newer), file{})
	cases := map[string]struct {
		change func(f *file)
		want   []string
	}{
		"nothing changed": {func(f *file) {}, all},
		"a step changed":  {func(f *file) { f.Steps[0].Line = "A"; f.Name = "M" }, all},
		"one in front":    {func(f *file) { f.Steps = slices.Insert(f.Steps, 0, step{Line: "new"}) }, []string{"steps[2].hint", "steps[3].steps[1].hint", "steps[4].hint", "modules[belt].later", "modules[belt].at.y", "modules[gate].parts[up].z", "lesson"}},
		"one gone":        {func(f *file) { f.Steps = f.Steps[1:] }, []string{"steps[1].steps[1].hint", "steps[2].hint", "modules[belt].later", "modules[belt].at.y", "modules[gate].parts[up].z", "lesson"}},
		"modules swapped": {func(f *file) { slices.Reverse(f.Modules); f.Modules[1].At.X = 5; f.Steps = nil }, []string{"modules[gate].parts[up].z", "modules[belt].later", "modules[belt].at.y", "lesson"}},
		"a module gone":   {func(f *file) { f.Modules = f.Modules[1:]; f.Steps = nil }, []string{"modules[gate].parts[up].z", "lesson"}},
	}
	for name, c := range cases {
		got := saved(t, c.change)
		slices.Sort(got)
		slices.Sort(c.want)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

// TestKeepLeavesAFileItKnowsAlone shows that a file without unknown fields, or without one it was
// read from, is written byte for byte as given.
func TestKeepLeavesAFileItKnowsAlone(t *testing.T) {
	now := []byte("{\"name\":   \"x\"}")
	for _, was := range []string{"", `{"name": "y"}`, `not JSON`} {
		if got := Keep([]byte(was), now, file{}); string(got) != string(now) {
			t.Errorf("after %q it is %s", was, got)
		}
	}
}
