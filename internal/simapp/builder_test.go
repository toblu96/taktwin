package simapp

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/model"
)

// The builder on the app's own collection and on modules of people's own. Tests of the
// stations of other collections go with those collections.

// newBuilder gives a builder with a user folder of its own.
func newBuilder(t *testing.T) *BuilderService {
	t.Helper()
	t.Setenv("TAKTWIN_HOME", t.TempDir())
	s := &BuilderService{ctx: context.Background(), emit: func(engine.Snapshot) {}}
	t.Cleanup(s.Close)
	return s
}

// module is the module of the state with that id, or nil.
func module(st BuilderState, id string) *BuilderModule {
	for i := range st.Modules {
		if st.Modules[i].ID == id {
			return &st.Modules[i]
		}
	}
	return nil
}

// writeModule puts a module of people's own into the user folder.
func writeModule(t *testing.T, id, data string) {
	t.Helper()
	dir := filepath.Join(UserFolder(), "accessories", id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "module.json"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// cabled says whether the station has a cable between the two connectors.
func cabled(d *draft, from, to string) bool {
	return slices.ContainsFunc(d.Cables, func(c draftJoin) bool { return c.From == from && c.To == to })
}

// A station can stand on a module of people's own, with its own PLC, as the builder goes by
// what modules are and not by their ids.
func TestTheBuilderGoesByRoles(t *testing.T) {
	s := newBuilder(t)
	writeModule(t, "work-table", `{
	  "format": 2, "id": "work-table", "version": 1, "name": "Work table", "role": "station",
	  "parameters": [{ "id": "length", "default": 500, "label": "Length", "unit": "mm", "kind": "build" }, { "id": "lamp", "default": true }],
	  "floor": { "width": "length", "depth": 600, "beside": { "lamp": false } },
	  "sites": [{ "id": "shelf", "type": "controller-shelf", "from": [100, 100, 300], "range": [0, 0] }, { "id": "front", "type": "table-front", "from": [250, 0, 700], "range": [0, 0] }]
	}`)
	writeModule(t, "table-panel", `{
	  "format": 2, "id": "table-panel", "version": 1, "name": "Panel", "role": "console",
	  "mounts": [{ "id": "front", "type": "table-front", "at": [0, 0, 0] }],
	  "terminal": { "connectors": [{ "id": "P", "type": "m23-io", "prefer": "B" }] }
	}`)
	writeModule(t, "small-plc", `{
	  "format": 2, "id": "small-plc", "version": 1, "name": "Small PLC", "role": "plc",
	  "addresses": { "inputs": "IB{byte}Bit{bit:2}", "outputs": "QB{byte}Bit{bit:2}", "list": "Bits" },
	  "mounts": [{ "id": "shelf", "type": "controller-shelf", "at": [0, 0, 0] }],
	  "terminal": { "connectors": [{ "id": "A", "type": "m23-io", "byte": 0 }, { "id": "B", "type": "m23-io", "byte": 1 }] }
	}`)
	station := filepath.Join(UserFolder(), "stations", "table")
	if err := os.MkdirAll(station, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(station, "station.json"), []byte(`{
	  "format": 5, "id": "table", "name": "Table", "workpieces": "pallet-loads",
	  "modules": [{ "id": "table", "module": "work-table" }]
	}`), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := s.Start("table")
	if err != nil {
		t.Fatal(err)
	}
	if table := module(st, "table"); table == nil || table.Place == nil || table.Place.On != floorSite || table.Floor == nil || table.Floor.Width != 500 {
		t.Fatalf("the table stands on the floor, 500 mm wide: %+v", st.Modules)
	}
	if len(st.Scene.Checks) == 0 || st.Scene.Checks[0].Text != "The station has no PLC: put one onto its stand" {
		t.Errorf("the checks miss a PLC: %+v", st.Scene.Checks)
	}
	if st, err = s.AddAt("small-plc", BuilderPlace{On: "table.shelf"}); err != nil {
		t.Fatal(err)
	}
	if s.draft.PLC.Module != "plc" {
		t.Errorf("the small PLC is the station's: %q", s.draft.PLC.Module)
	}
	// The panel's socket goes where it prefers, not to the first one.
	if _, err = s.AddAt("table-panel", BuilderPlace{On: "table.front"}); err != nil {
		t.Fatal(err)
	}
	if !cabled(s.draft, "table-panel.P", "plc.B") {
		t.Errorf("the panel is cabled to B of its PLC: %+v", s.draft.Cables)
	}
	if _, err := s.Remove("table"); err == nil {
		t.Error("the table with the PLC stays")
	}

	// Beside it: another table, with the settings its floor gives one there.
	if st, err = s.AddStand("table", 1); err != nil {
		t.Fatal(err)
	}
	other := module(st, "work-table")
	if other == nil || other.Place.At != 500 || !other.Optional {
		t.Fatalf("another table stands right of the first: %+v", other)
	}
	if v := s.draft.Modules[slices.IndexFunc(s.draft.Modules, func(m draftModule) bool { return m.ID == "work-table" })].Params["lamp"]; string(v) != "false" {
		t.Errorf("the table beside has its lamp off: %s", v)
	}
	w, err := s.Wiring()
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Stations) != 2 || w.Stations[0].ID != "table" || !slices.ContainsFunc(w.Stations[0].Boxes, func(b WiringBox) bool { return b.ID == "plc" && b.Kind == "plc" }) {
		t.Errorf("the wiring shows both tables, the PLC in the first: %+v", w.Stations)
	}
}

// The reference station opens in the builder as it is, and what is changed is saved as a
// station of the user's own, which opens again the same.
func TestBuildingOnTheReferenceStation(t *testing.T) {
	s := newBuilder(t)
	st, err := s.Start("pallet-loading")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"base", "cabinet", "console", "conveyor", "magazine", "cartons", "gantry"} {
		if module(st, id) == nil {
			t.Fatalf("the station has %s: %+v", id, st.Modules)
		}
	}
	if len(st.Scene.Checks) != 0 {
		t.Errorf("nothing is missing: %+v", st.Scene.Checks)
	}
	w, err := s.Wiring()
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Stations) != 1 || !slices.ContainsFunc(w.Stations[0].Boxes, func(b WiringBox) bool { return b.ID == "cabinet" && b.Kind == "plc" }) {
		t.Errorf("the wiring shows one station with the cabinet as its PLC: %+v", w.Stations)
	}

	// The console moves along the rails.
	place := *module(st, "console").Place
	place.At -= 100
	if st, err = s.Move("console", place); err != nil {
		t.Fatal(err)
	}
	if got := module(st, "console").Place.At; got != place.At {
		t.Errorf("the console stands at %v, not %v", got, place.At)
	}
	// Signals are named by address, or by the name the cabinet gives the variable there.
	if _, err = s.SetSignal("", "IB0Bit00", "palletIn"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SetSignal("", "%QX0.0", "conveyorOn"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.SetSignal("", "EB0Bit00", "palletIn"); err == nil || !strings.Contains(err.Error(), "no signal EB0Bit00") {
		t.Errorf("the cabinet has no input named EB0Bit00: %v", err)
	}
	if _, err = s.SetStation("My pallet line", ""); err != nil {
		t.Fatal(err)
	}
	saved, err := s.Save(false)
	if err != nil {
		t.Fatal(err)
	}
	id := filepath.Base(filepath.Dir(saved))
	if !slices.Contains(s.UserStations(), id) {
		t.Fatalf("%s is among the user's stations: %v", id, s.UserStations())
	}

	again := newBuilderIn(t, UserFolder())
	st, err = again.Start(id)
	if err != nil {
		t.Fatal(err)
	}
	if got := module(st, "console").Place.At; got != place.At {
		t.Errorf("the saved console stands at %v, not %v", got, place.At)
	}
	for address, name := range map[string]string{"%IX0.0": "palletIn", "%QX0.0": "conveyorOn"} {
		if !slices.ContainsFunc(again.draft.PLC.Signals, func(sig draftSignal) bool { return sig.Address == address && sig.Name == name }) {
			t.Errorf("%s keeps its name %s: %+v", address, name, again.draft.PLC.Signals)
		}
	}
}

// newBuilderIn gives a builder on a user folder that is there already.
func newBuilderIn(t *testing.T, folder string) *BuilderService {
	t.Helper()
	t.Setenv("TAKTWIN_HOME", folder)
	s := &BuilderService{ctx: context.Background(), emit: func(engine.Snapshot) {}}
	t.Cleanup(s.Close)
	return s
}

// A new station of the app's collection stands on its base plate, with a PLC.
func TestANewStationStandsOnItsBase(t *testing.T) {
	s := newBuilder(t)
	st, err := s.Start("empty:taktwin")
	if err != nil {
		t.Fatal(err)
	}
	if module(st, "base-plate") == nil {
		t.Fatalf("the station stands on a base plate: %+v", st.Modules)
	}
	plc, console := module(st, s.draft.PLC.Module), module(st, "operator-console")
	if plc == nil || plc.Module != "control-cabinet" || console == nil {
		t.Fatalf("the station has a cabinet and a console: %+v", st.Modules)
	}
	if plc.Place.Slot == console.Place.Slot && math.Abs(plc.Place.At-console.Place.At) < 500 {
		t.Errorf("the console stands apart from the cabinet: %+v %+v", plc.Place, console.Place)
	}
	if !slices.ContainsFunc(s.draft.Cables, func(c draftJoin) bool {
		return strings.HasPrefix(c.From, "operator-console.") && strings.HasPrefix(c.To, plc.ID+".")
	}) {
		t.Errorf("the console is cabled to the cabinet: %+v", s.draft.Cables)
	}
	if len(st.Scene.Checks) != 0 {
		t.Errorf("nothing is missing: %+v", st.Scene.Checks)
	}
	if _, err := s.Add("pallet-conveyor"); err != nil {
		t.Fatal(err)
	}
}

// The tracks of a floor are sites like any other: the builder lists them with the path they
// A new station of a collection stands on what the station that collection opens first
// stands on, whichever of its stands is listed first.
func TestANewStationStandsWhereTheCollectionsOwnDoes(t *testing.T) {
	s := newBuilder(t)
	dev := t.TempDir()
	t.Setenv("TAKTWIN_COLLECTIONS", dev)
	stand := func(id string) string {
		return `{"format": 2, "id": "` + id + `", "version": 1, "name": "` + id + `", "role": "station", "floor": {"width": 2000, "depth": 1000}}`
	}
	files := map[string]string{
		"collection.json":             `{"id": "yard", "name": "Yard", "version": "1.0.0", "station": "pen", "workpieces": "pallet-loads"}`,
		"modules/a-floor/module.json": stand("a-floor"),
		"modules/b-plate/module.json": stand("b-plate"),
		"stations/pen/station.json":   `{"format": 5, "id": "pen", "name": "Pen", "workpieces": "pallet-loads", "modules": [{"id": "base", "module": "b-plate"}]}`,
	}
	for name, data := range files {
		p := filepath.Join(dev, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	st, err := s.Start("empty:yard")
	if err != nil {
		t.Fatal(err)
	}
	if module(st, "b-plate") == nil {
		t.Errorf("the station stands on the plate the pen stands on: %+v", st.Modules)
	}
}

// run along, and puts a cart onto one wherever along it, facing the way it runs there.
func TestTheBuilderPutsModulesOnTracks(t *testing.T) {
	s := newBuilder(t)
	writeModule(t, "hall-floor", `{
	  "format": 2, "id": "hall-floor", "version": 1, "name": "Hall floor", "role": "station",
	  "floor": { "width": 3000, "depth": 2000 },
	  "sites": [
	    { "id": "straight", "type": "track", "path": [{ "line": { "from": [0, 0, 0], "to": [1000, 0, 0] } }], "next": "bend" },
	    { "id": "bend", "type": "track", "path": [{ "arc": { "center": [1000, 500], "radius": 500, "start": -90, "sweep": 180 } }] }
	  ]
	}`)
	writeModule(t, "hall-cart", `{
	  "format": 2, "id": "hall-cart", "version": 1, "name": "Cart",
	  "mounts": [{ "id": "track", "type": "track", "at": [0, 0, 0] }],
	  "devices": [{ "type": "vehicle", "id": "drive", "speed": 500 }]
	}`)
	station := filepath.Join(UserFolder(), "stations", "hall")
	if err := os.MkdirAll(station, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(station, "station.json"), []byte(`{
	  "format": 5, "id": "hall", "name": "Hall", "workpieces": "pallet-loads",
	  "modules": [{ "id": "hall", "module": "hall-floor" }]
	}`), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := s.Start("hall")
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(st.Sites, func(p model.SitePlan) bool { return p.Owner == "hall" && p.ID == "bend" })
	if i < 0 {
		t.Fatalf("the bend is a site: %+v", st.Sites)
	}
	bend := st.Sites[i]
	// The point half way along its points is within one step of the middle.
	if mid := bend.Path[len(bend.Path)/2]; bend.Type != "track" || math.Abs(bend.Max-500*math.Pi) > 1e-6 || math.Hypot(mid.X-1500, mid.Y-500) > 13 || bend.Dir.X < 0.999 {
		t.Errorf("it runs half round from (1000, 0), along x there, through (1500, 500): %+v", bend)
	}
	if st, err = s.AddAt("hall-cart", BuilderPlace{On: "hall.bend", At: 250 * math.Pi}); err != nil {
		t.Fatal(err)
	}
	cart := module(st, "hall-cart")
	if cart == nil || cart.Place == nil || cart.Place.On != "hall.bend" || math.Abs(cart.Place.At-250*math.Pi) > 0.1 {
		t.Fatalf("the cart is on the bend, a quarter round: %+v", cart)
	}
	k := slices.IndexFunc(st.Scene.Instances, func(in model.SceneInstance) bool { return in.ID == "hall-cart" })
	if at := st.Scene.Instances[k]; math.Hypot(at.At.X-1500, at.At.Y-500) > 1 || math.Abs(at.RotateZ-90) > 0.1 {
		t.Errorf("it stands at (1500, 500), turned to face along y: %+v %v", at.At, at.RotateZ)
	}
}

// A module goes only where it has room: a second machine table does not fit into the first
// one, neither added nor moved there, and fits beside it.
func TestAModuleCannotStandInAnother(t *testing.T) {
	s := newBuilder(t)
	if _, err := s.Start("empty:taktwin"); err != nil {
		t.Fatal(err)
	}
	table := BuilderPlace{On: "base-plate.rails", Slot: 7, At: 0}
	st, err := s.AddAt("machine-table", table)
	if err != nil {
		t.Fatal(err)
	}
	first := st.Modules[len(st.Modules)-1].ID
	into := table
	into.At = 500
	if c := s.Check("machine-table", "", into); c.OK || c.Reason != "Machine table would stand in Machine table" {
		t.Errorf("a second table is refused where the first one stands: %+v", c)
	}
	if _, err := s.AddAt("machine-table", into); err == nil {
		t.Error("and cannot be added there")
	}
	beside := table
	beside.At = 1700
	if st, err = s.AddAt("machine-table", beside); err != nil {
		t.Fatalf("it fits beside the first one: %v", err)
	}
	second := st.Modules[len(st.Modules)-1].ID
	if second == first {
		t.Fatalf("a second table was added: %+v", st.Modules)
	}
	if _, err := s.Move(second, into); err == nil || !strings.Contains(err.Error(), "would stand in") {
		t.Errorf("nor can it be moved into the first one: %v", err)
	}
}

// A collection in front of the app's own can have a module of the same id as one the app's
// stations use. Those stations keep using the app's own, also as copies in the builder, which
// remember the collection they came from; the other one can still be put in by its reference.
func TestAModuleOfTheSameIDInAnotherCollectionHidesNothing(t *testing.T) {
	s := newBuilder(t)
	dev := t.TempDir()
	t.Setenv("TAKTWIN_COLLECTIONS", dev)
	files := map[string]string{
		"collection.json":                `{"id": "yard", "name": "Yard", "version": "1.0.0"}`,
		"modules/pick-place/module.json": `{"format": 3, "id": "pick-place", "version": 1, "name": "Yard arm", "mounts": [{"id": "m", "type": "plate-slot", "at": [0, 0, 0]}]}`,
	}
	for name, data := range files {
		p := filepath.Join(dev, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Library().Load("assembly-cell"); err != nil {
		t.Fatalf("the assembly cell should load with its own pick-and-place: %v", err)
	}
	st, err := s.Start("assembly-cell")
	if err != nil {
		t.Fatal(err)
	}
	if m := module(st, "load"); m == nil || m.Ref != "taktwin:pick-place" {
		t.Errorf("the copy should use the app's own pick-and-place: %+v", m)
	}
	if _, err := s.Save(false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(UserFolder(), "stations", "assembly-cell-copy", "station.json"))
	if err != nil || !strings.Contains(string(data), `"collection": "taktwin"`) {
		t.Errorf("the copy should remember its collection: %s %v", data, err)
	}
	if _, err := Library().Load("assembly-cell-copy"); err != nil {
		t.Errorf("the saved copy should load: %v", err)
	}
	ghost, err := s.Ghost("yard:pick-place")
	if err != nil || len(ghost.Instances) == 0 || ghost.Instances[0].Name != "Yard arm" {
		t.Errorf("the other collection's module should be there by its reference: %+v %v", ghost, err)
	}
	refs := map[string]bool{}
	for _, e := range Library().Entries() {
		if e.ID == "pick-place" {
			refs[e.Ref] = true
		}
	}
	if !refs["yard:pick-place"] || !refs["taktwin:pick-place"] {
		t.Errorf("the library should list both: %v", refs)
	}
}
