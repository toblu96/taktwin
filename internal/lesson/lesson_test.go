package lesson_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/lesson"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcprog"
)

const P, V = "PROGRAM PLC_PRG\nVAR\n", "END_VAR\n\n"

func prg(vars, body string) string { return P + vars + V + body + "\nEND_PROGRAM\n" }

type try struct {
	stage int
	ok    bool
	name  string
	src   string
}

const f1, c1 = "\tflash : BLINK;\n", "flash(ENABLE := TRUE, TIMELOW := T#500MS, TIMEHIGH := T#500MS);\n"
const c5 = "flash(ENABLE := TRUE, TIMELOW := T#1s, TIMEHIGH := T#200MS);\nlGreen := flash.OUT;\n"

var tries = []try{
	{1, true, "as given", prg("", "lGreen := TRUE;")},
	{1, false, "FALSE", prg("", "lGreen := FALSE;")},
	{2, true, "as shown", prg(f1, "lGreen := TRUE;")},
	{2, true, "another name", prg("\tblinker1 : BLINK;\n", "lGreen := TRUE;")},
	{2, true, "small letters", prg("\tflash : blink;\n", "lGreen := TRUE;")},
	{2, true, "called at once", prg(f1, c1+"lGreen := TRUE;")},
	{2, false, "nothing written", prg("", "lGreen := TRUE;")},
	{2, false, "no semicolon", prg("\tflash : BLINK\n", "lGreen := TRUE;")},
	{2, false, "below END_VAR", P + V + "flash : BLINK;\nlGreen := TRUE;\nEND_PROGRAM\n"},
	{2, false, "another block", prg("\tflash : TON;\n", "lGreen := TRUE;")},
	{3, true, "as shown", prg(f1, c1+"lGreen := TRUE;")},
	{3, true, "a line for each input", prg(f1, "flash.ENABLE := TRUE;\nflash.TIMELOW := T#500ms;\nflash.TIMEHIGH := T#500ms;\nflash();\nlGreen := TRUE;")},
	{3, true, "other times", prg(f1, "flash(ENABLE := TRUE, TIMELOW := T#1s, TIMEHIGH := T#300ms);\nlGreen := TRUE;")},
	{3, false, "not called", prg(f1, "lGreen := TRUE;")},
	{3, false, "inputs, no call", prg(f1, "flash.ENABLE := TRUE;\nflash.TIMELOW := T#500ms;\nlGreen := TRUE;")},
	{3, false, "without ENABLE", prg(f1, "flash(TIMELOW := T#500ms, TIMEHIGH := T#500ms);\nlGreen := TRUE;")},
	{3, false, "without a time", prg(f1, "flash(ENABLE := TRUE, TIMELOW := T#500ms);\nlGreen := TRUE;")},
	{3, false, "calls the type", prg(f1, "BLINK(ENABLE := TRUE, TIMELOW := T#500ms, TIMEHIGH := T#500ms);\nlGreen := TRUE;")},
	{4, true, "as shown", prg(f1, c1+"lGreen := flash.OUT;")},
	{4, true, "with =>", prg(f1, "flash(ENABLE := TRUE, TIMELOW := T#500ms, TIMEHIGH := T#500ms, OUT => lGreen);")},
	{4, true, "a line for each input", prg(f1, "flash.ENABLE := TRUE;\nflash.TIMELOW := T#500ms;\nflash.TIMEHIGH := T#500ms;\nflash();\nlGreen := flash.OUT;")},
	{4, true, "light before the call", prg(f1, "lGreen := flash.OUT;\n"+c1)},
	{4, true, "with IF", prg(f1, c1+"IF flash.OUT THEN\n\tlGreen := TRUE;\nELSE\n\tlGreen := FALSE;\nEND_IF")},
	{4, true, "own flasher from TON", prg("\tt : TON;\n\ton : BOOL;\n", "t(IN := NOT t.Q, PT := T#500ms);\nIF t.Q THEN\n\ton := NOT on;\nEND_IF\nlGreen := on;")},
	{4, false, "old line still below", prg(f1, c1+"lGreen := flash.OUT;\nlGreen := TRUE;")},
	{4, false, "the wrong light", prg(f1, c1+"lAmber := flash.OUT;")},
	{4, false, "OUT forgotten", prg(f1, c1+"lGreen := flash;")},
	{4, false, "still TRUE", prg(f1, c1+"lGreen := TRUE;")},
	{4, false, "the other way round", prg(f1, c1+"flash.OUT := lGreen;")},
	{5, true, "as shown", prg(f1, c5)},
	{5, false, "times swapped", prg(f1, "flash(ENABLE := TRUE, TIMELOW := T#200ms, TIMEHIGH := T#1s);\nlGreen := flash.OUT;")},
	{5, false, "nothing changed", prg(f1, c1+"lGreen := flash.OUT;")},
	{5, false, "a number without T#", prg(f1, "flash(ENABLE := TRUE, TIMELOW := 1000, TIMEHIGH := 200);\nlGreen := flash.OUT;")},
	{6, true, "carton AND OUT", prg("\tflash, warn : BLINK;\n", c5+"warn(ENABLE := TRUE, TIMELOW := T#250ms, TIMEHIGH := T#250ms);\nlAmber := warn.OUT AND cartonAtStart;")},
	{6, true, "ENABLE and AND", prg("\tflash, warn : BLINK;\n", c5+"warn(ENABLE := cartonAtStart, TIMELOW := T#250ms, TIMEHIGH := T#250ms);\nlAmber := warn.OUT AND cartonAtStart;")},
	{6, true, "IF around it", prg("\tflash, warn : BLINK;\n", c5+"warn(ENABLE := TRUE, TIMELOW := T#250ms, TIMEHIGH := T#250ms);\nIF cartonAtStart THEN\n\tlAmber := warn.OUT;\nELSE\n\tlAmber := FALSE;\nEND_IF")},
	{6, false, "nothing added", prg(f1, c5)},
	{6, false, "ENABLE only", prg("\tflash, warn : BLINK;\n", c5+"warn(ENABLE := cartonAtStart, TIMELOW := T#250ms, TIMEHIGH := T#250ms);\nlAmber := warn.OUT;")},
	{6, false, "always", prg("\tflash, warn : BLINK;\n", c5+"warn(ENABLE := TRUE, TIMELOW := T#250ms, TIMEHIGH := T#250ms);\nlAmber := warn.OUT;")},
	{6, false, "one block for both", prg(f1, c5+"lAmber := flash.OUT AND cartonAtStart;")},
	{6, false, "one block, called twice", prg(f1, c5+"flash(ENABLE := TRUE, TIMELOW := T#250ms, TIMEHIGH := T#250ms);\nlAmber := flash.OUT AND cartonAtStart;")},
}

