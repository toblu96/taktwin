package modhelp

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/st"
)

// withHelp is a built-in module as a teacher's own, with other help.
func withHelp(t *testing.T, id, help string) *Help {
	t.Helper()
	file := "modules/" + id + "/module.json"
	data, err := fs.ReadFile(catalog.Reference, file)
	if err != nil {
		t.Fatal(err)
	}
	var def map[string]json.RawMessage
	if err := json.Unmarshal(data, &def); err != nil {
		t.Fatal(err)
	}
	def["format"], def["help"] = json.RawMessage("4"), json.RawMessage(help)
	if data, err = json.Marshal(def); err != nil {
		t.Fatal(err)
	}
	lib := model.NewLibrary(fstest.MapFS{file: {Data: data}}, catalog.Reference, catalog.Base)
	b, err := lib.Preview(model.LevelModule, id)
	if err != nil {
		t.Fatal(err)
	}
	return helpOf(t, b)
}

func problems(h *Help) []string {
	var out []string
	for _, p := range h.Problems {
		out = append(out, p.Title+": "+p.Text)
	}
	return out
}

// TestEveryBuiltInModulesHelpHolds shows that what is written about the app's own modules is
// true: its tables name their signals, and its examples run.
func TestEveryBuiltInModulesHelpHolds(t *testing.T) {
	lib, written := library(), 0
	for _, e := range lib.Entries() {
		if e.Level != model.LevelModule && e.Level != model.LevelAccessory {
			continue
		}
		b, err := lib.Preview(e.Level, e.Ref)
		if err != nil {
			t.Fatal(err)
		}
		h := helpOf(t, b)
		if len(h.Problems) > 0 {
			t.Errorf("%s: %q", e.ID, problems(h))
		}
		for _, p := range h.Parts {
			written += len(p.Tables) + len(p.Examples)
		}
	}
	if written < 4 {
		t.Errorf("only %d tables and examples were found", written)
	}
}

// TestWhatIsWrittenStandsWithThePartItIsAbout shows that a table and an example come to the page
// of the part whose signals they name, in place of what the app worked out there, that a - is
// either, and that a note goes where the signal in it is.
func TestWhatIsWrittenStandsWithThePartItIsAbout(t *testing.T) {
	h := withHelp(t, "marking-laser", `{
		"tables": [{"title": "What it is at", "signals": ["busy", "done"], "rows": {"10": "marking", "-1": "marked"}}],
		"notes": ["Take {start} off."],
		"examples": [{"name": "Mark", "steps": [
			{"place": {"on": "mark", "kind": "housing"}},
			{"say": "Mark it", "set": {"start": true}, "until": {"done": true}, "for": 0.3}
		]}]
	}`)
	if len(h.Problems) > 0 {
		t.Fatalf("problems: %q", problems(h))
	}
	p := h.part(t, "Laser")
	if len(p.Tables) != 1 || len(p.Examples) != 1 || p.Table != nil || p.Diagram != nil || p.Code != "" {
		t.Fatalf("the laser has %d tables and %d examples, worked out: %v %v %q", len(p.Tables), len(p.Examples), p.Table, p.Diagram, p.Code)
	}
	var rows []string
	for _, r := range p.Tables[0].Rows {
		rows = append(rows, strings.Join(r.Values, " ")+": "+r.Text)
	}
	same(t, "rows", rows, []string{"1 0: marking", "– 1: marked"})
	if !slices.Contains(p.Notes, "Take {W.start} off.") {
		t.Errorf("notes %q", p.Notes)
	}
	x := p.Examples[0]
	var pins []string
	for _, r := range x.Diagram.Rows {
		pins = append(pins, r.Pin)
	}
	same(t, "the rows of the diagram", pins, []string{"W.start", "W.done"})
	if s := x.Diagram.Steps; len(s) != 2 || s[0].Action != ".mark.test" || s[0].Kind != "housing" || s[1].Say != "Mark it" || !s[1].Set["W.start"] {
		t.Errorf("steps %+v", s)
	}
	if done := x.Diagram.Rows[1].Points; len(done) < 2 || done[len(done)-1][1] != 1 {
		t.Errorf("done went %v, not on", done)
	}
}

// TestWhatIsAboutSeveralPartsHasAPageOfItsOwn shows that an example with signals of several
// parts, none of which has most of them, comes to a page of its own, which is the first and so
// the one that opens.
func TestWhatIsAboutSeveralPartsHasAPageOfItsOwn(t *testing.T) {
	h := helpOf(t, preview(t, "cup-filler"))
	p := h.part(t, "Together")
	if len(p.Examples) != 1 || len(p.Signals) != len(p.Examples[0].Diagram.Rows) {
		t.Errorf("%d examples, signals %q", len(p.Examples), p.pins())
	}
	if first := h.Parts[0].Name; first != "Together" || len(h.Parts) < 2 {
		t.Errorf("the first of %d pages is %q", len(h.Parts), first)
	}
}

