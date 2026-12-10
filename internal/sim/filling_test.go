package sim

import (
	"encoding/json"
	"io/fs"
	"math"
	"testing"
	"testing/fstest"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// fillingLine is the reference filling line, with the addresses of its signals by name.
func fillingLine(t *testing.T) (*Plant, *model.Plan, map[string]plcio.Addr) {
	t.Helper()
	data, err := fs.ReadFile(catalog.Reference, "stations/filling-line/station.json")
	if err != nil {
		t.Fatal(err)
	}
	var station map[string]any
	if err := json.Unmarshal(data, &station); err != nil {
		t.Fatal(err)
	}
	signals := map[string]plcio.Addr{}
	for _, sig := range station["plc"].(map[string]any)["signals"].([]any) {
		sig := sig.(map[string]any)
		if a, err := plcio.ParseAddress(sig["address"].(string)); err == nil {
			if at, ok := a.InImage(); ok && a.IsBit() {
				signals[sig["name"].(string)] = at
			}
		}
	}
	station["id"] = "s"
	data, _ = json.Marshal(station)
	bundle, err := model.NewLibrary(fstest.MapFS{"stations/s/station.json": {Data: data}}, catalog.Reference, catalog.Base).Load("s")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return New(plan), plan, signals
}

// The filling line works as its modules say, switched by hand: the separator lets one cup
// go at a time, the weighing belt carries it to the filler's stop, the two valves fill it to
// 200 g by the load cell, the level sensor sees the juice through its wall, the lid placer
// puts a white lid onto it, the colour sensor sees white, the press snaps the lid on and the
// cup is taken off at the end; a second cup that the reject gate steers off lands in the bin.
func TestTheFillingLineFillsLidsAndSortsCups(t *testing.T) {
	p, plan, signals := fillingLine(t)
	var out plcio.Image
	addr := func(name string) plcio.Addr {
		t.Helper()
		a, ok := signals[name]
		if !ok {
			t.Fatalf("no signal %s", name)
		}
		return a
	}
	// get reads an input by its signal's name, or else a state of the station.
	get := func(name string) float64 {
		t.Helper()
		if a, ok := signals[name]; ok {
			return b2f(p.Inputs().Get(a))
		}
		return state(t, p, plan, name)
	}
	on := func(name string, v bool) { out.Set(addr(name), v) }
	seen := map[string]bool{}
	watch := []string{"B8", "B10", "B7"}
	// run steps the line until done, for at most within seconds, and fails on a hit.
	run := func(what string, within float64, done func() bool) bool {
		t.Helper()
		for k := 0.0; k < within-dt/2; k += dt {
			if done() {
				return true
			}
			p.Step(dt, out)
			for _, w := range watch {
				seen[w] = seen[w] || get(w) >= 0.5
			}
			if hits := p.Hits(); len(hits) > 0 {
				t.Fatalf("%s: %v", what, hits)
			}
		}
		return done()
	}
	until := func(what string, within float64, done func() bool) {
		t.Helper()
		if !run(what, within, done) {
			t.Fatalf("%s: not within %v s; cups %+v", what, within, p.Workpieces())
		}
	}
	hold := func(seconds float64) { run("waiting", seconds, func() bool { return false }) }
	for range 2 {
		put(t, p, "infeed.put", "cup")
		on("M1", true)
		hold(1)
	}
	on("M1", true)
	on("M2", true)
	on("M3", true)
	until("the first cup waits at the separator", 10, func() bool { return get("B1") == 1 })
	hold(1)

	release := func() {
		t.Helper()
		on("Y1", true)
		until("the separator lets the first cup go", 3, func() bool { return get("B1") == 0 })
		hold(0.3)
		on("Y1", false)
	}
	fill := func(grams float64) {
		t.Helper()
		until("the cup stops at the filler", 10, func() bool { return get("B2") == 1 })
		hold(0.5)
		tare := get("filler.scale.mass")
		if math.Abs(tare-9) > 0.01 {
			t.Errorf("the empty cup weighs 9 g, not %v", tare)
		}
		on("Y3", true)
		until("the nozzle goes down", 2, func() bool { return get("S12") == 1 })
		on("Y4", true)
		until("the large valve fills", 10, func() bool { return get("filler.scale.mass")-tare >= grams-15 })
		on("Y4", false)
		on("Y5", true)
		until("the small valve fills the rest", 10, func() bool { return get("filler.scale.mass")-tare >= grams })
		on("Y5", false)
		on("Y3", false)
		until("the nozzle goes up", 2, func() bool { return get("S11") == 1 })
		if net := get("filler.scale.mass") - tare; math.Abs(net-grams) > 0.1 {
			t.Errorf("filled %v g, not %v", net, grams)
		}
		on("Y2", true)
		until("the cup leaves the filler", 5, func() bool { return get("B2") == 0 })
		hold(1)
		on("Y2", false)
	}

	release()
	fill(200)
	until("the cup passes the level sensor", 10, func() bool { return seen["B7"] })
	until("and has gone by", 5, func() bool { return get("B7") == 0 })
	if !seen["B8"] {
		t.Error("the level sensor sees 200 g of juice through the wall")
	}
	until("the cup waits at the lid placer", 10, func() bool { return get("B6") == 1 })

	// The lid placer takes a white lid and puts it onto the cup.
	for range 2 {
		put(t, p, "placer.fill", "lid-white")
		hold(0.5)
	}
	on("Y10", true)
	until("the slider pushes a lid out", 3, func() bool { return get("S21") == 1 })
	if get("B4") != 1 {
		t.Error("the sensor under the pick plate sees the lid")
	}
	on("Y10", false)
	until("the slider goes back", 3, func() bool { return get("S16") == 1 })
	on("Y8", true)
	on("Y9", true)
	until("the cup holds the lid", 3, func() bool { return get("B3") == 1 })
	on("Y8", false)
	until("it lifts the lid", 3, func() bool { return get("S15") == 1 })
	on("Y6", true)
	until("it swings over the belt", 3, func() bool { return get("S13") == 1 })
	on("Y6", false)
	on("Y8", true)
	hold(0.6)
	on("Y9", false)
	hold(0.2)
	on("Y8", false)
	until("it goes up without the lid", 3, func() bool { return get("S15") == 1 })
	if ws := p.Workpieces(); len(ws) == 0 || len(ws[0].Loads) != 1 || ws[0].Loads[0].Kind != "lid-white" {
		t.Fatalf("the lid is on the cup: %+v", ws)
	}
	on("Y7", true)
	until("it swings back", 3, func() bool { return get("S14") == 1 })
	on("Y7", false)

	on("Y11", true)
	until("the cup leaves the lid placer", 3, func() bool { return get("B6") == 0 })
	hold(0.8)
	on("Y11", false)
	until("the cup waits at the press", 10, func() bool { return get("B13") == 1 })
	if !seen["B10"] {
		t.Error("the colour sensor sees the white lid")
	}
	on("Y12", true)
	until("the press presses", 3, func() bool { return get("B14") == 1 })
	hold(0.5)
	on("Y12", false)
	until("the pad goes up", 3, func() bool { return get("S17") == 1 })
	if ws := p.Workpieces(); ws[0].Loads[0].Bond != "fixed" {
		t.Errorf("the lid is snapped on: %+v", ws[0].Loads)
	}
	on("Y13", true)
	until("the cup leaves the press", 3, func() bool { return get("B13") == 0 })
	hold(0.8)
	on("Y13", false)
	until("the cup is taken off at the end", 15, func() bool { return get("main.out.count") == 1 })

	// The second cup, filled too little, goes off through the gate.
	release()
	fill(150)
	until("the cup passes the level sensor", 10, func() bool { return get("B7") == 1 })
	seen["B8"] = false
	until("and has gone by", 5, func() bool { return get("B7") == 0 })
	if seen["B8"] {
		t.Error("the level sensor does not see 150 g")
	}
	until("the cup waits at the lid placer", 10, func() bool { return get("B6") == 1 })
	on("Y11", true)
	hold(1.5)
	on("Y11", false)
	until("the cup waits at the press", 10, func() bool { return get("B13") == 1 })
	on("Y14", true)
	until("the gate swings in", 2, func() bool { return get("S19") == 1 })
	on("Y13", true)
	until("the gate steers the cup onto the reject lane", 15, func() bool { return get("rejects.taken.count") == 1 })
	if get("main.out.count") != 1 {
		t.Error("only the first cup reaches the end")
	}
}
