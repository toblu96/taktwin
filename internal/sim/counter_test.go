package sim

import (
	"math"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
)

// sorter is the parcel sorting station, whose PLC counts the sorting belt's encoder with a
// fast counter at %ID16.
func sorter(t *testing.T) (*Plant, *model.Plan) {
	t.Helper()
	bundle, err := model.NewLibrary(catalog.Reference, catalog.Base).Load("parcel-sorting")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := bundle.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return New(plan), plan
}

// count is what the PLC reads from the fast counter.
func count(p *Plant) int32 {
	in := p.Inputs()
	return int32(in.Raw(plcio.Address{Input: true, Size: plcio.SizeDouble, Byte: 16}))
}

// A fast counter counts each edge of the encoder's two tracks as the belt runs, four counts
// a pulse, in every step of the simulation, and the PLC reads the count from its image.
func TestAFastCounterCountsTheEncoderAsTheBeltRuns(t *testing.T) {
	p, plan := sorter(t)
	run, ok := plan.PLCOutput("M2")
	if !ok {
		t.Fatal("the station has an output M2, which runs the sorting belt")
	}
	var out plcio.Image
	out.Set(run, true)
	for range int(3 / dt) {
		p.Step(dt, out)
	}
	pulses := state(t, p, plan, "sorter.encoder.count")
	if pulses < 5 {
		t.Fatalf("the belt runs some pulses in 3 s: %v", pulses)
	}
	if c := float64(count(p)); math.Abs(c-4*pulses) > 4 {
		t.Errorf("four counts a pulse: %v counts for %v pulses", c, pulses)
	}
	if c := state(t, p, plan, "cabinet.counter1"); c != float64(count(p)) {
		t.Errorf("the image holds the count: %v and %v", c, count(p))
	}
}

// Run backward, the tracks come the other way round, B ahead of A, and the counter counts
// down; a step skipped, both tracks changing at once, counts neither way.
func TestAFastCounterCountsDownBackward(t *testing.T) {
	p, plan := sorter(t)
	c := &plan.PLCCounters[0]
	tracks := func(a, b bool) {
		p.v[c.A], p.v[c.B] = b2f(a), b2f(b)
		p.updateCounters()
	}
	start := p.v[c.State]
	// Backward from A alone: neither, then B alone, then both, then A alone again.
	for range 3 {
		tracks(false, false)
		tracks(false, true)
		tracks(true, true)
		tracks(true, false)
	}
	if got := p.v[c.State] - start; got != -12 {
		t.Errorf("three pulses backward count -12: %v", got)
	}
	before := p.v[c.State]
	tracks(false, true)
	if p.v[c.State] != before {
		t.Errorf("a skipped step counts neither way: %v to %v", before, p.v[c.State])
	}
}

// A fast counter needs a station of format 7, a double word of the inputs that nothing else
// uses, and inputs on a PLC connector.
func TestAFastCounterIsCheckedAsTheStationLoads(t *testing.T) {
	for name, tc := range map[string]struct {
		format  int
		counter model.PLCCounterDef
		want    string
	}{
		"old format":   {6, model.PLCCounterDef{Address: "%ID16", A: "%IX0.1", B: "%IX0.2"}, "fast counters need station format 7"},
		"word":         {7, model.PLCCounterDef{Address: "%IW16", A: "%IX0.1"}, "takes a double word of the inputs"},
		"output":       {7, model.PLCCounterDef{Address: "%QD16", A: "%IX0.1"}, "takes a double word of the inputs"},
		"bits":         {7, model.PLCCounterDef{Address: "%ID4", A: "%IX0.1"}, "which a connector uses for bits"},
		"analogue":     {7, model.PLCCounterDef{Address: "%ID12", A: "%IX0.1"}, "overlaps the analogue channel"},
		"outside":      {7, model.PLCCounterDef{Address: "%ID18", A: "%IX0.1"}, "outside the image of 20 bytes"},
		"not an input": {7, model.PLCCounterDef{Address: "%ID16", A: "%QX0.1"}, "counts an input bit"},
	} {
		t.Run(name, func(t *testing.T) {
			bundle, err := model.NewLibrary(catalog.Reference, catalog.Base).Load("parcel-sorting")
			if err != nil {
				t.Fatal(err)
			}
			bundle.Station.Format = tc.format
			bundle.Station.PLC.Counters = []model.PLCCounterDef{tc.counter}
			bundle.Station.PLC.Signals = nil
			_, err = bundle.Resolve(nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want an error with %q, got %v", tc.want, err)
			}
		})
	}
}
