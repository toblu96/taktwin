package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/version"
)

// formatted is a library with a station and a module of the formats given.
func formatted(station, module int) *Library {
	return NewLibrary(fstest.MapFS{
		"stations/x/station.json": {Data: fmt.Appendf(nil, `{"format":%d,"id":"x","name":"X","workpieces":"pallet-loads","modules":[{"id":"m","module":"m"}]}`, station)},
		"modules/m/module.json":   {Data: fmt.Appendf(nil, `{"format":%d,"id":"m","version":1,"name":"M"}`, module)},
	}, catalog.Reference, catalog.Base)
}

// This version reads files of its own formats and of the ones before, which the newer only
// add to, and refuses those of a newer version, which it might misread, saying so.
func TestAnOlderFormatIsReadAndANewerOneRefused(t *testing.T) {
	for _, f := range [][2]int{{StationFormat, ModuleFormat}, {OldestStationFormat, OldestFormat}} {
		if _, err := formatted(f[0], f[1]).Load("x"); err != nil {
			t.Errorf("a station of format %d with a module of format %d should load: %v", f[0], f[1], err)
		}
	}
	cases := map[string]struct {
		station, module int
		want            string
	}{
		"newer station": {StationFormat + 1, FormatVersion, "stations/x/station.json is of format 8, from a newer version of Taktwin"},
		"newer module":  {StationFormat, ModuleFormat + 1, "modules/m/module.json is of format 5, from a newer version of Taktwin"},
		"older station": {OldestStationFormat - 1, FormatVersion, "station x: format 4 is not supported, this version reads 5 to 7"},
		"older module":  {StationFormat, OldestFormat - 1, "module m: format 1 is not supported, this version reads 2 to 4"},
	}
	for name, c := range cases {
		if _, err := formatted(c.station, c.module).Load("x"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
}

// A file of a newer format that has a field this version does not know is refused for its
// format, and not read without the field.
func TestANewerFileWithFieldsOfItsOwnIsRefusedForItsFormat(t *testing.T) {
	lib := NewLibrary(fstest.MapFS{
		"stations/x/station.json":   {Data: fmt.Appendf(nil, `{"format":%d,"id":"x","name":"X","workpieces":"pallet-loads","later":true,"modules":[{"id":"m","module":"m"}]}`, StationFormat+1)},
		"stations/y/station.json":   {Data: fmt.Appendf(nil, `{"format":%d,"id":"y","name":"Y","workpieces":"pallet-loads","modules":[{"id":"m","module":"m"}]}`, StationFormat)},
		"modules/m/module.json":     {Data: fmt.Appendf(nil, `{"format":%d,"id":"m","version":1,"name":"M","later":true}`, ModuleFormat+1)},
		"exercises/e/exercise.json": {Data: fmt.Appendf(nil, `{"format":%d,"id":"e","station":"y","later":true}`, ExerciseFormat+1)},
		"stations/z/station.json":   {Data: fmt.Appendf(nil, `{"format":%d,"id":"z","name":"Z","workpieces":"w","modules":[]}`, StationFormat)},
		"workpieces/w.json":         {Data: fmt.Appendf(nil, `{"format":%d,"id":"w","later":true}`, WorkpieceFormat+1)},
	}, catalog.Reference, catalog.Base)
	_, err := lib.Load("x")
	want := fmt.Sprintf("stations/x/station.json is of format %d, from a newer version of Taktwin: this one, %s, reads up to %d", StationFormat+1, version.Version, StationFormat)
	if err == nil || err.Error() != want {
		t.Errorf("station: got %v, want %q", err, want)
	}
	if _, err := lib.Load("y"); err == nil || !strings.Contains(err.Error(), "modules/m/module.json is of format 5, from a newer version of Taktwin") {
		t.Errorf("module: got %v", err)
	}
	if _, err := lib.Load("z"); err == nil || !strings.Contains(err.Error(), "workpieces/w.json is of format 5, from a newer version of Taktwin") {
		t.Errorf("workpieces: got %v", err)
	}
	if _, err := lib.Exercise("e"); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("exercise.json is of format %d, from a newer version of Taktwin", ExerciseFormat+1)) {
		t.Errorf("exercise: got %v", err)
	}
}

// A field that this version does not know, as a newer one adds where an older one can do without,
// keeps no file from loading. The list of the library's files names it, for whoever misspelt one.
func TestUnknownFieldsAreLeftOutAndNamed(t *testing.T) {
	layer := fstest.MapFS{
		CollectionFile:              {Data: []byte(`{"id":"c","name":"C","homepage":"x"}`)},
		"materials.json":            {Data: []byte(`{"mat":{"color":"#ffffff","shine":1}}`)},
		"stations/x/station.json":   {Data: fmt.Appendf(nil, `{"format":%d,"id":"x","name":"X","workpieces":"w","lesson":{"why":"y"},"modules":[{"id":"belt","module":"m","later":1}]}`, StationFormat)},
		"modules/m/module.json":     {Data: fmt.Appendf(nil, `{"format":%d,"id":"m","version":1,"name":"M","later":true,"model":[{"part":"p"}]}`, ModuleFormat)},
		"parts/p.json":              {Data: fmt.Appendf(nil, `{"format":%d,"id":"p","later":1}`, FormatVersion)},
		"workpieces/w.json":         {Data: fmt.Appendf(nil, `{"format":%d,"id":"w","height":10,"diameter":5,"later":1,"kinds":[{"id":"k","label":"K","material":{"color":"#ffffff"},"later":1}]}`, WorkpieceFormat)},
		"exercises/e/exercise.json": {Data: fmt.Appendf(nil, `{"format":%d,"id":"e","name":"E","station":"x","steps":[{"wait":1},{"line":"L","until":"true","hint":"h"}]}`, ExerciseFormat)},
	}
	lib := NewLibrary(layer, catalog.Base)
	if _, ex, err := lib.LoadExercise("e"); err != nil || len(ex.Steps) != 2 {
		t.Fatalf("the exercise with its station: %+v %v", ex, err)
	}
	want := map[string]string{
		CollectionFile: "homepage", "materials.json": "[mat].shine", "stations/x/station.json": "lesson, modules[belt].later",
		"modules/m/module.json": "later", "parts/p.json": "later", "workpieces/w.json": "later, kinds[k].later", "exercises/e/exercise.json": "steps[2].hint",
	}
	got := map[string]string{}
	for _, f := range UnknownFields(layer) {
		got[f.File] = strings.Join(f.Fields, ", ")
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	for _, e := range lib.Entries() {
		if e.Error != "" || (e.ID == "x" || e.ID == "m") != (len(e.Unknown) > 0) {
			t.Errorf("%s: error %q, unknown %q", e.ID, e.Error, e.Unknown)
		}
	}
}

// The built-in collections have no field that nothing reads.
func TestBuiltInFilesHaveNoUnknownFields(t *testing.T) {
	for _, layer := range []fs.FS{catalog.Base, catalog.Reference} {
		if got := UnknownFields(layer); len(got) > 0 {
			t.Errorf("got %q", got)
		}
	}
}

// A collection says which version of Taktwin it needs at least, and an older one refuses it
// with that, even when it has fields this one does not know.
func TestACollectionForANewerAppIsRefused(t *testing.T) {
	newer := fstest.MapFS{CollectionFile: {Data: []byte(`{"id":"later","name":"Later","app":"99.0.0","more":1}`)}}
	_, _, err := ReadCollection(newer)
	var e *NewerAppError
	if !errors.As(err, &e) || e.App != "99.0.0" || !strings.Contains(err.Error(), "Later needs Taktwin 99.0.0 or newer") {
		t.Errorf("got %v", err)
	}
	now := fstest.MapFS{CollectionFile: {Data: fmt.Appendf(nil, `{"id":"now","name":"Now","app":%q}`, version.Version)}}
	if c, ok, err := ReadCollection(now); err != nil || !ok || c.App != version.Version {
		t.Errorf("a collection for this version: %+v %v %v", c, ok, err)
	}
}

// A solid without a label of its own is named after the module it belongs to, as people
// named it in the station, or as the module is called.
func TestASolidWithoutALabelIsNamedAfterItsModule(t *testing.T) {
	b, err := NewLibrary(fstest.MapFS{
		"stations/x/station.json": {Data: []byte(`{"format":6,"id":"x","name":"X","workpieces":"pallet-loads","modules":[
			{"id":"a","module":"rail"},{"id":"b","module":"rail","name":"Rear rail","at":[0,100,0]},{"id":"c","module":"post","at":[0,200,0]}]}`)},
		"modules/rail/module.json": {Data: []byte(`{"format":3,"id":"rail","version":1,"name":"Rail",
			"devices":[{"type":"solid","id":"bar","box":{"from":[0,0,0],"to":[100,5,30]}}]}`)},
		"modules/post/module.json": {Data: []byte(`{"format":3,"id":"post","version":1,"name":"Post",
			"devices":[{"type":"solid","id":"post","label":"Stop post","box":{"from":[0,0,0],"to":[5,5,30]}}]}`)},
	}, catalog.Reference, catalog.Base).Load("x")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := b.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"a.bar": "Rail", "b.bar": "Rear rail", "c.post": "Stop post"}
	for _, s := range plan.Solids {
		if s.Label != want[s.Name] {
			t.Errorf("solid %s is labelled %q, want %q", s.Name, s.Label, want[s.Name])
		}
	}
}

// Each file of the built-in collection that uses what a format brought is in that format, so that
// an older app refuses it with a message that a newer one is needed, and not for a field it does
// not know. Those that use nothing new stay in the format before, for older apps to read.
func TestBuiltInFilesAreInTheFormatTheyNeed(t *testing.T) {
	added := map[string][]string{"module.json": {"help", "detent"}, "workpieces": {"tight", "press"}}
	err := fs.WalkDir(catalog.Reference, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		fields := added[path.Base(name)]
		if path.Dir(name) == "workpieces" {
			fields = added["workpieces"]
		}
		if fields == nil {
			return nil
		}
		data, err := fs.ReadFile(catalog.Reference, name)
		if err != nil {
			return err
		}
		var head struct {
			Format int `json:"format"`
		}
		if err := json.Unmarshal(data, &head); err != nil {
			return err
		}
		uses := slices.ContainsFunc(fields, func(f string) bool { return bytes.Contains(data, []byte(`"`+f+`":`)) })
		if newest := head.Format == newestFormat(name); uses != newest {
			t.Errorf("%s is of format %d, and uses something of the newest: %v", name, head.Format, uses)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
