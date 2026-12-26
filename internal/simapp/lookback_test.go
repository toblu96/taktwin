package simapp

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/toblu96/taktwin/internal/plcio"
	"github.com/toblu96/taktwin/internal/plcprog"
)

// The last steps of a check that failed can be looked back at, with the station as it was, and the
// app knows whether anything changed since the last time. The next check starts afresh, and with
// the mentor switched off nothing is recorded.
func TestAFailedCheckCanBeLookedBackAt(t *testing.T) {
	s, _ := newService(t)
	if _, err := s.NewProject("", Base{Exercise: "load-a-pallet"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(softPLCs.Close)
	p := NewProgramService(s)
	run := func() {
		t.Helper()
		if res, err := p.Download("", ""); err != nil || !res.OK {
			t.Fatalf("%+v, %v", res, err)
		}
		if err := p.Start(""); err != nil {
			t.Fatal(err)
		}
	}
	run()
	if err := s.SetPLCFor("", PLCConfig{Mode: PLCSoft}); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.SetPLCFor("", PLCConfig{Mode: PLCNone}) }()
	waitFor(t, "the connection", func() bool { l := linkOf(s); return l != nil && l.State == plcio.LinkConnected })
	s.SetSpeed(20)
	check := func() CheckState {
		t.Helper()
		if err := s.StartCheck("load-a-pallet"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.LastSteps(); err == nil {
			t.Error("the last steps are there while the check still runs")
		}
		waitFor(t, "the check to fail", func() bool { return !s.Check().Running })
		return s.Check()
	}

	st := check()
	if passed(st) || !st.Recorded || st.Fails != 1 || st.Unchanged {
		t.Fatalf("the first check: %+v", st)
	}
	steps, err := s.LastSteps()
	if err != nil || steps.Signals || len(steps.Moments) == 0 || !steps.Moments[len(steps.Moments)-1].Open {
		t.Fatalf("its last steps: %+v, %v", steps, err)
	}
	if snap, err := s.LastMoment(steps.From); err != nil || len(snap.States) == 0 || snap.Time > s.engine.Snapshot().Time-1 {
		t.Errorf("the station as it was then: %v s, %v", snap.Time, err)
	}
	if part, err := s.LastPart("console"); err != nil || part.Title == "" || part.Text == "" {
		t.Errorf("of the console it says %+v, %v", part, err)
	}

	if st := check(); !st.Unchanged || st.Fails != 1 {
		t.Errorf("the same program again: %+v", st)
	}
	proj, _, _, _, err := p.project("", "")
	if err != nil {
		t.Fatal(err)
	}
	src, err := proj.Read("PLC_PRG.st")
	if err != nil {
		t.Fatal(err)
	}
	if err := proj.Write("PLC_PRG.st", src+"\n(* another try *)\n"); err != nil {
		t.Fatal(err)
	}
	run()
	if st := check(); st.Unchanged || st.Fails != 2 {
		t.Errorf("a changed program that fails at the same line: %+v", st)
	}

	line := st.Lines[len(st.Lines)-1].Line
	if q, err := s.Question(); err != nil || !strings.Contains(q, line) || !strings.Contains(q, "The program was in step ") {
		t.Errorf("the question to ask someone with: %q, %v", q, err)
	}

	if err := (SettingsService{}).SetMentor(false); err != nil {
		t.Fatal(err)
	}
	if st := check(); st.Recorded || !st.Paused {
		t.Errorf("without the mentor: %+v", st)
	}
	if _, err := s.LastSteps(); err == nil {
		t.Error("without the mentor there are last steps")
	}
}

// A teacher's programs have a chain of their own making: what the soft PLC loaded is what is read,
// not what the files say by now.
func TestTheSourcesAreThoseLoaded(t *testing.T) {
	proj, err := plcprog.Open(filepath.Join(t.TempDir(), "plc"), nil)
	if err != nil {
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
	if err := proj.Write("PLC_PRG.st", "PROGRAM PLC_PRG\nEND_PROGRAM\n"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(soft.Sources()["PLC_PRG.st"], "CASE") {
		t.Errorf("the sources are %q", soft.Sources())
	}
}