// TestAnExampleThatSwitchesSeveralPartsIsAboutTheWhole shows that an example that switches outputs
// of several parts is not on the page of the one with most of its signals, which keeps what the
// app worked out for it: the carrier conveyor's belt has fewer signals than its reader.
func TestAnExampleThatSwitchesSeveralPartsIsAboutTheWhole(t *testing.T) {
	h := helpOf(t, preview(t, "carrier-conveyor"))
	if first := h.Parts[0]; first.Name != "Together" || len(first.Examples) != 1 {
		t.Fatalf("the first page is %q, with %d examples", first.Name, len(first.Examples))
	}
	for _, p := range h.Parts[1:] {
		if len(p.Examples) > 0 {
			t.Errorf("%s has an example", p.Name)
		}
	}
}

// TestALongWaitIsCutShort shows that a wait in which nothing changes is cut out of the diagram,
// with half a second left at either end, and that a short one stays.
func TestALongWaitIsCutShort(t *testing.T) {
	h := withHelp(t, "marking-laser", `{"examples": [
		{"name": "Long", "steps": [{"set": {"start": true}, "for": 10}, {"set": {"start": false}, "for": 1}]},
		{"name": "Short", "steps": [{"set": {"start": true}, "for": 2}, {"set": {"start": false}, "for": 1}]}
	]}`)
	p := h.part(t, "Laser")
	if len(p.Examples) != 2 {
		t.Fatalf("problems: %q", problems(h))
	}
	cuts := p.Examples[0].Diagram.Cuts
	if len(cuts) != 1 || cuts[0][0] < 0.5 || cuts[0][0] > 0.55 || cuts[0][1] < 9.4 || cuts[0][1] > 9.6 {
		t.Errorf("cuts of the long one: %v", cuts)
	}
	if cuts := p.Examples[1].Diagram.Cuts; len(cuts) != 0 {
		t.Errorf("cuts of the short one: %v", cuts)
	}
}

// TestAMistakeSaysWhatToChange shows that a mistake leaves out what it is in, that the rest
// stays, and that what is said of it helps to put it right.
func TestAMistakeSaysWhatToChange(t *testing.T) {
	good := `{"title": "Good", "signals": ["busy"], "rows": {"1": "marking"}}`
	table := func(signals, rows string) string {
		return `{"tables": [{"title": "Bad", "signals": ` + signals + `, "rows": ` + rows + `}, ` + good + `]}`
	}
	steps := func(all string) string {
		return `{"tables": [` + good + `], "examples": [{"name": "Bad", "steps": [` + all + `]}]}`
	}
	for _, c := range []struct{ help, want string }{
		{table(`["nope"]`, `{"1": "x"}`), "The table “Bad” is left out: The module has no signal “nope”. It has start, present, busy and done."},
		{table(`["busy", "done"]`, `{"1": "x"}`), "The table “Bad” is left out: The row “1” needs a 0, 1 or - for each of its 2 signals."},
		{table(`["busy"]`, `{"2": "x"}`), "The table “Bad” is left out: The row “2” needs a 0, 1 or - for each of its 1 signals."},
		{table(`["busy"]`, `{}`), "The table “Bad” is left out: It has no rows."},
		{steps(`{"set": {"busy": true}}`), "The example “Bad” does not work: Step 1: busy is an input of the PLC, which “set” cannot switch."},
		{steps(`{"until": {"start": true}}`), "The example “Bad” does not work: Step 1: start is an output of the PLC, so there is nothing to wait for."},
		{steps(`{"place": {"on": "belt", "kind": "housing"}, "set": {"start": true}}`), "The example “Bad” does not work: Step 1: the module has no place “belt” for a workpiece. It has mark"},
		{steps(`{"set": {"start": true}, "for": 300}`), "The example “Bad” does not work: Step 1: “for” is between 0 and 60 seconds."},
		{steps(`{"set": {"start": true}, "untill": {"done": true}}`), "The example “Bad” is left out: It has no field “untill”."},
		{steps(`{"set": {"start": true}, "until": {"present": true}}`), "The example “Bad” does not work: Step 1 waits for present, which never came on."},
		{steps(``), "The example “Bad” does not work: It has no steps."},
		{`{"tables": [` + good + `], "notes": ["Take {strat} off."]}`, "Note 1 is left out: The module has no signal “strat”."},
	} {
		h := withHelp(t, "marking-laser", c.help)
		if got := problems(h); len(got) != 1 || !strings.HasPrefix(got[0], c.want) {
			t.Errorf("%s\n got %q\nwant %q", c.help, got, c.want)
		}
		if p := h.part(t, "Laser"); len(p.Tables) != 1 || p.Tables[0].Name != "Good" || len(p.Examples) != 0 {
			t.Errorf("%s: the good table did not stay alone: %+v", c.help, p.Tables)
		}
	}
}

