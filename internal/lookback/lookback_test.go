package lookback_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/catalog"
	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/exercise"
	"github.com/toblu96/taktwin/internal/lookback"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/internal/plcprog"
)

// scanned is a soft PLC the engine scans itself, cycle by cycle, as it does through its link.
type scanned struct{ soft *plcprog.Soft }

func (s scanned) program() interface {
	Scan(plcio.Image) plcio.Image
	Follow(bool)
	Reset()
} {
	return s.soft.LinkProgram()
}
func (s scanned) Scan(in plcio.Image) plcio.Image { return s.program().Scan(in) }

type controller struct {
	*plcprog.Soft
	scanned
}

func (c controller) Scan(in plcio.Image) plcio.Image { return c.scanned.Scan(in) }

// check runs an exercise with its example program, changed in some places, and records it.
func check(t *testing.T, id, station string, change func(file, src string) string) (*lookback.Recorder, *engine.Engine, []exercise.Check) {
	t.Helper()
	lib := model.NewLibrary(catalog.Reference, catalog.Base)
	b, ex, err := lib.LoadExercise(id)
	if err != nil {
		t.Fatal(err)
	}
	probe, err := engine.NewPreview(b)
	if err != nil {
		t.Fatal(err)
	}
	signals := plcprog.Signals(probe.Scene().PLC)
	files := map[string][]byte{}
	dir := "programs/" + station + "/cabinet"
	entries, err := fs.ReadDir(catalog.Reference, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := fs.ReadFile(catalog.Reference, path.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		src := string(data)
		if change != nil {
			src = change(e.Name(), src)
		}
		files[e.Name()] = []byte(src)
	}
	proj, err := plcprog.Open(filepath.Join(t.TempDir(), "plc"), signals)
	if err != nil {
		t.Fatal(err)
	}
	if err := proj.Replace(files); err != nil {
		t.Fatal(err)
	}
	prog, diags, err := proj.Build()
	if err != nil || prog == nil {
		t.Fatal(err, diags)
	}
	soft := plcprog.NewSoft("PLC")
	if err := soft.Load(proj, prog); err != nil {
		t.Fatal(err)
	}
	soft.LinkProgram().Follow(true)
	if err := soft.Start(); err != nil {
		t.Fatal(err)
	}
	e, err := engine.New(b, controller{soft, scanned{soft}})
	if err != nil {
		t.Fatal(err)
	}
	r := lookback.New([]lookback.PLC{{ID: "cabinet", Name: "Control cabinet", Signals: signals, Sources: soft.Sources(), Cycle: soft.Cycle()}})
	soft.Watch(r.Watcher(0))
	e.Record(r)
	checks, err := exercise.Run(e, ex, exercise.Options{})
	if err != nil {
		t.Fatal(err)
	}
	r.End(e.Snapshot())
	return r, e, checks
}

// swap replaces a text of a program that is there exactly once.
func swap(t *testing.T, old, new string) func(string, string) string {
	return func(_, src string) string {
		if n := strings.Count(src, old); n > 1 {
			t.Fatalf("%q is there %d times", old, n)
		}
		return strings.Replace(src, old, new, 1)
	}
}

func print(t *testing.T, v any) {
	if os.Getenv("SHOW") == "" {
		return
	}
	data, _ := json.MarshalIndent(v, "", " ")
	t.Log(string(data))
}

// Every station's own program passes its check, and nothing in it is taken for a mistake.
func TestAWorkingProgramHasNoHint(t *testing.T) {
	for id, station := range map[string]string{"load-a-pallet": "pallet-loading", "fill-cups": "dosing-line", "assemble-parts": "assembly-cell", "sort-parcels": "parcel-sorting", "deliver-loads": "shuttle-logistics"} {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			r, _, checks := check(t, id, station, nil)
			if !exercise.Passed(checks) {
				t.Fatal("the example program does not pass")
			}
			last := r.Last()
			print(t, last)
			if last.Signals || len(last.Moments) == 0 {
				t.Fatal("it has no steps")
			}
			if last.Hint != nil {
				t.Errorf("a working program got the hint %q", last.Hint.Text)
			}
		})
	}
}

// An output that is forgotten leaves the program waiting: the last step says for what, the
// recording shows the station as it was, and the part leads back to its output.
func TestAForgottenOutputLeavesItsStepWaiting(t *testing.T) {
	r, e, checks := check(t, "load-a-pallet", "pallet-loading", func(_, src string) string { return strings.ReplaceAll(src, "clampPallet := TRUE;", ";") })
	if exercise.Passed(checks) {
		t.Fatal("it passed")
	}
	last := r.Last()
	print(t, last)
	m := last.Moments[len(last.Moments)-1]
	if m.Number != "50" || m.Name == "" || !m.Open {
		t.Fatalf("the last step is %+v", m)
	}
	if text := strings.Join(m.Facts, " "); !strings.Contains(text, "still waiting") || !strings.Contains(text, "never came on") {
		t.Errorf("of the last step it says %q", text)
	}
	if last.Hint != nil {
		t.Errorf("it says %q, which is not certain", last.Hint.Text)
	}
	if len(m.Code) == 0 || !strings.HasPrefix(m.Code[0], "50:") || len(m.Marks) == 0 || !strings.Contains(m.Code[m.Marks[0]-m.At.Line], "IF") {
		t.Errorf("the lines of step 50 are %q, marked %v", m.Code, m.Marks)
	}
	then, ok := r.At(last.From)
	if !ok || then.Time > last.From || then.Time < last.From-0.2 || slices.Equal(then.States, e.Snapshot().States) {
		t.Errorf("asked for %.2f s, it shows the station at %.2f s", last.From, then.Time)
	}

	var out string
	for _, s := range e.Scene().PLC.Outputs {
		if s.Variable == "clampPallet" || strings.Contains(strings.ToLower(s.Description), "clamp") {
			out = s.Address
		}
	}
	part := r.Part([]lookback.Output{{PLC: "cabinet", At: out}})
	print(t, part)
	if !strings.HasSuffix(part.Title, "switches it") || !strings.Contains(part.Text, "stayed off") || !strings.Contains(part.Text, "Nothing in your program") {
		t.Errorf("of the clamp it says %+v", part)
	}
}

// A chain that goes to the wrong step leaves one that nothing leads to, which is certain.
func TestAStepNothingLeadsToIsAHint(t *testing.T) {
	r, _, checks := check(t, "load-a-pallet", "pallet-loading", func(_, src string) string { return strings.ReplaceAll(src, "nextStep := 40;", "nextStep := 50;") })
	if exercise.Passed(checks) {
		t.Fatal("it passed")
	}
	last := r.Last()
	print(t, last)
	if last.Hint == nil || !strings.Contains(last.Hint.Text, "step 40") {
		t.Errorf("it says %+v", last.Hint)
	}
}

// A part no output goes to sends the student on to one that moves it.
func TestAPartWithoutAnOutputSaysSo(t *testing.T) {
	if p := lookback.New(nil).Part(nil); p.Title != "No output goes to it" || p.At != nil {
		t.Errorf("it says %+v", p)
	}
}
