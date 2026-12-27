package simapp

import (
	"fmt"
	"strings"
	"time"

	"github.com/toblu96/taktwin/internal/exercise"
)

// How long someone works on an exercise without a new line passing its check before the mentor
// speaks up, and after how long without doing anything they were away.
const (
	stuckAfter = 20 * time.Minute
	awayAfter  = 5 * time.Minute
)

// What the mentor says when the clock is due: to take one thing at a time, and after as long
// again to ask someone.
const (
	nudgeOne = "one"
	nudgeAsk = "ask"
)

// clock is how long someone has worked on the exercise of a project since a line of its check
// passed that never had before. Only work counts: what is done in any window of the app, and a
// check that runs. It speaks up twice, and then not again before the next new line.
type clock struct {
	project, exercise string
	last              time.Time
	work              time.Duration
	// best is how many lines the best check passed, said how many of the two nudges were given,
	// and done that the last check passed.
	best, said int
	done       bool
	// failed is the line at which the last check failed, of that many.
	failed *exercise.Check
	of     int
}

// on goes over to the exercise of a project, from the start if it is another one.
func (c *clock) on(project, exercise string) {
	if c.project != project || c.exercise != exercise {
		*c = clock{project: project, exercise: exercise}
	}
}

// act counts the time since the last thing that was done, unless it was a break.
func (c *clock) act(now time.Time) {
	if gap := now.Sub(c.last); !c.last.IsZero() && gap <= awayAfter {
		c.work += gap
	}
	c.last = now
}

// checked notes how a check that ran to its end went. It has run since the last thing done, so
// all of it counts, however long it took.
func (c *clock) checked(now time.Time, st CheckState) {
	c.work += now.Sub(c.last)
	c.last = now
	good := 0
	for _, l := range st.Lines {
		if l.OK {
			good++
		}
	}
	switch {
	case passed(st):
		c.work, c.said, c.done, c.failed = 0, 0, true, nil
	case good > c.best || c.done:
		c.work, c.said, c.done = 0, 0, false
	}
	c.best = max(c.best, good)
	if n := len(st.Lines); n > 0 && !st.Lines[n-1].OK {
		line := st.Lines[n-1]
		c.failed, c.of = &line, len(st.Planned)
	}
}

// due is what the mentor has to say by now, or "".
func (c *clock) due() string {
	switch {
	case c.done || c.said >= 2 || c.work < stuckAfter*time.Duration(c.said+1):
		return ""
	case c.said == 0:
		return nudgeOne
	}
	return nudgeAsk
}

// Nudge is what the mentor says to someone who does not get any further.
type Nudge struct {
	// Stage is "one", to take one thing at a time, or "ask", to ask someone, and "" for nothing.
	Stage string `json:"stage"`
	// Line is the line at which the last check failed, "" before the first.
	Line string `json:"line"`
}

// nudged runs f with the clock of the open project's exercise, if it has one that goes with the
// mentor.
func (s *Service) nudged(f func(c *clock)) {
	if !(SettingsService{}).Mentor() {
		return
	}
	s.mu.Lock()
	project, id := s.proj.key(), s.exercise
	s.mu.Unlock()
	if project == "" || id == "" {
		return
	}
	if ex, err := s.library().Exercise(id); err != nil || ex.NoMentor || len(ex.Lesson) > 0 {
		return
	}
	s.check.mu.Lock()
	defer s.check.mu.Unlock()
	s.check.clock.on(project, id)
	f(&s.check.clock)
}

// Worked tells the clock that someone does something in a window of the app, and gives what the
// mentor has to say. It stays due until Nudge says that it is being said.
func (s *Service) Worked() Nudge {
	var n Nudge
	s.nudged(func(c *clock) {
		if !s.check.state.Running {
			c.act(time.Now())
		}
		if n.Stage = c.due(); n.Stage != "" && c.failed != nil {
			n.Line = c.failed.Line
		}
	})
	return n
}

// Nudge says that a window is about to say what is due, and whether it is to: another window may
// have said it already.
func (s *Service) Nudge(stage string) bool {
	yes := false
	s.nudged(func(c *clock) {
		if yes = stage != "" && c.due() == stage; yes {
			c.said++
		}
	})
	return yes
}

// Question is a text to ask someone for help with: the exercise, the line at which its last
// check failed, and what was measured then.
func (s *Service) Question() (string, error) {
	s.mu.Lock()
	id := s.exercise
	s.mu.Unlock()
	ex, err := s.library().Exercise(id)
	if err != nil {
		return "", err
	}
	var line *exercise.Check
	of := 0
	s.nudged(func(c *clock) { line, of = c.failed, c.of })
	if line == nil {
		return fmt.Sprintf("I need help with the exercise “%s” in Taktwin. I have not checked it yet.", ex.Name), nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "I need help with the exercise “%s” in Taktwin.\n\nThe check stops at line %d of %d, “%s”.", ex.Name, line.Index+1, of, line.Line)
	if line.Missed != "" {
		b.WriteString(" " + fullStop(line.Missed))
	}
	for _, r := range line.Reasons {
		b.WriteString(" " + fullStop(r))
	}
	if r, err := s.recorder(); err == nil {
		last := r.Last()
		for i := len(last.Moments) - 1; i >= 0; i-- {
			// Of several chains, none is the one to tell about.
			m := last.Moments[i]
			if !m.Open || m.Number == "" || m.Chain != "" || m.PLC != "" {
				continue
			}
			fmt.Fprintf(&b, "\n\nThe program was in step %s", m.Number)
			if m.Name != "" {
				fmt.Fprintf(&b, ", “%s”", m.Name)
			}
			b.WriteString(strings.TrimRight(". "+strings.Join(m.Facts, " "), " "))
			break
		}
	}
	return b.String(), nil
}

// fullStop ends a text with a full stop, if it has none.
func fullStop(s string) string { return strings.TrimSuffix(strings.TrimSpace(s), ".") + "." }
