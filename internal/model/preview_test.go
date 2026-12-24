package model

import (
	"encoding/json"
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
)

// TestAModuleIsTriedOutWithWhatItWasMadeFor shows that a module previewed on its own meets the
// workpieces of its own collection, even when another collection in front of it brings other
// ones, and that its transport offers only the kinds its own actions take: cartons on the
// carton conveyor, no pallets.
func TestAModuleIsTriedOutWithWhatItWasMadeFor(t *testing.T) {
	other := fstest.MapFS{
		"collection.json": {Data: []byte(`{"id": "other", "name": "Other", "workpieces": "caps"}`)},
		"workpieces/caps.json": {Data: []byte(`{"format": 2, "id": "caps", "diameter": 40, "height": 30, "points": [],
			"kinds": [{"id": "cap", "label": "Cap", "material": {"type": "MeshLambertMaterial", "color": "#ffffff"}}]}`)},
	}
	lib := NewLibrary(other, catalog.Reference, catalog.Base)
	if lib.DefaultWorkpieces() != "caps" {
		t.Fatalf("the test needs the other collection's workpieces to come first, not %q", lib.DefaultWorkpieces())
	}
	b, err := lib.Preview(LevelModule, "carton-conveyor")
	if err != nil {
		t.Fatal(err)
	}
	if b.Station.Workpieces != "pallet-loads" {
		t.Errorf("the carton conveyor is tried out with %q, not with its own collection's pallet-loads", b.Station.Workpieces)
	}
	plan, err := b.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	var placing []SceneTest
	for _, in := range plan.Scene.Instances {
		for _, test := range in.Tests {
			if !test.Holds {
				placing = append(placing, test)
			}
		}
	}
	if len(placing) == 0 {
		t.Fatal("the carton conveyor offers no transport to place on")
	}
	for _, test := range placing {
		if !slices.Equal(test.Kinds, []string{"carton-large", "carton-small"}) {
			t.Errorf("%s offers %v, not the two cartons", test.Label, test.Kinds)
		}
	}
}

// TestAModuleNamesTheWorkpiecesItIsTriedOutWith shows that a module whose kinds are not in its
// collection's workpiece set names the set it is tried out with, which wins over the
// collection's, while a set the library does not have falls back to the collection's.
func TestAModuleNamesTheWorkpiecesItIsTriedOutWith(t *testing.T) {
	own := fstest.MapFS{
		"modules/cap-chute/module.json": {Data: []byte(`{"format": 3, "id": "cap-chute", "version": 1, "name": "Cap chute", "workpieces": "caps",
			"terminal": {"connectors": []}}`)},
		"accessories/cap-stop/module.json": {Data: []byte(`{"format": 3, "id": "cap-stop", "version": 1, "name": "Cap stop", "workpieces": "lids",
			"terminal": {"connectors": []}}`)},
		"workpieces/caps.json": {Data: []byte(`{"format": 2, "id": "caps", "diameter": 40, "height": 30, "points": [],
			"kinds": [{"id": "cap", "label": "Cap", "material": {"type": "MeshLambertMaterial", "color": "#ffffff"}}]}`)},
	}
	lib := NewLibrary(own, catalog.Reference, catalog.Base)
	for _, c := range []struct{ level, id, want string }{{LevelModule, "cap-chute", "caps"}, {LevelAccessory, "cap-stop", lib.DefaultWorkpieces()}} {
		b, err := lib.Preview(c.level, c.id)
		if err != nil {
			t.Fatal(err)
		}
		if b.Station.Workpieces != c.want {
			t.Errorf("%s is tried out with %q, not %q", c.id, b.Station.Workpieces, c.want)
		}
	}
}

// TestAFedTrackIsTriedAtItsFreeEnd shows that a transport a source of the module fills, as a
// feeder's bowl fills its track from the start, offers only what the source puts, and places
// it at the far end, which the source leaves free.
func TestAFedTrackIsTriedAtItsFreeEnd(t *testing.T) {
	lib := NewLibrary(catalog.Reference, catalog.Base)
	b, err := lib.Preview(LevelModule, "bushing-feeder")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := b.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, in := range plan.Scene.Instances {
		for _, test := range in.Tests {
			if test.Holds {
				continue
			}
			found = true
			if !slices.Equal(test.Kinds, []string{"bushing"}) {
				t.Errorf("%s offers %v, not the bushing alone", test.Label, test.Kinds)
			}
			a := plan.Actions[test.Place]
			if length := plan.Segments[a.Segment].Length; a.At < length/2 {
				t.Errorf("%s places at %.0f mm of %.0f, at the start that the bowl fills", test.Label, a.At, length)
			}
		}
	}
	if !found {
		t.Fatal("the bushing feeder offers no track to place on")
	}
}

