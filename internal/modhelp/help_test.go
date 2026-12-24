package modhelp

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/model"
)

func library() *model.Library { return model.NewLibrary(catalog.Reference, catalog.Base) }

// preview is a built-in module on its own, as the library opens it.
func preview(t *testing.T, id string) *model.Bundle {
	t.Helper()
	lib := library()
	for _, e := range lib.Entries() {
		if e.ID == id && e.Level != model.LevelStation && e.Level != model.LevelPart {
			b, err := lib.Preview(e.Level, e.Ref)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
	}
	t.Fatalf("there is no module %s", id)
	return nil
}

func helpOf(t *testing.T, b *model.Bundle) *Help {
	t.Helper()
	h, err := Make(b)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func (h *Help) part(t *testing.T, name string) *Part {
	t.Helper()
	var names []string
	for i := range h.Parts {
		if h.Parts[i].Name == name {
			return &h.Parts[i]
		}
		names = append(names, h.Parts[i].Name)
	}
	t.Fatalf("no part %q in %q", name, names)
	return nil
}

// rows are the lines of a table, as "1 0: down".
func (p *Part) rows() []string {
	var out []string
	if p.Table != nil {
		for _, r := range p.Table.Rows {
			out = append(out, strings.Join(r.Values, " ")+": "+r.Text)
		}
	}
	return out
}

func (p *Part) pins() []string {
	var out []string
	for _, s := range p.Signals {
		out = append(out, s.Pin)
	}
	return out
}

func same(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got %q\nwant %q", what, got, want)
	}
}

// The table of a press with two coils says what each combination of them does, as it was seen to
// do when it was tried, and its diagram and example use the signals that change on the way.
func TestThePressSaysWhatItsCoilsDoTogether(t *testing.T) {
	ram := helpOf(t, preview(t, "press")).part(t, "Ram")
	same(t, "pins", ram.Table.Pins, []string{"W.down", "W.up"})
	same(t, "rows", ram.rows(), []string{"0 0: nowhere: it stops where it is", "0 1: up", "1 0: down", "1 1: nowhere: it stops where it is"})
	if ram.Diagram == nil || !strings.Contains(ram.Diagram.Caption, "Down in 0.75 s") {
		t.Errorf("the diagram is %+v", ram.Diagram)
	}
	if !strings.Contains(ram.Code, "{W.down} := TRUE;") || !strings.Contains(ram.Code, "IF {W.bottom} THEN") {
		t.Errorf("the example is\n%s", ram.Code)
	}
}

// A cylinder with a spring, one that stays as it was sent and one that turns a part are each told
// apart by how they moved.
func TestValvesAreToldApartByHowTheyMove(t *testing.T) {
	h := helpOf(t, preview(t, "lid-placer"))
	same(t, "arm", h.part(t, "Arm").rows(), []string{"0 0: where it was sent last", "0 1: back", "1 0: by 180°", "1 1: where it was sent last"})
	same(t, "lift", h.part(t, "Lift").rows(), []string{"0: up", "1: down"})
	if notes := h.part(t, "Arm").Notes; !slices.Contains(notes, "A short pulse is enough to send it all the way.") {
		t.Errorf("the arm's notes are %q", notes)
	}
}

// A belt with two directions and a creep speed stands with both directions on, and a signal that
// makes no difference in a line is a dash there.
func TestSignalsThatMakeNoDifferenceAreADash(t *testing.T) {
	dial := helpOf(t, preview(t, "index-table")).part(t, "Dial")
	same(t, "rows", dial.rows(), []string{"0 0 –: not at all", "0 1 0: back, at 60 °/s", "0 1 1: back, at 30 °/s", "1 0 0: on, at 60 °/s", "1 0 1: on, at 30 °/s", "1 1 –: not at all"})
}

// An axis with fixed positions lists them by their bits, the highest first, and says which
// number is none.
func TestAnAxisListsItsPositions(t *testing.T) {
	h := helpOf(t, preview(t, "xyz-gantry"))
	bridge := h.part(t, "Bridge")
	same(t, "pins", bridge.Table.Pins, []string{"W.xRecord1", "W.xRecord0"})
	same(t, "rows", bridge.rows(), []string{"0 0: 0 · 0 mm", "0 1: 1 · 800 mm", "1 0: 2 · 1600 mm", "1 1: nowhere: it stands still"})
	if !strings.HasPrefix(bridge.Diagram.Caption, "1 0 drives to position 2. 1 1 is no position") {
		t.Errorf("the caption is %q", bridge.Diagram.Caption)
	}
	h.part(t, "Mast")
	h.part(t, "Suction frame")
}

// What the notes on an axis say is so, whatever the engine becomes: it reads the bits only as go
// comes on, finishes its way without go, is still done just after go, and stays done where a
// number is no position.
func TestTheNotesOnAnAxisAreTrue(t *testing.T) {
	b := preview(t, "xyz-gantry")
	notes := strings.Join(helpOf(t, b).part(t, "Bridge").Notes, "\n")
	for _, want := range []string{
		"It reads the bits only as {W.xGo} comes on.",
		"It finishes its way, even if {W.xGo} goes off.",
		"Just after {W.xGo}, {W.xDone} is still on.",
		"1 1 is no position here, but {W.xDone} stays on.",
	} {
		if !strings.Contains(notes, want) {
			t.Errorf("no note %q in\n%s", want, notes)
		}
	}
	e, err := engine.NewPreview(b)
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]int{}
	for _, c := range e.Scene().Instances[0].Connectors {
		for _, p := range c.Pins {
			states[p.Pin] = p.State
		}
	}
	set := func(pin string, on bool) {
		if err := e.SetPin(states[pin], on); err != nil {
			t.Fatal(err)
		}
	}
	on := func(pin string) bool { return e.States()[states[pin]] >= 0.5 }
	at := func() float64 { return e.States()[e.Plan().Axes[0].Position] }
	e.Advance(200 * time.Millisecond)
	set("xRecord1", true)
	e.Advance(500 * time.Millisecond)
	if at() > 0.001 {
		t.Error("it left without go")
	}
	set("xGo", true)
	if !on("xDone") {
		t.Error("done is off before the module could see go")
	}
	e.Advance(300 * time.Millisecond)
	set("xGo", false)
	set("xRecord1", false)
	e.Advance(6 * time.Second)
	if at() < 0.999 {
		t.Errorf("it did not finish its way to 1600 mm, but stands at %.0f mm", at()*1600)
	}
	set("xRecord0", true)
	set("xRecord1", true)
	set("xGo", true)
	e.Advance(2 * time.Second)
	if at() < 0.999 || !on("xDone") {
		t.Errorf("no position: it stands at %.0f mm, done %v", at()*1600, on("xDone"))
	}
}

