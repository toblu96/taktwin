package sim

// Workpieces meet machines, each other and sensors by their real shapes: each kind as wide as
// its own outline, at the height where they meet, and each part of a workpiece by its own
// material.

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// forms are the shells and lids of the shells set, with a dark shell and a bright lid, a peg
// 20 mm across, a bead 20 mm across at its ends and 40 mm 12 mm up, a glass that lets 60 % of the light through, and coins that fill a shell 2 mm
// for each.
var forms = fstest.MapFS{
	"workpieces/test-forms.json": {Data: []byte(`{"format":2,"id":"test-forms","diameter":40,"height":25,
		"points":[[0,0],[20,0],[20,25],[17.5,25],[17.5,3],[0,3]],
		"kinds":[
			{"id":"shell","label":"Shell","family":"shell","reflectivity":20,"material":{"type":"MeshLambertMaterial","color":"#333333"}},
			{"id":"lid","label":"Lid","family":"lid","reflectivity":80,"height":10,"points":[[0,0],[17,0],[17,6],[20,6],[20,10],[0,10]],
				"onto":{"family":"shell","depth":6},"material":{"type":"MeshLambertMaterial","color":"#eeeeee"}},
			{"id":"peg","label":"Peg","family":"peg","points":[[0,0],[10,0],[10,25],[0,25]],"material":{"type":"MeshLambertMaterial","color":"#888888"}},
			{"id":"bead","label":"Bead","family":"bead","points":[[0,0],[10,0],[20,12],[10,25],[0,25]],"material":{"type":"MeshLambertMaterial","color":"#888888"}},
			{"id":"glass","label":"Glass","family":"glass","transparency":60,"material":{"type":"MeshLambertMaterial","color":"#aaddff"}}],
		"marks":[{"id":"coins","label":"Coins","fill":2}]}`)},
}

