package st

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestTheHelpDescribesEveryBlockAsItIs shows that the help has every standard function block,
// with exactly its inputs and outputs, their types and the other names they can be given.
func TestTheHelpDescribesEveryBlockAsItIs(t *testing.T) {
	byName := map[string]Entry{}
	for _, e := range Library() {
		if _, ok := byName[e.Name]; ok {
			t.Errorf("%s is in the help twice", e.Name)
		}
		byName[e.Name] = e
	}
	for _, fb := range standardFBs() {
		e, ok := byName[fb.Name]
		if !ok || e.Kind != "fb" {
			t.Errorf("the help has no function block %s", fb.Name)
			continue
		}
		var want []Pin
		for _, v := range fb.Params {
			dir := "in"
			if v.Kind == VarOutput {
				dir = "out"
			}
			p := Pin{Name: v.Name, Type: v.Type.Name, Dir: dir}
			for alias, to := range fb.byName {
				if to == v && alias != strings.ToUpper(v.Name) {
					p.Also = alias
				}
			}
			want = append(want, p)
		}
		var got []Pin
		for _, p := range e.Pins {
			if p.Text == "" {
				t.Errorf("%s.%s has no text", e.Name, p.Name)
			}
			p.Text = ""
			got = append(got, p)
		}
		if g, w := pinsString(got), pinsString(want); g != w {
			t.Errorf("the help of %s has\n%s\nbut the block has\n%s", fb.Name, g, w)
		}
	}
}

func pinsString(ps []Pin) string {
	b, _ := json.Marshal(ps)
	return string(b)
}

// TestTheHelpHasEveryStandardFunction shows that every standard function the compiler knows
// is in the help, and that the help names no function the compiler does not know.
func TestTheHelpHasEveryStandardFunction(t *testing.T) {
	have := map[string]bool{}
	for _, e := range Library() {
		if e.Kind != "function" {
			continue
		}
		have[e.Name] = true
		if e.Name != "A_TO_B" && !isStdFunction(e.Name) {
			t.Errorf("the help has %s, which is no standard function", e.Name)
		}
		if !strings.HasPrefix(e.Call, e.Name+"(") && e.Name != "A_TO_B" {
			t.Errorf("%s is called as %s", e.Name, e.Call)
		}
		if last := e.Pins[len(e.Pins)-1]; last.Dir != "result" {
			t.Errorf("%s says nothing of its result", e.Name)
		}
	}
	for name := range stdNames {
		if !have[name] {
			t.Errorf("the help has no %s", name)
		}
	}
}

// TestEveryEntryOfTheHelpIsComplete shows that every entry has a summary, a text, an example
// and texts for its pins, sits in a group, and refers only to entries there are.
func TestEveryEntryOfTheHelpIsComplete(t *testing.T) {
	names := map[string]bool{}
	for _, e := range Library() {
		names[e.Name] = true
	}
	for _, e := range Library() {
		if e.Summary == "" || e.Text == "" || e.Example == "" || e.Group == "" || e.Library == "" {
			t.Errorf("%s is missing its summary, text, example, group or library", e.Name)
		}
		for _, p := range e.Pins {
			if p.Text == "" || p.Type == "" {
				t.Errorf("%s.%s has no text or type", e.Name, p.Name)
			}
		}
		for _, s := range e.See {
			if !names[s] {
				t.Errorf("%s refers to %s, which the help does not have", e.Name, s)
			}
		}
	}
}

// TestTheExamplesOfTheHelpCompile shows that each example is code the soft PLC takes: put in a
// program, it has no mistake but the names it leaves to the reader to declare.
func TestTheExamplesOfTheHelpCompile(t *testing.T) {
	for _, e := range Library() {
		src := "PROGRAM PLC_PRG\n" + e.Example + "\nEND_PROGRAM\n"
		_, diags := Compile(Project{Files: map[string]string{"PLC_PRG.st": src}})
		for _, d := range diags {
			if d.Severity == SevError && !strings.HasSuffix(d.Msg, " is not declared") {
				t.Errorf("the example of %s: %s\n%s", e.Name, d, e.Example)
			}
		}
	}
}

// TestTheDiagramsShowWhatTheBlocksDo shows that the timing diagrams come from the blocks
// themselves: TON's Q goes on PT after IN, and BLINK's OUT keeps its value when it stops.
func TestTheDiagramsShowWhatTheBlocksDo(t *testing.T) {
	byName := map[string]Entry{}
	for _, e := range Library() {
		byName[e.Name] = e
	}
	row := func(name, pin string) Row {
		for _, r := range byName[name].Diagram.Rows {
			if r.Pin == pin {
				return r
			}
		}
		t.Fatalf("the diagram of %s has no %s", name, pin)
		return Row{}
	}
	if got := pointsString(row("TON", "Q").Points); got != "0:0 3000:1 5000:0" {
		t.Errorf("TON's Q is %s", got)
	}
	if got := pointsString(row("TON", "ET").Points); got != "0:0 1000:0 3000:2000 4950:2000 5000:0 6500:0 7450:950 7500:0 9000:0" {
		t.Errorf("TON's ET is %s", got)
	}
	if got := pointsString(row("BLINK", "OUT").Points); got != "0:0 2500:1 3500:0 5000:1" {
		t.Errorf("BLINK's OUT is %s", got)
	}
	if got := pointsString(row("R_TRIG", "Q").Points); got != "0:0 600:1 700:0" {
		t.Errorf("R_TRIG's Q is %s", got)
	}
	if r := row("CTU", "CV"); r.Max != 4 || r.Line != "PV" || r.LineAt != 3 {
		t.Errorf("CTU's CV goes up to %d with %s at %d", r.Max, r.Line, r.LineAt)
	}
	for name, s := range diagrams {
		if byName[name].Diagram == nil || s.fb != name {
			t.Errorf("the diagram of %s is not drawn", name)
		}
	}
}

func pointsString(ps []Point) string {
	var b strings.Builder
	for i, p := range ps {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(itoa(p.T) + ":" + itoa(p.V))
	}
	return b.String()
}