// firstTries are programs for the steps of the first lesson that wait for one.
var firstTries = []try{
	{4, true, "as shown", prg("", "lGreen := start;")},
	{4, true, "with IF", prg("", "IF start THEN\n\tlGreen := TRUE;\nELSE\n\tlGreen := FALSE;\nEND_IF")},
	{4, false, "nothing written", prg("", "")},
	{4, false, "always on", prg("", "lGreen := TRUE;")},
	{4, false, "stays on", prg("", "IF start THEN\n\tlGreen := TRUE;\nEND_IF")},
	{4, false, "the other way round", prg("", "start := lGreen;")},
	{4, false, "= for :=", prg("", "lGreen = start;")},
	{4, false, "no semicolon", prg("", "lGreen := start")},
	{4, false, "the wrong light", prg("", "lAmber := start;")},
	{4, false, "a name there is not", prg("", "green := start;")},
	{6, true, "as we do it", prg("", "lGreen := start;\nlAmber := cartonAtStart;")},
	{6, false, "nothing added", prg("", "lGreen := start;")},
	{6, false, "the first line gone", prg("", "lAmber := cartonAtStart;")},
	{6, false, "the other barrier", prg("", "lGreen := start;\nlAmber := cartonAtEnd;")},
	{6, false, "always", prg("", "lGreen := start;\nlAmber := TRUE;")},
}

// chained puts steps into the step chain of the third lesson, and s0, s10 and s20 are its steps.
func chained(steps ...string) string {
	return prg("\tcurrentStep : INT;\n", "CASE currentStep OF\n"+strings.Join(steps, "\n")+"\nEND_CASE")
}

