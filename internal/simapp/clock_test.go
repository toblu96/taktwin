package simapp

import (
	"testing"
	"time"

	"github.com/toblu96/taktwin/internal/exercise"
)

// hour is someone at an exercise, on a clock of its own.
type hour struct {
	clock
	now  time.Time
	said []string
}

// works has them do something every ten seconds for some minutes, and the mentor say what is due.
func (h *hour) works(minutes int) {
	for range minutes * 6 {
		h.now = h.now.Add(10 * time.Second)
		h.act(h.now)
		if d := h.due(); d != "" {
			h.clock.said++
			h.said = append(h.said, d)
		}
	}
}

// checks runs a check of five lines that takes half a minute and passes the first few.
func (h *hour) checks(good int) {
	st := CheckState{Planned: make([]exercise.Check, 5)}
	for i := range min(good+1, 5) {
		st.Lines = append(st.Lines, exercise.Check{Index: i, OK: i < good})
	}
	h.act(h.now)
	h.now = h.now.Add(30 * time.Second)
	h.checked(h.now, st)
}

func (h *hour) hears(t *testing.T, want ...string) {
	t.Helper()
	if len(h.said) != len(want) {
		t.Fatalf("the mentor said %q, not %q", h.said, want)
	}
	for i := range want {
		if h.said[i] != want[i] {
			t.Fatalf("the mentor said %q, not %q", h.said, want)
		}
	}
}

func anHour() *hour { return &hour{now: time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)} }

// Someone who gets a new line to pass now and then hears nothing.
func TestTheClockIsQuietWhileLinesPass(t *testing.T) {
	h := anHour()
	for good := range 5 {
		h.works(15)
		h.checks(good + 1)
	}
	h.hears(t)
}

// Twenty minutes of work without a new line bring the first nudge, as many again the second, and
// then it is quiet until a new line passes. A check that gets no further changes nothing.
func TestTheClockSpeaksUpTwice(t *testing.T) {
	h := anHour()
	h.works(5)
	h.checks(2)
	h.works(12)
	h.checks(1)
	h.works(7)
	h.hears(t)
	h.works(2)
	h.hears(t, nudgeOne)
	h.works(18)
	h.hears(t, nudgeOne)
	h.works(60)
	h.hears(t, nudgeOne, nudgeAsk)
	h.checks(3)
	h.works(19)
	h.hears(t, nudgeOne, nudgeAsk)
	h.works(2)
	h.hears(t, nudgeOne, nudgeAsk, nudgeOne)
}

// A break of more than five minutes does not count, a shorter one does, and a check does however
// long it runs.
func TestABreakIsNoWork(t *testing.T) {
	h := anHour()
	h.works(10)
	h.now = h.now.Add(2 * time.Hour)
	h.works(9)
	h.hears(t)
	h.now = h.now.Add(4 * time.Minute)
	h.works(1)
	h.hears(t, nudgeOne)

	h = anHour()
	h.works(10)
	h.now = h.now.Add(11 * time.Minute)
	h.checked(h.now, CheckState{Lines: []exercise.Check{{}}})
	h.works(1)
	h.hears(t, nudgeOne)
}

// Once the check has passed, nobody is told anything, unless a later one fails: then it starts
// afresh.
func TestTheClockStopsWithAPassedCheck(t *testing.T) {
	h := anHour()
	h.checks(5)
	h.works(90)
	h.hears(t)
	h.checks(2)
	h.works(19)
	h.hears(t)
	h.works(2)
	h.hears(t, nudgeOne)
}

// Another exercise, or another project, starts afresh.
func TestTheClockIsOfOneProject(t *testing.T) {
	h := anHour()
	h.on("a", "x")
	h.works(19)
	h.on("a", "x")
	h.on("b", "x")
	h.works(19)
	h.hears(t)
}

// The app says what is due to one window only, and only for an exercise with the mentor; the
// question to ask someone with names the exercise.
func TestOneWindowSaysWhatIsDue(t *testing.T) {
	s, _ := newService(t)
	if _, err := s.NewProject("", Base{Exercise: "load-a-pallet"}); err != nil {
		t.Fatal(err)
	}
	if n := s.Worked(); n.Stage != "" || s.Nudge("") || s.Nudge(nudgeOne) {
		t.Fatalf("at the start there is something to say: %+v", n)
	}
	s.check.clock.work = stuckAfter
	if n := s.Worked(); n.Stage != nudgeOne || n.Line != "" {
		t.Fatalf("after twenty minutes: %+v", n)
	}
	if err := (SettingsService{}).SetMentor(false); err != nil {
		t.Fatal(err)
	}
	if s.Worked().Stage != "" || s.Nudge(nudgeOne) {
		t.Error("it speaks up with the mentor switched off")
	}
	if err := (SettingsService{}).SetMentor(true); err != nil {
		t.Fatal(err)
	}
	if !s.Nudge(nudgeOne) || s.Nudge(nudgeOne) || s.Worked().Stage != "" {
		t.Error("not said once, in one window")
	}
	if q, err := s.Question(); err != nil || q != "I need help with the exercise “Load a pallet” in Taktwin. I have not checked it yet." {
		t.Errorf("the question: %q, %v", q, err)
	}
}
