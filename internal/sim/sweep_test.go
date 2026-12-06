package sim

// The station check runs each PLC output on its own and names what it then runs into. The
// outputs run side by side, and what they find comes in their order.

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// blocked is the reference pallet loading station with a small post where each of up to
// eight of its moving parts goes as its joint moves to its other end.
func blocked(t *testing.T) *model.Plan {
	t.Helper()
	data, err := fs.ReadFile(catalog.Reference, "stations/pallet-loading/station.json")
	if err != nil {
		t.Fatal(err)
	}
	plan := resolveWith(t, data)
	var station map[string]any
	if err := json.Unmarshal(data, &station); err != nil {
		t.Fatal(err)
	}
	modules := station["modules"].([]any)
	rest := New(plan).v
	posts := 0
	var used []int
	for i := range plan.Solids {
		s := &plan.Solids[i]
		joints := jointsOf(&s.Chain)
		if len(joints) != 1 || slices.Contains(used, joints[0]) || posts == 8 {
			continue
		}
		far := slices.Clone(rest)
		far[joints[0]] = 1 - math.Round(rest[joints[0]])
		from, to := solidBox(s, rest), solidBox(s, far)
		a, b := from.center(), to.center()
		if math.Hypot(math.Hypot(b.X-a.X, b.Y-a.Y), b.Z-a.Z) < 20 {
			continue
		}
		used = append(used, joints[0])
		posts++
		modules = append(modules, map[string]any{"id": fmt.Sprintf("post%d", posts), "module": "post", "at": []float64{b.X, b.Y, b.Z - 3}})
	}
	if posts < 2 {
		t.Fatalf("the station should have at least two parts that move far enough, not %d", posts)
	}
	station["modules"] = modules
	data, _ = json.Marshal(station)
	return resolveWith(t, data)
}

// resolveWith resolves the station data as the reference pallet loading station.
func resolveWith(t *testing.T, station []byte) *model.Plan {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/x/station.json": {Data: station},
		"modules/post/module.json": {Data: []byte(`{"format":3,"id":"post","version":1,"name":"Post",
			"model":[{"position":[0,0,3],"geometry":{"type":"BoxGeometry","width":6,"height":6,"depth":6},"material":"steelZinc"}]}`)},
	}, catalog.Reference, catalog.Base).Load("x")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

// With posts where parts go, the check names what each output runs into, in the order of
// the outputs, the same each time. The quick layout check leaves this out.
func TestTheSweepNamesWhatEachOutputRunsIntoInOrder(t *testing.T) {
	plan := blocked(t)
	first := Check(plan)
	var found []string
	for _, c := range first {
		if strings.HasPrefix(c.Text, "With only ") && strings.Contains(c.Text, "Post") {
			found = append(found, c.Text)
		}
	}
	if len(found) < 2 {
		t.Fatalf("the check should find the parts running into at least two posts: %v", first)
	}
	order := func(text string) int {
		for k, o := range plan.PLCOut {
			if strings.Contains(text, "("+plan.Show(o.PLC, plcio.BitAddress(false, o.Addr))+")") {
				return k
			}
		}
		return -1
	}
	if !slices.IsSortedFunc(found, func(a, b string) int { return order(a) - order(b) }) {
		t.Errorf("what the outputs run into should come in their order: %v", found)
	}
	for range 3 {
		if again := Check(plan); !slices.EqualFunc(first, again, func(a, b model.SceneCheck) bool { return a.Text == b.Text }) {
			t.Fatalf("the check should find the same each time:\n%v\n%v", first, again)
		}
	}
	for _, c := range CheckLayout(plan) {
		if strings.HasPrefix(c.Text, "With only ") {
			t.Errorf("the layout check runs no outputs: %s", c.Text)
		}
	}
}