// bench is a belt with a tall end stop, one with an end stop only 4 mm high, and a table. Light
// barriers look across the table at 100 mm: a diffuse one at 10 mm high and at 27 mm, above a
// shell, and through-beams along it 18.5 mm beside its middle at 3 mm high, and down its
// middle at 10 mm. A distance sensor looks down at 100 mm from 70 mm above it.
func bench(t *testing.T) *Plant {
	t.Helper()
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-forms","modules":[
			{"id":"table","module":"table","at":[0,0,0]},
			{"id":"tall","module":"belt","at":[0,200,0],"params":{"tall":1}},
			{"id":"low","module":"belt","at":[0,400,0],"params":{"low":1}}]}`)},
		"modules/belt/module.json": {Data: []byte(`{"format":2,"id":"belt","version":1,"name":"Belt","parameters":[{"id":"tall","default":0},{"id":"low","default":0}],
			"devices":[{"type":"logic","id":"run","expr":"1"},
				{"type":"solid","id":"tallStop","label":"Tall stop","when":"tall","box":{"from":[290,-30,0],"to":[300,30,30]}},
				{"type":"solid","id":"lowStop","label":"Low stop","when":"low","box":{"from":[290,-30,0],"to":[300,30,4]}}],
			"transport":[{"id":"surface","drive":"run.on","speed":100,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}],
			"actions":[{"id":"start","type":"placeWorkpiece","transport":"surface","at":30},{"id":"middle","type":"placeWorkpiece","transport":"surface","at":120}]}`)},
		"modules/table/module.json": {Data: []byte(`{"format":2,"id":"table","version":1,"name":"Table","devices":[
				{"type":"sensor","id":"low","origin":[100,-60,10],"direction":[0,1,0],"reach":100,"detect":"reflection","threshold":50},
				{"type":"sensor","id":"high","origin":[100,-60,27],"direction":[0,1,0],"reach":100,"detect":"reflection","threshold":50},
				{"type":"sensor","id":"beside","origin":[0,18.5,3],"direction":[1,0,0],"reach":300,"detect":"beam","threshold":50},
				{"type":"sensor","id":"through","origin":[0,0,10],"direction":[1,0,0],"reach":300,"detect":"beam","threshold":50},
				{"type":"distanceSensor","id":"height","origin":[100,0,70],"min":30,"reach":100,"surface":70,"threshold":50}],
			"transport":[{"id":"top","static":true,"path":{"line":{"from":[0,0,0],"to":[300,0,0]}}}],
			"actions":[{"id":"at100","type":"placeWorkpiece","transport":"top","at":100},{"id":"at200","type":"placeWorkpiece","transport":"top","at":200},
				{"id":"clear","type":"clearTransport","transport":"top"}]}`)},
	}, testLayer, forms, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return New(plan)
}

// put places a workpiece of a kind by an action, upside down with a trailing "!", and gives
// its index.
func put(t *testing.T, p *Plant, action, kind string) int {
	t.Helper()
	upside := strings.HasSuffix(kind, "!")
	args := map[string]string{"kind": strings.TrimSuffix(kind, "!")}
	if upside {
		args["upsideDown"] = "true"
	}
	if err := p.RunAction(action, args); err != nil {
		t.Fatal(err)
	}
	p.updateSensors(0)
	return len(p.parts) - 1
}

// at is where a workpiece is along its transport, to the nearest 0.01 mm.
func at(p *Plant, i int) float64 { return math.Round(p.parts[i].s*100) / 100 }

// sensorOn tells whether a sensor of the table sees something.
func sensorOn(t *testing.T, p *Plant, id string) bool {
	t.Helper()
	for _, s := range p.plan.Sensors {
		if s.Name == "table."+id {
			return p.v[s.Detected] > 0.5
		}
	}
	t.Fatalf("no sensor %s", id)
	return false
}

// A kind is as wide as its own outline: pegs 20 mm across queue up 20 mm apart at an end
// stop, and a shell 40 mm across stops 30 mm behind a peg.
func TestAKindIsAsWideAsItsOutline(t *testing.T) {
	p := bench(t)
	first := put(t, p, "tall.middle", "peg")
	second := put(t, p, "tall.start", "peg")
	run(p, 4, plcio.Image{})
	if r := p.footOf(&p.parts[first]).r; r != 10 {
		t.Errorf("a peg's footprint is 10 mm in radius, not %v", r)
	}
	if at(p, first) != 280 || at(p, second) != 260 {
		t.Errorf("pegs stop at 280 and 260 mm, not %v and %v", at(p, first), at(p, second))
	}
	third := put(t, p, "tall.start", "shell")
	run(p, 4, plcio.Image{})
	if at(p, third) != 230 {
		t.Errorf("a shell stops 30 mm behind a peg, at 230 mm, not %v", at(p, third))
	}
}

// A workpiece meets an end stop where both are: a lid, narrower below, runs 3 mm further
// against a stop only 4 mm high than against a tall one, which its wide top meets. Upside
// down, its wide top is below, and it meets the low stop with that.
func TestAWorkpieceMeetsAStopByItsShape(t *testing.T) {
	p := bench(t)
	tall := put(t, p, "tall.start", "lid")
	low := put(t, p, "low.start", "lid")
	run(p, 4, plcio.Image{})
	if at(p, tall) != 270 || at(p, low) != 273 {
		t.Errorf("a lid stops at 270 mm at a tall stop and at 273 mm at a low one, not %v and %v", at(p, tall), at(p, low))
	}
	p = bench(t)
	turned := put(t, p, "low.start", "lid!")
	run(p, 4, plcio.Image{})
	if at(p, turned) != 270 {
		t.Errorf("upside down, it meets the low stop at 270 mm, not %v", at(p, turned))
	}
}

// Workpieces meet each other by their shapes too: two lids that stand the same way up meet
// with their wide tops, 40 mm apart, but one upside down beside one upright meet where each
// is 20 mm wide and the other 17 mm, 37 mm apart, unless one tumbles. A peg meets a bead
// where the bead bulges.
func TestWorkpiecesMeetByTheirShapes(t *testing.T) {
	p := bench(t)
	a, b := put(t, p, "table.at100", "lid"), put(t, p, "table.at200", "lid")
	p.parts[b].s = 137.5
	if g := p.partsGap(&p.parts[a], &p.parts[b]); !near(g, -2.5) {
		t.Errorf("two upright lids 37.5 mm apart are 2.5 mm into each other, not %v", g)
	}
	p.parts[b].upsideDown = true
	if g := p.partsGap(&p.parts[a], &p.parts[b]); !near(g, 0.5) {
		t.Errorf("with one upside down they are 0.5 mm apart, not %v", g)
	}
	if r := p.sideReach(&p.parts[a], &p.parts[b]); !near(r, 37) {
		t.Errorf("on a belt they come as near as 37 mm, not %v", r)
	}
	p.parts[b].fall = &fall{at: p.world(&p.parts[b]), tumbled: 0.3}
	if r := p.sideReach(&p.parts[a], &p.parts[b]); !near(r, 40) {
		t.Errorf("one that tumbles does not stand upright, and counts as wide as it is anywhere, 40 mm, not %v", r)
	}
	p = bench(t)
	bead, peg := put(t, p, "table.at100", "bead"), put(t, p, "table.at200", "peg")
	if r := p.sideReach(&p.parts[bead], &p.parts[peg]); !near(r, 30) {
		t.Errorf("a peg meets a bead where it is widest, halfway up, 30 mm from its middle, not %v", r)
	}
}

// A diffuse sensor sees the first surface its beam meets, by that body's material: the dark
// shell at its height, and the bright lid on top of it above the shell. A beam beside a
// narrow part passes it, and a through-beam counts the light through all it crosses.
func TestABeamSeesWhatItMeetsByItsShapeAndMaterial(t *testing.T) {
	p := bench(t)
	shell := put(t, p, "table.at100", "shell")
	if sensorOn(t, p, "low") || sensorOn(t, p, "high") {
		t.Error("a dark shell sends back too little light, and the high beam passes over it")
	}
	if !sensorOn(t, p, "beside") {
		t.Error("the beam 18.5 mm beside its middle meets a shell 20 mm wide")
	}
	p.parts[shell].loads = []load{{kind: "lid", off: model.Point{Z: 19}, dir: model.Point{X: 1}}}
	p.updateSensors(0)
	if sensorOn(t, p, "low") || !sensorOn(t, p, "high") {
		t.Error("with a lid on it, the high beam sees the bright lid, and the low one still the dark shell")
	}
	p.RunAction("table.clear", nil)
	put(t, p, "table.at100", "lid")
	if sensorOn(t, p, "beside") {
		t.Error("the beam 18.5 mm beside a lid's middle at 3 mm high passes its narrow part")
	}
	if !sensorOn(t, p, "low") {
		t.Error("a bright lid on its own is seen")
	}
	p.RunAction("table.clear", nil)
	put(t, p, "table.at100", "glass")
	if sensorOn(t, p, "through") {
		t.Error("one glass lets 60 % through, more than the threshold of 50 %")
	}
	put(t, p, "table.at200", "glass")
	if !sensorOn(t, p, "through") {
		t.Error("two glasses let 36 % through, less than the threshold")
	}
}

// A distance sensor sees the level of what was filled into a workpiece, as the 3D view
// draws it: 2 mm a coin over its floor, up to just below its rim, and nothing of it while
// the workpiece lies upside down.
func TestADistanceSensorSeesTheLevelOfContents(t *testing.T) {
	p := bench(t)
	reading := func() float64 { return p.v[p.plan.Distances[0].Distance] }
	shell := &p.parts[put(t, p, "table.at100", "shell")]
	if !near(reading(), 67) {
		t.Errorf("an empty shell shows its floor, 67 mm away, not %v", reading())
	}
	shell.marks = map[string]float64{"coins": 3}
	p.updateSensors(0)
	if !near(reading(), 61) {
		t.Errorf("3 coins stand 6 mm over the floor, 61 mm away, not %v", reading())
	}
	shell.marks["coins"] = 20
	p.updateSensors(0)
	if !near(reading(), 45.5) {
		t.Errorf("filled up, they stand 0.5 mm below the rim, 45.5 mm away, not %v", reading())
	}
	shell.upsideDown = true
	p.updateSensors(0)
	if !near(reading(), 45) {
		t.Errorf("upside down, its bottom is seen, 45 mm away, not %v", reading())
	}
	if math.IsNaN(reading()) {
		t.Fatal("no reading")
	}
}

// A round workpiece meets a tilted box, such as the rail of a slide that leans down from a
// belt, by their true shapes, not by the box around the workpiece: beside the box's corner it
// is as far from it as the nearest point of the box at the workpiece's heights, and overlaps
// it where that point is inside.
func TestARoundWorkpieceMeetsATiltedBoxByItsShape(t *testing.T) {
	bundle, err := model.NewLibrary(fstest.MapFS{
		"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-forms","modules":[
			{"id":"table","module":"table"},{"id":"rail","module":"rail","at":[25,30,0]}]}`)},
		"modules/table/module.json": {Data: []byte(`{"format":2,"id":"table","version":1,"name":"Table",
			"transport":[{"id":"top","static":true,"width":200,"path":{"line":{"from":[-100,0,0],"to":[100,0,0]}}}],
			"actions":[{"id":"put","type":"placeWorkpiece","transport":"top","at":100}]}`)},
		"modules/rail/module.json": {Data: []byte(`{"format":2,"id":"rail","version":1,"name":"Rail",
			"model":[{"name":"tilt","rotation":[-22,0,0]}],
			"devices":[{"type":"solid","id":"rail","label":"Rail","node":"tilt","box":{"from":[0,0,-8],"to":[8,200,8]}}]}`)},
	}, forms, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	p := New(plan)
	i := put(t, p, "table.put", "shell")
	rail := &plan.Solids[solidNamed(plan, "rail.rail")]
	// The box as points 0.25 mm apart, near the corner the workpiece comes to.
	var points []model.Point
	for x := 0.0; x <= 8; x += 0.25 {
		for y := 0.0; y <= 40; y += 0.25 {
			for z := -8.0; z <= 8; z += 0.25 {
				points = append(points, rail.Chain.Apply(model.Point{X: x, Y: y, Z: z}, p.v))
			}
		}
	}
	for x := 0.0; x <= 20; x += 2.5 {
		for y := 0.0; y <= 25; y += 2.5 {
			w := &p.parts[i]
			w.s, w.across = 100+x, y
			c := p.world(w)
			want := math.Inf(1)
			for _, q := range points {
				if q.Z >= c.Z && q.Z <= c.Z+25 {
					want = math.Min(want, math.Hypot(q.X-c.X, q.Y-c.Y)-20)
				}
			}
			// Deep in, how far it overlaps is the lesser of sideways and up and down, as for any box.
			// Clearly apart, it may say less than the true distance, but never that they touch.
			got := p.gapOf(rail, w)
			switch {
			case want > 5 && (got < 5 || got > want+0.5),
				want > -5 && want <= 5 && math.Abs(got-want) > 0.5,
				want <= -5 && got > -5:
				t.Errorf("at (%.1f, %.1f) it is %.2f mm from the rail, not %.2f", c.X, c.Y, want, got)
			}
		}
	}
}

