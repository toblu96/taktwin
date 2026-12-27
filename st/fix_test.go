package st

import (
	"strings"
	"testing"
)

// TestEveryMistakeOfAFileIsReported shows a file with several mistakes reported in full at
// once: each missing ; where it belongs, and a mistake that cannot be mended, past which the
// rest is still read.
func TestEveryMistakeOfAFileIsReported(t *testing.T) {
	got := errorsOf(t, prg(`PROGRAM PLC_PRG
VAR
	step : INT;
	ok : BOOL
END_VAR
CASE step OF
	10:
		step := NOT 20
	30:
		step := 40
	40:
		step := 1 + ;
		step := 0
END_CASE
END_PROGRAM`))
	for _, want := range []string{
		"PLC_PRG.st:4:11: error: ; expected after \"BOOL\"",
		"PLC_PRG.st:8:17: error: ; expected after \"20\"",
		"PLC_PRG.st:10:13: error: ; expected after \"40\"",
		"PLC_PRG.st:12:15: error:",
		"PLC_PRG.st:13:12: error: ; expected after \"0\"",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("should say %q:\n%s", want, got)
		}
	}
	if n := strings.Count(got, "\n") + 1; n != 5 {
		t.Errorf("%d mistakes reported, want 5:\n%s", n, got)
	}
}

// TestABlockLeftOpenIsNamed shows that a forgotten END_IF or END_FOR is said of the block it is
// missing from, also where the next label or the end of the block around it comes first, and that
// nothing else is reported because of it.
func TestABlockLeftOpenIsNamed(t *testing.T) {
	in := func(body string) map[string]string {
		return prg("PROGRAM PLC_PRG\nVAR\n\tn, i : INT;\nEND_VAR\n" + body + "\nEND_PROGRAM")
	}
	for body, want := range map[string]string{
		"CASE n OF\n0:\nIF n = 0 THEN\nn := 10;\n10:\nn := 0;\nEND_CASE": "PLC_PRG.st:7:1: error: this IF is not closed with END_IF",
		"CASE n OF\n0:\nIF n = 0 THEN\nn := 10;\nEND_CASE":               "PLC_PRG.st:7:1: error: this IF is not closed with END_IF",
		"IF n = 0 THEN\nn := 10;":                                        "PLC_PRG.st:5:1: error: this IF is not closed with END_IF",
		"FOR i := 1 TO 3 DO\nn := i;":                                    "PLC_PRG.st:5:1: error: this FOR is not closed with END_FOR",
		"CASE n OF\n0:\nn := 10;":                                        "PLC_PRG.st:5:1: error: this CASE is not closed with END_CASE",
		"CASE n OF\n0:\nn := 10;\n10\nn := 0;\nEND_CASE":                 "PLC_PRG.st:8:3: error: a : expected after \"10\"",
		"CASE n OF\n0:\nn := 10;\nEND_CASE\n10:\nn := 0;":                "PLC_PRG.st:9:1: error: 10: is a label, and stands outside of a CASE here",
	} {
		if got := errorsOf(t, in(body)); got != want {
			t.Errorf("%q gives:\n%s\nwant:\n%s", body, got, want)
		}
	}
}

// TestFixAllMendsWhatItCan shows FixAll adding a missing ;, THEN, DO and OF at the end of a
// line and writing := for =, so that the file compiles, and leaving a mistake it cannot mend.
func TestFixAllMendsWhatItCan(t *testing.T) {
	src := `PROGRAM PLC_PRG
VAR
	step, i : INT;
	go : BOOL
END_VAR
IF go
	step = 10
END_IF
FOR i := 1 TO 3
	step := step + i
END_FOR
WHILE step > 100
	step := step - 1;
END_WHILE
CASE step
	10: step := 20
END_CASE
END_PROGRAM`
	fixed, n := FixAll("PLC_PRG.st", src)
	if n != 9 {
		t.Errorf("mended %d, want 9:\n%s", n, fixed)
	}
	want := `PROGRAM PLC_PRG
VAR
	step, i : INT;
	go : BOOL;
END_VAR
IF go THEN
	step := 10;
END_IF
FOR i := 1 TO 3 DO
	step := step + i;
END_FOR
WHILE step > 100 DO
	step := step - 1;
END_WHILE
CASE step OF
	10: step := 20;
END_CASE
END_PROGRAM`
	if fixed != want {
		t.Errorf("got\n%s\nwant\n%s", fixed, want)
	}
	build(t, prg(fixed))

	// What it cannot mend stays: the value missing here, and the ; between two statements on
	// one line, which could as well be a missing operator.
	broken := "PROGRAM PLC_PRG\nVAR a, b : INT; END_VAR\na := ;\na := 1 b := 2;\nEND_PROGRAM"
	if fixed, n := FixAll("PLC_PRG.st", broken); n != 0 || fixed != broken {
		t.Errorf("mended %d:\n%s", n, fixed)
	}
}

// TestFixesComeWithTheirMistakes shows the compiler's diagnostics carrying the fix of each
// mistake it can mend, at the place of the mistake.
func TestFixesComeWithTheirMistakes(t *testing.T) {
	_, diags := Compile(Project{Files: prg("PROGRAM PLC_PRG\nVAR a : INT; END_VAR\na = 1\nEND_PROGRAM")})
	var got []string
	for _, d := range diags {
		if d.Fix != nil {
			got = append(got, d.Pos.String()+" "+d.Fix.Title)
		}
	}
	if strings.Join(got, ", ") != "PLC_PRG.st:3:3 Write :=, PLC_PRG.st:3:6 Add ;" {
		t.Errorf("fixes: %v", got)
	}
}
