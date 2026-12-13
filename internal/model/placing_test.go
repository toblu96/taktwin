package model

import (
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
)

// The places of a station come first at the bottom: a group for each, with how full it is,
// a button with a picture for each workpiece it offers, and one that empties it.
func TestAPlaceOffersEachWorkpieceAsAButton(t *testing.T) {
	b, err := NewLibrary(catalog.Reference, catalog.Base).Load("pallet-loading")
	if err != nil {
		t.Fatal(err)
	}
	b.Station.Placing[1].Offer = append(b.Station.Placing[1].Offer, OfferDef{Kind: "carton-small", UpsideDown: true})
	plan, err := b.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	groups := plan.Scene.Docks[0].Widgets
	if len(groups) != 2 || groups[0].Label != "Pallet magazine" || groups[1].Label != "Cartons onto the belt" {
		t.Fatalf("each place is a group: %+v", groups)
	}
	magazine := groups[0].Widgets
	if len(magazine) != 3 || magazine[0].Type != "fill" || magazine[0].Capacity != 8 || magazine[0].Fill < 0 {
		t.Errorf("the magazine shows how full it is: %+v", magazine)
	}
	if p := magazine[1].Piece; p == nil || p.Kind != "pallet" || magazine[1].Action != "magazine.fill" || magazine[1].Args["kind"] != "pallet" {
		t.Errorf("a button puts a pallet in: %+v", magazine[1])
	}
	if magazine[2].Label != "Empty" || magazine[2].Action != "magazine.empty" {
		t.Errorf("and one empties it: %+v", magazine[2])
	}
	last := groups[1].Widgets[len(groups[1].Widgets)-2]
	if p := last.Piece; p == nil || !p.UpsideDown || last.Args["upsideDown"] != "true" || last.Label != "Small carton, upside down" {
		t.Errorf("a carton goes in upside down: %+v", last)
	}
}

// A place offers only what its action takes.
func TestAPlaceOffersOnlyWhatItTakes(t *testing.T) {
	b, err := NewLibrary(catalog.Reference, catalog.Base).Load("pallet-loading")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		place PlacingDef
		want  string
	}{
		{PlacingDef{Action: "magazine.fill", Offer: []OfferDef{{Kind: "carton-large"}}}, "takes only the family pallet"},
		{PlacingDef{Action: "magazine.fill", Offer: []OfferDef{{Kind: "lid"}}}, `unknown workpiece kind "lid"`},
		{PlacingDef{Action: "magazine.empty", Offer: []OfferDef{{Kind: "pallet"}}}, "does not place workpieces"},
		{PlacingDef{Action: "magazine.fill", Offer: []OfferDef{{Kind: "pallet"}}, Empty: "magazine.fill"}, "does not empty anything"},
		{PlacingDef{Action: "cartons.put", Offer: []OfferDef{{Kind: "carton-small", UpsideDown: true}}}, "both for cartons.put"},
	} {
		b.Station.Placing = []PlacingDef{c.place}
		if c.place.Action == "cartons.put" {
			b.Station.Placing = append([]PlacingDef{{Action: "cartons.put", Offer: []OfferDef{{Kind: "carton-small"}}}}, c.place)
		}
		if _, err := b.Resolve(nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: %v, want %q", c.place, err, c.want)
		}
	}
}

// An exercise replaces the station's places with its own. One of the format before places,
// whose docks held everything put in, has none.
func TestAnExerciseSetsThePlaces(t *testing.T) {
	exercise := func(format int, changes string) []byte {
		return []byte(`{"format": ` + strconv.Itoa(format) + `, "id": "x", "name": "X", "station": "pallet-loading", "steps": [], "changes": ` + changes + `}`)
	}
	lib := NewLibrary(fstest.MapFS{
		"exercises/only-pallets/exercise.json": {Data: exercise(2, `{"placing": [{"action": "magazine.fill", "offer": [{"kind": "pallet"}]}]}`)},
		"exercises/older/exercise.json":        {Data: exercise(1, `{"docks": [{"place": "side", "widgets": [{"type": "button", "label": "Empty", "action": "magazine.empty"}]}]}`)},
		"exercises/newer/exercise.json":        {Data: exercise(ExerciseFormat+1, `{}`)},
	}, catalog.Reference, catalog.Base)
	b, _, err := lib.LoadExercise("only-pallets")
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Station.Placing) != 1 || b.Station.Placing[0].Label != "" {
		t.Errorf("the exercise's place replaces the station's: %+v", b.Station.Placing)
	}
	plan, err := b.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	if g := plan.Scene.Docks[0].Widgets; len(g) != 1 || g[0].Label != "Pallet magazine" {
		t.Errorf("a place without a label is named after its module: %+v", g)
	}
	if b, _, err = lib.LoadExercise("older"); err != nil {
		t.Fatal(err)
	}
	if b.Station.Placing == nil || len(b.Station.Placing) != 0 {
		t.Errorf("an older exercise's docks hold all there is: %+v", b.Station.Placing)
	}
	if _, _, err = lib.LoadExercise("newer"); err == nil || !strings.Contains(err.Error(), "from a newer version") {
		t.Errorf("a newer exercise is refused: %v", err)
	}
}