// TestAStepThatWaitsInVainSaysWhatCameInstead shows that a step waiting for the wrong signal
// names the ones that did come on, among which is most often the right one.
func TestAStepThatWaitsInVainSaysWhatCameInstead(t *testing.T) {
	h := withHelp(t, "marking-laser", `{"examples": [{"name": "Mark", "steps": [
		{"place": {"on": "mark", "kind": "housing"}},
		{"set": {"start": true}, "until": {"present": false}}
	]}]}`)
	same(t, "problems", problems(h), []string{"The example “Mark” does not work: Step 2 waits for present to go off, which never happened. done came on instead."})
}

// TestTheProgramOfAnExampleDoesTheSame shows that the Structured Text beside an example is a
// program that runs, and that the module does by it what it does in the example.
func TestTheProgramOfAnExampleDoesTheSame(t *testing.T) {
	for _, id := range []string{"marking-laser", "carrier-conveyor", "cup-filler", "xyz-gantry", "pallet-conveyor", "pick-place", "lid-placer", "cup-tipper"} {
		t.Run(id, func(t *testing.T) {
			b := preview(t, id)
			h := helpOf(t, b)
			ran := 0
			for _, p := range h.Parts {
				for _, x := range p.Examples {
					ran++
					follow(t, b, x)
				}
			}
			if ran == 0 {
				t.Fatal("there is no example")
			}
		})
	}
}

// rootOf is the id of the module that a preview shows.
func rootOf(e *engine.Engine) string {
	for _, in := range e.Plan().Scene.Instances {
		if in.Parent == "" {
			return in.ID
		}
	}
	return ""
}

// TestTheExamplesDoWhatTheySay shows that the workpieces end up where an example says it takes
// them, as the signals alone would come on with a carton that missed its pallet too.
func TestTheExamplesDoWhatTheySay(t *testing.T) {
	for id, want := range map[string][]string{
		"xyz-gantry": {"pallet stands with carton-large"},
		"pick-place": {"housing stands with bushing"},
		"lid-placer": {"cup stands with lid-red"},
		"cup-tipper": {"cup stands"},
	} {
		b := preview(t, id)
		h := helpOf(t, b)
		p := h.part(t, "Together")
		if h.Parts[0].Name != "Together" || len(p.Examples) != 1 {
			t.Fatalf("%s: %d examples on a page of their own, the first being %q", id, len(p.Examples), h.Parts[0].Name)
		}
		e, err := engine.NewPreview(b)
		if err != nil {
			t.Fatal(err)
		}
		pinAt := map[string]int{}
		for _, s := range p.Signals {
			pinAt[s.Pin] = s.State
		}
		var cues []engine.Cue
		for _, s := range p.Examples[0].Diagram.Steps {
			c := engine.Cue{At: s.At, Kind: s.Kind}
			if s.Action != "" {
				c.Action = rootOf(e) + s.Action
			}
			for pin, on := range s.Set {
				c.Set = append(c.Set, engine.CuePin{State: pinAt[pin], On: on})
			}
			cues = append(cues, c)
		}
		// In uneven pieces, as a computer that has other things to do runs it.
		from := e.Play(cues)
		for i := 0; e.Snapshot().Time < from+p.Examples[0].Diagram.Span+1; i++ {
			e.Advance([]time.Duration{10, 70, 30, 20}[i%4] * time.Millisecond)
		}
		for i, r := range p.Examples[0].Diagram.Rows {
			if last := r.Points[len(r.Points)-1][1]; last != e.States()[pinAt[r.Pin]] {
				t.Errorf("%s: row %d, %s, ends otherwise than recorded", id, i, r.Pin)
			}
		}
		e.StopPlaying()
		for _, r := range p.Examples[0].Diagram.Rows {
			if r.Output && e.States()[pinAt[r.Pin]] != 0 {
				t.Errorf("%s: %s is still on after it stopped", id, r.Pin)
			}
		}
		got := []string{}
		for _, w := range e.Snapshot().Workpieces {
			stands := "falls"
			if w.On != "" {
				stands = "stands"
			}
			for _, l := range w.Loads {
				stands += " with " + l.Kind
			}
			got = append(got, w.Kind+" "+stands)
		}
		slices.Sort(got)
		same(t, id, got, want)
	}
}