// The signals of a contained module are under its name, though the module around it only has
// pins on a plug for them, and one that needs a workpiece to come on is said to.
func TestContainedModulesAreParts(t *testing.T) {
	h := helpOf(t, preview(t, "pallet-conveyor"))
	same(t, "stop", h.part(t, "Pallet stop").pins(), []string{"X1.I3", "X1.Q1"})
	clamp := h.part(t, "Pallet clamp")
	if !slices.Contains(clamp.Notes, "Without a workpiece, {X1.I4} does not come on.") {
		t.Errorf("the clamp's notes are %q", clamp.Notes)
	}
}

// A lift on a carriage has its own signals, though a stop at one place of the carriage changes
// how far down it goes, and the carriage has only those that move it.
func TestALiftOnACarriageHasItsOwnSignals(t *testing.T) {
	h := helpOf(t, preview(t, "cup-tipper"))
	same(t, "carriage", h.part(t, "Carriage").pins(), []string{"W.record0", "W.record1", "W.go", "W.done"})
	same(t, "lift", h.part(t, "Lift").pins(), []string{"W.down", "W.up", "W.lowered"})
	if text := strings.Join(h.part(t, "Turning").Text, " "); !strings.Contains(text, "turns it by 180° in 0.75 s") {
		t.Errorf("a cylinder that turns something says %q", text)
	}
}

// A sensor says which workpieces it sees, tried with each of them, held where it can see them.
func TestASensorSaysWhatItSees(t *testing.T) {
	colours := helpOf(t, preview(t, "colour-sensor")).part(t, "Sensors")
	for _, s := range colours.Signals {
		if s.Pin == "W.red" && !strings.HasPrefix(s.Note, "On for red lid.") {
			t.Errorf("red says %q", s.Note)
		}
	}
	feeder := helpOf(t, preview(t, "bushing-feeder")).part(t, "Sensor")
	for _, row := range feeder.rows() {
		if strings.HasPrefix(row, "0:") && strings.Contains(row, "bushing,") {
			t.Errorf("the sensor for bushings does not see one: %q", row)
		}
	}
	beam := helpOf(t, preview(t, "photo-sensor")).part(t, "Sensor")
	same(t, "beam", beam.rows(), []string{"0 1: nothing", "1 0: any workpiece"})
}