// A round workpiece on a chute meets the chute's rails, which lean with it, by their true
// shapes, upright in its own frame: 1 mm from rails 1 mm clear of it on each side, on a chute
// straight or turned 45°, and it slides down between them.
func TestAWorkpieceSlidesBetweenTheRailsOfAChute(t *testing.T) {
	for _, turn := range []float64{0, 45} {
		bundle, err := model.NewLibrary(fstest.MapFS{
			"stations/s/station.json": {Data: []byte(`{"format":5,"id":"s","name":"S","workpieces":"test-forms","modules":[
				{"id":"chute","module":"chute","rotateZ":` + strconv.FormatFloat(turn, 'f', -1, 64) + `}]}`)},
			"modules/chute/module.json": {Data: []byte(`{"format":2,"id":"chute","version":1,"name":"Chute",
				"model":[{"name":"tilt","position":[0,0,100],"rotation":[0,26.565,0]}],
				"transport":[{"id":"slide","speed":100,"path":{"line":{"from":[0,0,100],"to":[200,0,0]}}}],
				"devices":[{"type":"solid","id":"left","label":"Left rail","node":"tilt","box":{"from":[-10,21,-5],"to":[230,29,15]}},
					{"type":"solid","id":"right","label":"Right rail","node":"tilt","box":{"from":[-10,-29,-5],"to":[230,-21,15]}}],
				"actions":[{"id":"put","type":"placeWorkpiece","transport":"slide","at":20}]}`)},
		}, forms, catalog.Base).Load("s")
		if err != nil {
			t.Fatal(err)
		}
		plan, err := bundle.Resolve(nil)
		if err != nil {
			t.Fatal(err)
		}
		p := New(plan)
		i := put(t, p, "chute.put", "shell")
		for _, rail := range []string{"chute.left", "chute.right"} {
			if gap := p.gapOf(&plan.Solids[solidNamed(plan, rail)], &p.parts[i]); math.Abs(gap-1) > 0.1 {
				t.Errorf("turned %v°, it is 1 mm from %s, not %.2f", turn, rail, gap)
			}
		}
		run(p, 3, plcio.Image{})
		if end := plan.Segments[0].Length; p.parts[i].s < end-1 || len(p.Hits()) > 0 {
			t.Errorf("turned %v°, it slides to the end of the chute, %.0f mm, not %.1f: %v", turn, end, p.parts[i].s, p.Hits())
		}
	}
}

// The cross-section of a box at the height of its highest corner is that corner alone, which
// has no inside: a point beside it is as far from it as it is from the corner.
func TestACornerOfABoxHasNoInside(t *testing.T) {
	b := box{model.Point{}, model.Point{X: 10, Z: 5}, model.Point{Y: 10, Z: 1}, model.Point{X: -5, Z: 10}}
	top := b.corners()[7]
	if got, want := sliceGap(b, top.Z, model.Point{X: top.X + 3, Y: top.Y + 4}), 5.0; math.Abs(got-want) > 1e-9 {
		t.Errorf("a point 5 mm from the top corner is %v from it", got)
	}
}
