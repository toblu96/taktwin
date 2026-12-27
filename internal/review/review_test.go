package review

import (
	"fmt"
	"strings"
	"testing"
)

const io = `VAR_GLOBAL
	beltRun AT %QX0.0 : BOOL;
	lGreen AT %QX0.1 : BOOL;
	atStart AT %IX0.0 : BOOL;
	atEnd AT %IX0.1 : BOOL;
END_VAR
`

// found looks a program over and writes down what it finds: the rule, the title and the lines.
func found(t *testing.T, vars, body string, more ...string) []string {
	t.Helper()
	p := Program{
		Files: map[string]string{"IO.st": io, "PLC_PRG.st": "PROGRAM PLC_PRG\nVAR\n" + vars + "END_VAR\n" + body + "\nEND_PROGRAM\n"},
		Own:   []string{"PLC_PRG.st"}, Called: []string{"PLC_PRG"}, Read: []string{"currentStep"}, Steps: true,
	}
	for i, src := range more {
		name := fmt.Sprintf("More%d.st", i+1)
		p.Files[name], p.Own = src, append(p.Own, name)
	}
	list, ok := Look(p)
	if !ok {
		t.Fatalf("it does not read as a program:\n%s", p.Files["PLC_PRG.st"])
	}
	out := []string{}
	for _, f := range list {
		at := []string{}
		for _, x := range f.Places {
			at = append(at, strings.TrimSpace(fmt.Sprintf("%d %s", x.Line, x.What)))
		}
		out = append(out, f.Rule+": "+f.Title+" ["+strings.Join(at, "; ")+"]")
	}
	return out
}

const step0 = "CASE currentStep OF\n\t0: (* wait *)\n\t\tbeltRun := FALSE;\n\t\tIF atStart THEN\n\t\t\tcurrentStep := 10;\n\t\tEND_IF\n\n"
const step10 = "\t10: (* run *)\n\t\tbeltRun := TRUE;\n\t\tIF atEnd THEN\n\t\t\tcurrentStep := 0;\n\t\tEND_IF\nEND_CASE"
const cur = "\tcurrentStep : INT;\n"