// follow runs the program of an example with the module, and compares the ends of the traces.
func follow(t *testing.T, b *model.Bundle, x Example) {
	t.Helper()
	e, err := engine.NewPreview(b)
	if err != nil {
		t.Fatal(err)
	}
	named, in, out := x.Code, "", ""
	pinAt := map[string]int{}
	for i, r := range x.Diagram.Rows {
		name := fmt.Sprintf("pin%d", i)
		named = strings.ReplaceAll(named, "{"+r.Pin+"}", name)
		if r.Output {
			out += fmt.Sprintf("\t%s AT %%QX%d.0 : BOOL;\n", name, i)
		} else {
			in += fmt.Sprintf("\t%s AT %%IX%d.0 : BOOL;\n", name, i)
		}
	}
	prog, diags := st.Compile(st.Project{Files: map[string]string{"PLC_PRG.st": "PROGRAM PLC_PRG\nVAR\n" + in + out + "\tstep : INT;\n\ttimer : TON;\nEND_VAR\n" + named + "\nEND_PROGRAM\n"}})
	if prog == nil {
		t.Fatalf("%s: %v\n%s", x.Name, diags, named)
	}
	for _, p := range helpOf(t, b).Parts {
		for _, s := range p.Signals {
			pinAt[s.Pin] = s.State
		}
	}
	rt := st.NewRuntime(prog)
	if err := rt.Start(); err != nil {
		t.Fatal(err)
	}
	for _, s := range x.Diagram.Steps {
		if s.Action != "" {
			if err := e.RunAction(rootOf(e)+s.Action, map[string]string{"kind": s.Kind}); err != nil {
				t.Fatal(err)
			}
		}
	}
	went := make([][]float64, len(x.Diagram.Rows)) // each change of each signal
	for now := time.Duration(0); now.Seconds() < x.Diagram.Span; now += tick {
		image := make([]byte, len(x.Diagram.Rows))
		for i, r := range x.Diagram.Rows {
			on := e.States()[pinAt[r.Pin]] >= 0.5
			if on != (len(went[i])%2 == 1) {
				went[i] = append(went[i], now.Seconds())
			}
			if on && !r.Output {
				image[i] = 1
			}
		}
		got := rt.Scan(image, now)
		for i, r := range x.Diagram.Rows {
			if r.Output {
				_ = e.SetPin(pinAt[r.Pin], i < len(got) && got[i]&1 != 0)
			}
		}
		e.Advance(tick)
	}
	for i, r := range x.Diagram.Rows {
		var want []float64
		for _, p := range r.Points {
			if (p[1] >= 0.5) != (len(want)%2 == 1) {
				want = append(want, p[0])
			}
		}
		ok := len(want) == len(went[i])
		for k := 0; ok && k < len(want); k++ {
			ok = want[k]-went[i][k] < 0.2 && went[i][k]-want[k] < 0.2
		}
		if !ok {
			t.Errorf("%s: %s changes at %v by the program, at %v in the example", x.Name, r.Pin, went[i], want)
		}
	}
}

// TestAWorkpieceAtAPlaceOfItsOwn shows that an example puts a workpiece where the module has
// nothing for it to stand on, by the module's parameters, and that a place which cannot be worked
// out, or a step that says too much or too little, costs only its example.
func TestAWorkpieceAtAPlaceOfItsOwn(t *testing.T) {
	const take = `"set": {"down": true, "vacuum": true}, "until": {"holding": true}`
	h := withHelp(t, "pick-place", `{"examples": [
		{"name": "Good", "steps": [{"place": {"at": ["stroke", 0, "outerZ"], "kind": "housing"}, `+take+`}]},
		{"name": "Elsewhere", "steps": [{"place": {"at": ["strike", 0, 0], "kind": "housing"}, `+take+`}]},
		{"name": "Both", "steps": [{"place": {"on": "cup", "at": [0, 0, 0], "kind": "housing"}, `+take+`}]},
		{"name": "Nothing", "steps": [{"place": {"on": "cup"}, `+take+`}]}
	]}`)
	n := 0
	for _, p := range h.Parts {
		n += len(p.Examples)
	}
	if n != 1 {
		t.Errorf("%d examples are left", n)
	}
	same(t, "problems", problems(h), []string{
		"The example “Elsewhere” does not work: Step 1: the place “at” is three numbers in mm, or formulas with the module's parameters, and one of them cannot be worked out.",
		"The example “Both” does not work: Step 1: It puts a workpiece either “on” something or “at” a place, not both.",
		"The example “Nothing” does not work: Step 1: It does not say which kind of workpiece to put on.",
	})
}