// A module in a station is told of with the settings it has there.
func TestAModuleInAStationHasItsSettings(t *testing.T) {
	b, err := library().Load("pallet-loading")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := b.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	alone, err := b.Alone(plan, "gantry")
	if err != nil {
		t.Fatal(err)
	}
	same(t, "bridge", helpOf(t, alone).part(t, "Bridge").rows(), []string{"0 0: 0 · 1500 mm", "0 1: 1 · 100 mm", "1 0: 2 · 700 mm", "1 1: nowhere: it stands still"})
	if _, err := b.Alone(plan, "nobody"); err == nil {
		t.Error("a module that is not there has help")
	}
}

// Doing the steps of a diagram again gives the same diagram, which the library's Show me counts
// on.
func TestTheStepsOfADiagramGiveItAgain(t *testing.T) {
	b := preview(t, "press")
	d := helpOf(t, b).part(t, "Ram").Diagram
	e, err := engine.NewPreview(b)
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]int{}
	for _, p := range e.Scene().Instances[0].Connectors[0].Pins {
		states["W."+p.Pin] = p.State
	}
	steps := d.Steps
	value := func(points [][2]float64, at float64) (v float64) {
		for _, p := range points {
			if p[0] <= at {
				v = p[1]
			}
		}
		return v
	}
	for now := 0.0; now < d.Span; now += 0.01 {
		for len(steps) > 0 && steps[0].At <= now {
			for pin, on := range steps[0].Set {
				if err := e.SetPin(states[pin], on); err != nil {
					t.Fatal(err)
				}
			}
			steps = steps[1:]
		}
		e.Advance(10 * time.Millisecond)
		for _, r := range d.Rows {
			// Either side of an edge may come a moment sooner or later.
			if r.Level || value(r.Points, now-0.05) != value(r.Points, now+0.05) {
				continue
			}
			if got := e.States()[states[r.Pin]]; got != value(r.Points, now) {
				t.Fatalf("%s is %v after %.2f s, and %v in the diagram", r.Pin, got, now, value(r.Points, now))
			}
		}
	}
}

var token = regexp.MustCompile(`\{([^{}]+)\}`)

// Every built-in module that has signals has help, in which each signal is in one part, each name
// in a text is one of its part's signals, and each table and diagram can be drawn.
func TestEveryBuiltInModuleHasHelp(t *testing.T) {
	lib := library()
	for _, entry := range lib.Entries() {
		if entry.Level == model.LevelStation || entry.Level == model.LevelPart {
			continue
		}
		t.Run(entry.ID, func(t *testing.T) {
			t.Parallel()
			b, err := library().Preview(entry.Level, entry.Ref)
			if err != nil {
				t.Fatal(err)
			}
			h := helpOf(t, b)
			seen, names := map[string]bool{}, map[string]bool{}
			for _, p := range h.Parts {
				if p.Name == "" || names[p.Name] || p.Name != strings.TrimSpace(p.Name) {
					t.Errorf("a part is called %q", p.Name)
				}
				names[p.Name] = true
				for _, pin := range p.pins() {
					// The page about several parts repeats the signals of those it is about.
					if p.Name == all {
						continue
					}
					if seen[pin] {
						t.Errorf("%s is in two parts", pin)
					}
					seen[pin] = true
				}
				named := []string{}
				for _, text := range append(slices.Clone(p.Notes), p.Code) {
					for _, m := range token.FindAllStringSubmatch(text, -1) {
						named = append(named, m[1])
					}
				}
				if p.Table != nil {
					named = append(named, p.Table.Pins...)
					for _, r := range p.Table.Rows {
						if len(r.Values) != len(p.Table.Pins) || r.Text == "" {
							t.Errorf("%s: a line of the table is %+v", p.Name, r)
						}
					}
				}
				if d := p.Diagram; d != nil {
					if d.Span <= 0 || len(d.Rows) < 2 || d.Caption == "" || len(d.Steps) == 0 {
						t.Errorf("%s: the diagram is %+v", p.Name, d)
					}
					for _, r := range d.Rows {
						if r.Pin != "" {
							named = append(named, r.Pin)
						}
						for i, at := range r.Points {
							if i > 0 && at[0] < r.Points[i-1][0] || at[0] > d.Span {
								t.Errorf("%s: the times of %s%s are %v", p.Name, r.Pin, r.Label, r.Points)
								break
							}
						}
					}
				}
				for _, name := range named {
					if !slices.Contains(p.pins(), name) {
						t.Errorf("%s names %s, which is not one of its signals", p.Name, name)
					}
				}
			}
		})
	}
}
