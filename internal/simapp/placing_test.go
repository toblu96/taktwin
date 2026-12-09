package simapp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/toblu96/taktwin/internal/model"
)

// place is the place of the state for that action, or nil.
func place(st BuilderState, action string) *model.PlacingDef {
	for i := range st.Placing {
		if st.Placing[i].Action == action {
			return &st.Placing[i]
		}
	}
	return nil
}

// The builder keeps the places a station has, changes them as told, drops those of a module
// taken out, and gives a module put in the places it offers.
func TestTheBuilderLooksAfterTheStationsPlaces(t *testing.T) {
	s := newBuilder(t)
	st, err := s.Start("pallet-loading")
	if err != nil {
		t.Fatal(err)
	}
	if p := place(st, "magazine.fill"); p == nil || p.Label != "Pallet magazine" || p.Empty != "magazine.empty" {
		t.Fatalf("the magazine is a place: %+v", st.Placing)
	}
	i := slices.IndexFunc(st.Placeable, func(p BuilderPlaceable) bool { return p.Action == "cartons.put" })
	if i < 0 || !slices.Equal(st.Placeable[i].Kinds, []string{"carton-large", "carton-small"}) || st.Placeable[i].Empty != "cartons.empty" {
		t.Fatalf("cartons go onto the belt: %+v", st.Placeable)
	}

	// Only small cartons, and no pallets.
	placing := []model.PlacingDef{{Action: "cartons.put", Label: " Small ones ", Offer: []model.OfferDef{{Kind: "carton-small"}}}, {Action: "magazine.fill", Label: "Pallets"}}
	if st, err = s.SetPlacing(placing); err != nil {
		t.Fatal(err)
	}
	if p := place(st, "cartons.put"); p == nil || p.Label != "Small ones" || len(p.Offer) != 1 || st.Placing[0].Action != "cartons.put" {
		t.Fatalf("the places are as set, in that order: %+v", st.Placing)
	}
	bottom := st.Scene.Docks[0]
	if len(bottom.Widgets) != 1 || bottom.Widgets[0].Label != "Small ones" || bottom.Widgets[0].Widgets[0].Piece == nil || bottom.Widgets[0].Widgets[0].Piece.Kind != "carton-small" {
		t.Errorf("the place that offers nothing is not shown, the other one has a button with the carton: %+v", bottom)
	}
	if _, err := s.SetPlacing([]model.PlacingDef{{Action: "cartons.put", Offer: []model.OfferDef{{Kind: "pallet"}}}}); err == nil {
		t.Error("a belt for cartons offers no pallets")
	}

	// The magazine is taken out, and another one put in where it stood.
	where := *module(st, "magazine").Place
	if st, err = s.Remove("magazine"); err != nil {
		t.Fatal(err)
	}
	if place(st, "magazine.fill") != nil {
		t.Errorf("the magazine's place went with it: %+v", st.Placing)
	}
	if st, err = s.AddAt("pallet-magazine", where); err != nil {
		t.Fatal(err)
	}
	added := s.draft.Modules[len(s.draft.Modules)-1].ID
	p := place(st, added+".fill")
	if p == nil || len(p.Offer) != 1 || p.Offer[0].Kind != "pallet" || p.Offer[0].UpsideDown || p.Empty != added+".empty" {
		t.Fatalf("the new magazine is a place for pallets, with a button that empties it: %+v", st.Placing)
	}
	if place(st, "cartons.put") == nil || len(place(st, "cartons.put").Offer) != 1 {
		t.Errorf("the other places are as they were: %+v", st.Placing)
	}
}

// The buttons of a station's dock that put workpieces in become places in the builder, one for
// each action, named after its module where groups of other names had its buttons, with the
// gauge and the button that empties them. A button that takes workpieces off a place's
// transport goes, as a click in 3D does that, and the other widgets stay in the dock.
func TestDockButtonsBecomePlaces(t *testing.T) {
	s := newBuilder(t)
	data, err := os.ReadFile(filepath.Join("..", "..", "catalog", "reference", "stations", "pallet-loading", "station.json"))
	if err != nil {
		t.Fatal(err)
	}
	var station map[string]any
	if err := json.Unmarshal(data, &station); err != nil {
		t.Fatal(err)
	}
	delete(station, "placing")
	station["id"] = "old-pallets"
	station["docks"] = json.RawMessage(`[{"place": "bottom", "widgets": [
		{"type": "group", "label": "Pallet magazine", "widgets": [
			{"type": "button", "label": "Pallet", "action": "magazine.fill", "args": {"kind": "pallet"}},
			{"type": "fill", "transport": "magazine.stack", "capacity": 8},
			{"type": "button", "label": "Empty", "action": "magazine.empty"}]},
		{"type": "group", "label": "Cartons", "widgets": [
			{"type": "button", "label": "Small", "action": "cartons.put", "args": {"kind": "carton-small"}}]},
		{"type": "group", "label": "Upside down", "widgets": [
			{"type": "button", "label": "Large", "action": "cartons.put", "args": {"kind": "carton-large", "upsideDown": "true"}},
			{"type": "button", "label": "At the end", "action": "conveyor.takeAway"}]},
		{"type": "group", "label": "Off the belt", "widgets": [
			{"type": "button", "label": "Take away", "action": "cartons.empty"}]}]}]`)
	out, _ := json.Marshal(station)
	dir := filepath.Join(UserFolder(), "stations", "old-pallets")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "station.json"), out, 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := s.Start("old-pallets")
	if err != nil {
		t.Fatal(err)
	}
	want := []model.PlacingDef{
		{Action: "magazine.fill", Label: "Pallet magazine", Offer: []model.OfferDef{{Kind: "pallet"}}, Empty: "magazine.empty"},
		{Action: "cartons.put", Label: "Carton conveyor", Offer: []model.OfferDef{{Kind: "carton-small"}, {Kind: "carton-large", UpsideDown: true}}},
	}
	got, _ := json.Marshal(st.Placing)
	if w, _ := json.Marshal(want); string(got) != string(w) {
		t.Errorf("the buttons became places:\n got %s\nwant %s", got, w)
	}
	var docks []struct {
		Widgets []struct {
			Label   string
			Widgets []struct{ Action string }
		}
	}
	raw, _ := json.Marshal(s.draft.Docks)
	_ = json.Unmarshal(raw, &docks)
	if len(docks) != 1 || len(docks[0].Widgets) != 1 || docks[0].Widgets[0].Label != "Upside down" || len(docks[0].Widgets[0].Widgets) != 1 || docks[0].Widgets[0].Widgets[0].Action != "conveyor.takeAway" {
		t.Errorf("only the button that takes pallets away is left in the dock, not one that clears the cartons' belt: %s", raw)
	}
}
