package sim

// The simulation keeps up with hundreds of workpieces on the 2 ms clock (ADR 0003, R5).

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// floor is a hall of lines belts side by side, each 3000 mm long and 400 mm wide at
// 200 mm/s, with a source at its start that puts workpieces of the kinds given, in turn, each
// 0.25 s, a light barrier every 500 mm, and a bin past its end. A stop over the first line at
// 2000 mm holds what comes.
func floor(tb testing.TB, lines int, kinds string) *Plant {
	tb.Helper()
	modules := []string{`{"id":"stop","module":"stop","at":[2000,0,100]}`}
	for i := range lines {
		modules = append(modules, fmt.Sprintf(`{"id":"l%d","module":"line","at":[0,%d,0]}`, i, i*500))
	}
	sensors := ""
	for x := 250; x < 3000; x += 500 {
		sensors += fmt.Sprintf(`,{"type":"sensor","id":"b%d","detect":"beam","origin":[%d,-210,110],"direction":[0,1,0],"reach":420,"threshold":50}`, x, x)
	}
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-flow","modules":[` + strings.Join(modules, ",") + `]}`)},
		"modules/stop/module.json": {Data: []byte(`{"format":2,"id":"stop","version":1,"name":"Stop",
			"devices":[{"type":"solid","id":"bar","label":"Stop","box":{"from":[0,-250,0],"to":[20,250,200]}}]}`)},
		"modules/line/module.json": {Data: []byte(`{"format":2,"id":"line","version":1,"name":"Line",
			"devices":[{"type":"logic","id":"run","expr":"1"},
				{"type":"source","id":"src","origin":[160,0,100],"kinds":[` + kinds + `],"every":0.25},
				{"type":"sink","id":"bin","box":{"from":[3000,-200,0],"to":[3300,200,95]}}` + sensors + `],
			"transport":[{"id":"surface","open":true,"width":400,"drive":"run.on","speed":200,"path":{"line":{"from":[0,0,100],"to":[3000,0,100]}}}]}`)},
	}, testLayer, flowParts, catalog.Base).Load("s")
	if err != nil {
		tb.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		tb.Fatal(err)
	}
	return New(plan)
}

// BenchmarkAStep runs one step of a hall of ten lines with sixty light barriers and about 570
// blanks: about 2 ms on an Apple M2 Pro, where looking at every workpiece took 31 ms.
func BenchmarkAStep(b *testing.B) {
	p := floor(b, 10, `"blank"`)
	run(p, 16, plcio.Image{})
	b.ResetTimer()
	for b.Loop() {
		p.Step(dt, plcio.Image{})
	}
}

// Looking only at the workpieces near a place changes nothing: a hall of blanks and crates run
// with all its workpieces in one cell of the grid, which looks at every one, runs the same.
func TestTheGridChangesNothing(t *testing.T) {
	p, all := floor(t, 2, `"blank","crate","blank"`), floor(t, 2, `"blank","crate","blank"`)
	all.grid = newGrid(1e9)
	for range 16 {
		run(p, 1, plcio.Image{})
		run(all, 1, plcio.Image{})
		if !slices.Equal(p.v, all.v) || !reflect.DeepEqual(p.Workpieces(), all.Workpieces()) {
			t.Fatal("the grid changed how the hall runs")
		}
	}
	if len(p.parts) < 30 || p.grid.cols*p.grid.rows < 4 {
		t.Errorf("the hall holds many workpieces, filed in many cells: %d in %d", len(p.parts), p.grid.cols*p.grid.rows)
	}
}

// A grid filed before workpieces were taken away and added is filed again before it is used.
func TestTheGridKeepsUpWithWorkpiecesThatComeAndGo(t *testing.T) {
	p := floor(t, 1, `"blank"`)
	run(p, 5, plcio.Image{})
	n := len(p.parts)
	if err := p.Take(p.parts[0].id); err != nil {
		t.Fatal(err)
	}
	for i := range p.around(p.world(&p.parts[0]), 1) {
		if i >= len(p.parts) {
			t.Fatalf("it yields a workpiece that is gone: %d of %d", i, len(p.parts))
		}
	}
	if len(p.parts) != n-1 {
		t.Fatal("one was taken")
	}
}

// The grid finds every workpiece within a distance of a point, wherever the point is in its
// cell, and every one in a box.
func TestTheGridFindsAllNearAPlace(t *testing.T) {
	p := floor(t, 1, `"blank"`)
	for x := -1000.0; x <= 1000; x += 37 {
		for y := -1000.0; y <= 1000; y += 41 {
			p.parts = append(p.parts, part{kind: "blank", fall: &fall{at: model.Point{X: x, Y: y, Z: 500}}})
		}
	}
	p.grid.stale = true
	for _, r := range []float64{0, 30, 250, 700} {
		for cx := -600.0; cx <= 600; cx += 53 {
			c := model.Point{X: cx, Y: cx / 3}
			found := map[int]bool{}
			for i := range p.around(c, r) {
				found[i] = true
			}
			for i := range p.parts {
				if w := p.world(&p.parts[i]); math.Abs(w.X-c.X) <= r && math.Abs(w.Y-c.Y) <= r && !found[i] {
					t.Fatalf("within %v mm of %+v it misses the workpiece at %+v", r, c, w)
				}
			}
		}
	}
}
