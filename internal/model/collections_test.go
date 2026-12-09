package model

import (
	"fmt"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
)

// collectionLayer is a collection with an arm module that holds an inner module, a shell part
// and a paint material, each named after the collection, and the stations given.
func collectionLayer(id string, stations map[string]string) fstest.MapFS {
	layer := fstest.MapFS{
		"collection.json":           {Data: fmt.Appendf(nil, `{"id":%q,"name":%q}`, id, id)},
		"modules/arm/module.json":   {Data: fmt.Appendf(nil, `{"format":3,"id":"arm","version":1,"name":"%s arm","model":[{"part":"shell","material":"paint"}],"modules":[{"id":"in","module":"inner"}]}`, id)},
		"modules/inner/module.json": {Data: fmt.Appendf(nil, `{"format":3,"id":"inner","version":1,"name":"%s inner"}`, id)},
		"parts/shell.json":          {Data: fmt.Appendf(nil, `{"format":3,"id":"shell","name":"%s shell","model":[]}`, id)},
		"materials.json":            {Data: fmt.Appendf(nil, `{"paint":{"type":"MeshLambertMaterial","color":"#%s"}}`, id)},
	}
	for name, modules := range stations {
		layer["stations/"+name+"/station.json"] = &fstest.MapFile{Data: fmt.Appendf(nil, `{"format":6,"id":%q,"name":%q,"workpieces":"pallet-loads","modules":%s}`, name, name, modules)}
	}
	return layer
}

// Two collections can each have a module, a part and a material of the same id. A station
// finds those of its own collection first, also when another collection is in front of it,
// and names one of another collection by that collection's id. What a module holds comes from
// the module's own collection.
func TestEachCollectionHasItsOwnModulesOfTheSameID(t *testing.T) {
	lib := NewLibrary(
		collectionLayer("aaaaaa", map[string]string{"front": `[{"id":"arm","module":"arm"}]`}),
		collectionLayer("bbbbbb", map[string]string{
			"back":  `[{"id":"arm","module":"arm"}]`,
			"mixed": `[{"id":"arm","module":"arm"},{"id":"other","module":"aaaaaa:arm"}]`,
		}),
		catalog.Reference, catalog.Base)
	for station, want := range map[string]string{"front": "aaaaaa", "back": "bbbbbb", "mixed": "bbbbbb"} {
		b, err := lib.Load(station)
		if err != nil {
			t.Fatalf("%s: %v", station, err)
		}
		arm := b.Modules["arm"]
		if arm == nil || arm.Name != want+" arm" || b.Modules["inner"].Name != want+" inner" {
			t.Errorf("%s: the arm and what it holds should be those of %s, got %+v", station, want, arm)
		}
		if b.Parts["shell"].Name != want+" shell" || b.Materials["paint"].Color != "#"+want {
			t.Errorf("%s: the part and material should be those of %s, got %s and %s", station, want, b.Parts["shell"].Name, b.Materials["paint"].Color)
		}
		if _, err := b.Resolve(nil); err != nil {
			t.Errorf("%s: %v", station, err)
		}
	}
	b, err := lib.Load("mixed")
	if err != nil {
		t.Fatal(err)
	}
	other := b.Modules["aaaaaa:arm"]
	if other == nil || other.Name != "aaaaaa arm" || other.Ref() != "aaaaaa:arm" {
		t.Fatalf("the other collection's arm: %+v", other)
	}
	if inner := b.Modules[other.Modules[0].Module]; inner == nil || inner.Name != "aaaaaa inner" {
		t.Errorf("the other arm should hold its own collection's inner module, got %+v", inner)
	}
	if shell := b.Parts[other.Model[0].Part]; shell == nil || shell.Name != "aaaaaa shell" {
		t.Errorf("the other arm should be made of its own collection's shell, got %+v", shell)
	}

	found := map[string]Entry{}
	for _, e := range lib.Entries() {
		found[e.Level+" "+e.Ref] = e
	}
	for _, ref := range []string{"aaaaaa:arm", "bbbbbb:arm"} {
		e, ok := found["module "+ref]
		if !ok {
			t.Errorf("%s is not listed", ref)
			continue
		}
		if len(e.Contains) == 0 || e.Contains[0].Ref != e.Collection+":inner" {
			t.Errorf("%s should hold the inner module of its collection, got %+v", ref, e.Contains)
		}
		p, err := lib.Preview(LevelModule, ref)
		if err != nil {
			t.Errorf("%s: %v", ref, err)
			continue
		}
		if p.Modules[ref].Name != e.Collection+" arm" || p.Materials["paint"].Color != "#"+e.Collection {
			t.Errorf("the preview of %s shows %s in %s", ref, p.Modules[ref].Name, p.Materials["paint"].Color)
		}
	}
	if e := found["station mixed"]; len(e.Contains) != 2 {
		t.Errorf("the mixed station should hold both arms, got %+v", e.Contains)
	}
	if _, err := lib.Preview(LevelModule, "cccccc:arm"); err == nil {
		t.Error("a collection the library does not have should give an error")
	}
}