// TestWhatAPusherFillsTakesWhatItTakesFrom shows that the place a housing magazine's slider
// pushes housings onto offers housings alone, as its stack does, and not a carrier, which
// would stand in the magazine's frame.
func TestWhatAPusherFillsTakesWhatItTakesFrom(t *testing.T) {
	lib := NewLibrary(catalog.Reference, catalog.Base)
	b, err := lib.Preview(LevelModule, "housing-magazine")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := b.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, in := range plan.Scene.Instances {
		for _, test := range in.Tests {
			if !test.Holds {
				n++
				if !slices.Equal(test.Kinds, []string{"housing", "housing-marked", "housing-burred", "housing-burred-marked"}) {
					t.Errorf("%s offers %v, not the housings", test.Label, test.Kinds)
				}
			}
		}
	}
	if n != 2 {
		t.Errorf("the housing magazine offers %d places, not its stack and the place it pushes onto", n)
	}
}

// A module whose pusher is there only by a setting of its own is tried out on its own like
// any other, although it contains another module, whose settings are not its.
func TestAModuleWithAnOptionalPusherIsTriedOut(t *testing.T) {
	data, err := fs.ReadFile(catalog.Reference, "modules/pallet-magazine/module.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	m["parameters"] = append(m["parameters"].([]any), map[string]any{"id": "pushes", "default": true, "label": "Pusher", "kind": "build"})
	for _, d := range m["devices"].([]any) {
		if d := d.(map[string]any); d["type"] == "pusher" {
			d["when"] = "pushes"
		}
	}
	data, _ = json.Marshal(m)
	lib := NewLibrary(fstest.MapFS{"modules/pallet-magazine/module.json": {Data: data}}, catalog.Reference, catalog.Base)
	b, err := lib.Preview(LevelModule, "pallet-magazine")
	if err == nil {
		_, err = b.Resolve(nil)
	}
	if err != nil {
		t.Error(err)
	}
}

// TestATestWorkpieceStandsWhereItsSensorSeesIt shows that a workpiece held in front of a sensor
// that sees only a few mm far is held close to it by its own size, a small one closer than the
// widest of its set.
func TestATestWorkpieceStandsWhereItsSensorSeesIt(t *testing.T) {
	b, err := NewLibrary(catalog.Reference, catalog.Base).Preview(LevelModule, "bushing-feeder")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := b.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	a := plan.Actions["bushing-feeder.pick.test"]
	// A bushing is 15.5 mm from its middle to its side at the height the sensor looks at.
	if at := a.Kinds["bushing"]; at < 15.5 || at > 15.5+2.4 {
		t.Errorf("the bushing is held at %.1f mm, where the sensor does not see it", at)
	}
	if a.Kinds["housing"] <= a.Kinds["bushing"] {
		t.Errorf("a housing is held at %.1f mm, and a bushing at %.1f", a.Kinds["housing"], a.Kinds["bushing"])
	}
}

// TestAModuleStandsAloneAsInItsStation shows that a module taken out of a station on its own keeps
// its settings and the station's workpieces, and says itself which way its axes go.
func TestAModuleStandsAloneAsInItsStation(t *testing.T) {
	b, err := NewLibrary(catalog.Reference, catalog.Base).Load("pallet-loading")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := b.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	alone, err := b.Alone(plan, "gantry")
	if err != nil {
		t.Fatal(err)
	}
	own, err := alone.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(own.Axes) != 3 || !slices.Equal(own.Axes[0].Targets, []float64{1500, 100, 700}) {
		t.Fatalf("its axes are %+v", own.Axes)
	}
	if len(own.Scene.Workpieces.Kinds) != len(plan.Scene.Workpieces.Kinds) {
		t.Error("it has other workpieces than the station")
	}
	if m, ok := own.Motion(own.Axes[2].Position); !ok || m.Turns || m.Way.Z > -0.99 {
		t.Errorf("the mast goes %+v, not down", m)
	}
}