const (
	s0    = "0:\nbeltRun := FALSE;\nIF cartonAtStart THEN\ncurrentStep := 10;\nEND_IF"
	s0off = "0:\nbeltRun := FALSE;\nlGreen := FALSE;\nIF cartonAtStart THEN\ncurrentStep := 10;\nEND_IF"
	s10   = "10:\nbeltRun := TRUE;\nIF cartonAtEnd THEN\ncurrentStep := 20;\nEND_IF"
	s20   = "20:\nbeltRun := FALSE;\nlGreen := TRUE;"
	back  = "\nIF NOT cartonAtEnd THEN\ncurrentStep := 0;\nEND_IF"
	w0    = "0:\nbeltRun := FALSE;\nlGreen := FALSE;\nlStart := cartonAtStart;\nIF cartonAtStart AND start THEN\ncurrentStep := 10;\nEND_IF"
	w10   = "10:\nlStart := FALSE;\nbeltRun := TRUE;\nIF cartonAtEnd THEN\ncurrentStep := 20;\nEND_IF"
)

// chainTries are programs for the steps of the third lesson that wait for one.
var chainTries = []try{
	{2, true, "as shown", chained(s0, "10:\nbeltRun := TRUE;")},
	{2, true, "already with the condition", chained(s0, s10)},
	{2, false, "nothing written", chained(s0)},
	{2, false, "no colon", chained(s0, "10\nbeltRun := TRUE;")},
	{2, false, "no semicolon", chained(s0, "10:\nbeltRun := TRUE")},
	{2, false, "another number", chained(s0, "20:\nbeltRun := TRUE;")},
	{2, false, "below END_CASE", prg("\tcurrentStep : INT;\n", "CASE currentStep OF\n"+s0+"\nEND_CASE\nbeltRun := TRUE;")},
	{2, false, "10: below END_CASE", prg("\tcurrentStep : INT;\n", "CASE currentStep OF\n"+s0+"\nEND_CASE\n10:\nbeltRun := TRUE;")},
	{2, false, "in step 0", chained("0:\nbeltRun := TRUE;\nIF cartonAtStart THEN\ncurrentStep := 10;\nEND_IF")},
	{2, false, "switches the light instead", chained(s0, "10:\nlGreen := TRUE;")},
	{3, true, "as shown", chained(s0, s10)},
	{3, true, "with the next step", chained(s0, s10, s20)},
	{3, true, "with ELSE", chained(s0, "10:\nbeltRun := TRUE;\nIF cartonAtEnd THEN\ncurrentStep := 20;\nELSE\ncurrentStep := 10;\nEND_IF")},
	{3, false, "the condition first", chained(s0, "10:\nIF cartonAtEnd THEN\ncurrentStep := 20;\nEND_IF\nbeltRun := TRUE;")},
	{3, false, "nothing added", chained(s0, "10:\nbeltRun := TRUE;")},
	{3, false, "without IF", chained(s0, "10:\nbeltRun := TRUE;\ncurrentStep := 20;")},
	{3, false, "the wrong barrier", chained(s0, "10:\nbeltRun := TRUE;\nIF cartonAtStart THEN\ncurrentStep := 20;\nEND_IF")},
	{3, false, "NOT too many", chained(s0, "10:\nbeltRun := TRUE;\nIF NOT cartonAtEnd THEN\ncurrentStep := 20;\nEND_IF")},
	{3, false, "another number", chained(s0, "10:\nbeltRun := TRUE;\nIF cartonAtEnd THEN\ncurrentStep := 200;\nEND_IF")},
	{3, false, "= for :=", chained(s0, "10:\nbeltRun := TRUE;\nIF cartonAtEnd THEN\ncurrentStep = 20;\nEND_IF")},
	{3, false, "no END_IF", chained(s0, "10:\nbeltRun := TRUE;\nIF cartonAtEnd THEN\ncurrentStep := 20;")},
	{3, false, "no THEN", chained(s0, "10:\nbeltRun := TRUE;\nIF cartonAtEnd\ncurrentStep := 20;\nEND_IF")},
	{4, true, "as shown", chained(s0, s10, s20)},
	{4, true, "with the way back", chained(s0off, s10, s20+back)},
	{4, false, "step 20 not there", chained(s0, s10)},
	{4, false, "the belt runs on", chained(s0, s10, "20:\nlGreen := TRUE;")},
	{4, false, "no light", chained(s0, s10, "20:\nbeltRun := FALSE;")},
	{4, false, "the light all the time", chained(s0+"\nlGreen := TRUE;", s10, s20)},
	{4, false, "step 10 twice", chained(s0, s10, "10:\nbeltRun := FALSE;\nlGreen := TRUE;")},
	{5, true, "as shown", chained(s0off, s10, s20+back)},
	{5, true, "the light off on the way out", chained(s0, s10, "20:\nbeltRun := FALSE;\nlGreen := TRUE;\nIF NOT cartonAtEnd THEN\nlGreen := FALSE;\ncurrentStep := 0;\nEND_IF")},
	{5, false, "no way back", chained(s0off, s10, s20)},
	{5, false, "the light stays on", chained(s0, s10, s20+back)},
	{5, false, "NOT forgotten", chained(s0off, s10, "20:\nbeltRun := FALSE;\nlGreen := TRUE;\nIF cartonAtEnd THEN\ncurrentStep := 0;\nEND_IF")},
	{5, false, "the condition first", chained(s0off, s10, "20:\nIF NOT cartonAtEnd THEN\ncurrentStep := 0;\nEND_IF\nbeltRun := FALSE;\nlGreen := TRUE;")},
	{6, true, "as we do it", chained(w0, w10, s20+back)},
	{6, true, "a step of its own", chained(strings.Replace(s0off, "10;", "5;", 1), "5:\nlStart := TRUE;\nIF start THEN\ncurrentStep := 10;\nEND_IF", w10, s20+back)},
	{6, false, "nothing added", chained(s0off, s10, s20+back)},
	{6, false, "the lamp stays on", chained(w0, s10, s20+back)},
	{6, false, "no lamp", chained("0:\nbeltRun := FALSE;\nlGreen := FALSE;\nIF cartonAtStart AND start THEN\ncurrentStep := 10;\nEND_IF", s10, s20+back)},
	{6, false, "OR for AND", chained(strings.Replace(w0, "AND", "OR", 1), w10, s20+back)},
	{6, false, "Start forgotten", chained(strings.Replace(w0, " AND start", "", 1), w10, s20+back)},
}

