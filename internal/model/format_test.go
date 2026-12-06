package model

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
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
	for _, f := range [][2]int{{StationFormat, FormatVersion}, {OldestStationFormat, OldestFormat}} {
		if _, err := formatted(f[0], f[1]).Load("x"); err != nil {
			t.Errorf("a station of format %d with a module of format %d should load: %v", f[0], f[1], err)
		}
	}
	cases := map[string]struct {
		station, module int
		want            string
	}{
		"newer station": {StationFormat + 1, FormatVersion, "station x is of format 7, from a newer version of Taktwin"},
		"newer module":  {StationFormat, FormatVersion + 1, "module m is of format 4, from a newer version of Taktwin"},
		"older station": {OldestStationFormat - 1, FormatVersion, "station x: format 4 is not supported, this version reads 5 to 6"},
		"older module":  {StationFormat, OldestFormat - 1, "module m: format 1 is not supported, this version reads 2 to 3"},
	}
	for name, c := range cases {
		if _, err := formatted(c.station, c.module).Load("x"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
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