// Each rule finds what it is for, with its place, and nothing else speaks up beside it.
func TestEachRuleFindsWhatItIsFor(t *testing.T) {
	for _, x := range []struct{ name, vars, body, want string }{
		{"a good program", cur, step0 + step10, ""},
		{"an action after the condition", cur, step0 + "\t10: (* run *)\n\t\tIF atEnd THEN\n\t\t\tcurrentStep := 0;\n\t\tEND_IF\n\t\tbeltRun := TRUE;\nEND_CASE",
			"order: Step 10 switches something after its condition [16 Step 10: `beltRun`]"},
		{"a count after the condition", cur + "\tn : INT;\n", step0 + "\t10: (* run *)\n\t\tbeltRun := n > 0;\n\t\tIF atEnd THEN\n\t\t\tcurrentStep := 0;\n\t\tEND_IF\n\t\tn := n + 1;\nEND_CASE", ""},
		{"no way out", cur, step0 + "\t10: (* run *)\n\t\tbeltRun := TRUE;\nEND_CASE", "stays: Nothing leads out of step 10 [12 Step 10]"},
		{"nothing leads there", cur, step0 + strings.Replace(step10, "END_CASE", "\n\t20: (* rest *)\n\t\tcurrentStep := 0;\nEND_CASE", 1), "lonely: Nothing leads to step 20 [18 Step 20]"},
		{"no name", cur, step0 + strings.Replace(step10, " (* run *)", "", 1), "names: Step 10 has no name [12 Step 10]"},
		{"a block that is not called", "\tflash : BLINK;\n", "flash.ENABLE := TRUE;\nlGreen := flash.OUT;", "uncalled: Nothing calls `flash` [3 `flash`]"},
		{"unused", "\tdelay : TON;\n\tparts, n : INT;\n", "n := 1;\nlGreen := atEnd;",
			"unused: Nothing uses 3 names [3 `delay`; 4 `parts`; 4 `n`: set, never read]"},
		{"never runs", "", "IF FALSE THEN\n\tlGreen := TRUE;\nEND_IF\nRETURN;\nbeltRun := TRUE;", "never: The lines at 2 places never run [5; 8]"},
		{"a line in a comment", "", "lGreen := atEnd;\n// beltRun := atStart;", "comments: Program lines in a comment [5]"},
		{"lines in a comment", "", "lGreen := atEnd;\n(* later:\n   IF atEnd THEN\n     beltRun := FALSE;\n   END_IF *)", "comments: Program lines in a comment [7]"},
		{"words in a comment", "", "(* The light says: atEnd is on; take it away. See beltRun := TRUE below. *)\nlGreen := atEnd; // on (* or off *)", ""},
		{"a comment in a text", "\ts : STRING;\n", "s := '(* n := 1; *) // n := 1;';\nlGreen := s = '';", ""},
		{"the same time again", "\ta, b, c : TON;\n", "a(IN := atStart, PT := T#200ms);\nb(IN := a.Q, PT := T#200ms);\nc(IN := b.Q, PT := T#200ms);\nlGreen := c.Q;",
			"numbers: `T#200ms` stands in 3 places [5; 6; 7]"},
		{"layout", "", "IF atEnd THEN\nlGreen := TRUE;\nEND_IF", "layout: The layout is untidy [5]"},
		{"a variable read by the app", "\tcurrentStep : INT;\n", "currentStep := 1;", ""},
	} {
		if got := strings.Join(found(t, x.vars, x.body), "\n"); got != x.want {
			t.Errorf("%s:\n%s\nwant:\n%s", x.name, got, x.want)
		}
	}
}

// What a function block gives, and what only other files use, is not unused; what no file uses is.
func TestAProgramOfSeveralFiles(t *testing.T) {
	block := "FUNCTION_BLOCK Lamp\nVAR_INPUT\n\tgo : BOOL;\nEND_VAR\nVAR_OUTPUT\n\ton, spare : BOOL;\nEND_VAR\non := go;\nspare := go;\nEND_FUNCTION_BLOCK\n"
	if got := found(t, "\tlamp1 : Lamp;\n", "lamp1(go := atEnd);\nlGreen := lamp1.on;", block); len(got) != 0 {
		t.Errorf("a block that is used: %q", got)
	}
	if got := strings.Join(found(t, "", "lGreen := atEnd;", block, "PROGRAM Old\nlGreen := TRUE;\nEND_PROGRAM\n", "VAR_GLOBAL\n\tleft : INT;\nEND_VAR\n"), "\n"); got !=
		"unused: Nothing uses 3 names [1 `Lamp`; 1 `Old`: the task does not call it; 2 `left`]" {
		t.Errorf("left over: %s", got)
	}
}

// Without the rules for step chains, the others still speak, and a program with a mistake in it is
// not looked over.
func TestWhenItKeepsQuiet(t *testing.T) {
	src := "PROGRAM PLC_PRG\nVAR\n\tcurrentStep, left : INT;\nEND_VAR\n" + step0 + "\t10:\nEND_CASE\nEND_PROGRAM\n"
	p := Program{Files: map[string]string{"IO.st": io, "PLC_PRG.st": src}, Own: []string{"PLC_PRG.st"}, Called: []string{"PLC_PRG"}, Steps: true}
	with, _ := Look(p)
	p.Steps = false
	without, _ := Look(p)
	if len(with) != 3 || len(without) != 1 || without[0].Rule != "unused" {
		t.Errorf("with the rules for step chains %+v, without %+v", with, without)
	}
	p.Files["PLC_PRG.st"] = strings.Replace(src, "END_CASE", "", 1)
	if _, ok := Look(p); ok {
		t.Error("a program with a mistake is looked over")
	}
}