var library = model.NewLibrary(catalog.Reference, catalog.Base)

func judge(t *testing.T, id string, step int, src string, ran, look bool) lesson.Verdict {
	t.Helper()
	bundle, _, err := library.LoadExercise(id)
	if err != nil {
		t.Fatal(err)
	}
	e, err := engine.NewPreview(bundle)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "cabinet")
	proj, err := plcprog.Open(dir, plcprog.Signals(e.Scene().PLC))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "PLC_PRG.st"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	v, err := lesson.Judge(library, id, step, proj, nil, ran, look)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// Programs as students write them, right and wrong ones, are judged as a teacher would, and one
// that is not right yet hears why.
func TestStudentsAreUnderstood(t *testing.T) {
	for id, list := range map[string][]try{"flashing-light": tries, "first-program": firstTries, "step-chain": chainTries} {
		for _, y := range list {
			t.Run(id+"/"+y.name, func(t *testing.T) {
				t.Parallel()
				v := judge(t, id, y.stage-1, y.src, true, false)
				if v.OK != y.ok {
					t.Errorf("step %d: %+v", y.stage, v)
				}
				if v.OK != (v.Say == "") {
					t.Errorf("step %d: it says %q", y.stage, v.Say)
				}
				t.Logf("%d %v %s", y.stage, v.OK, v.Say)
			})
		}
	}
}

// Every lesson tests itself: the program kept for a step passes it, and the one before does not.
func TestLessonsTestThemselves(t *testing.T) {
	lessons := 0
	for _, id := range library.Exercises() {
		ex, err := library.Exercise(id)
		if err != nil {
			t.Fatal(err)
		}
		if len(ex.Lesson) == 0 {
			continue
		}
		lessons++
		before, err := library.LessonProgram(id, 0)
		if err != nil {
			t.Fatal(err)
		}
		for i, s := range ex.Lesson {
			after, err := library.LessonProgram(id, i+1)
			if err != nil {
				t.Fatal(err)
			}
			if s.Until.Sees == "" {
				if v := judge(t, id, i, after, true, false); !v.OK {
					t.Errorf("%s, step %d: its own program does not pass: %s", id, i+1, v.Say)
				}
			}
			if after != before {
				if v := judge(t, id, i, before, true, false); v.OK {
					t.Errorf("%s, step %d: the program before it passes already", id, i+1)
				}
			}
			before = after
		}
	}
	if lessons < 3 {
		t.Errorf("there are %d lessons", lessons)
	}
}

// A step that waits for the program to run is not done before, but tells what is missing if asked.
func TestAStepWaitsForRun(t *testing.T) {
	src := prg("", "lGreen := TRUE;")
	if v := judge(t, "flashing-light", 0, src, false, false); v.OK {
		t.Error("done without having run")
	}
	if v := judge(t, "flashing-light", 3, src, false, true); v.OK || v.Say == "" {
		t.Errorf("asked what is missing: %+v", v)
	}
}
