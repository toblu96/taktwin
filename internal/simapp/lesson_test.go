package simapp

import (
	"slices"
	"strings"
	"testing"
)

// aLesson opens a project on the first lesson, as a student has it.
func aLesson(t *testing.T) (*Service, *LessonService, *ProgramService) {
	t.Helper()
	s, _ := newService(t)
	if _, err := s.NewProject("Lesson", Base{Exercise: "first-program"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(softPLCs.Close)
	p := NewProgramService(s)
	return s, NewLessonService(s, p), p
}

// writes puts a text into the lesson's program.
func writes(t *testing.T, s *Service, p *ProgramService, lines string) string {
	t.Helper()
	src := "PROGRAM PLC_PRG\nVAR\nEND_VAR\n" + lines + "\nEND_PROGRAM\n"
	if err := p.SaveFile(s.proj.key(), "cabinet", "", lessonFile, src); err != nil {
		t.Fatal(err)
	}
	return src
}

// A lesson is offered apart from the exercises, in the order its collection gives, and opens as a
// project with its first program, at its first step.
func TestALessonOpensAsAProject(t *testing.T) {
	s, l, p := aLesson(t)
	list := l.Lessons()
	if len(list) < 3 || list[2].ID != "step-chain" || list[0].ID != "first-program" || list[1].ID != "flashing-light" || list[0].Steps != 6 {
		t.Errorf("the lessons are %+v", list)
	}
	for _, e := range s.AllExercises() {
		if e.ID == "first-program" {
			t.Error("a lesson is among the exercises")
		}
	}
	src, err := p.ReadFile("", "", lessonFile)
	want, _ := Library().LessonProgram("first-program", 0)
	if err != nil || src != want {
		t.Errorf("the program is %q, not %q: %v", src, want, err)
	}
	st, err := l.State()
	if err != nil || st.At != 0 || st.Done != 0 || len(st.Steps) != 6 || !st.Steps[0].Sees || st.Steps[0].Solves || !st.Steps[3].Solves {
		t.Errorf("the lesson is %+v, %v", st, err)
	}
	if info := s.Project(); info.LessonSteps != 6 || info.Lesson == nil || info.Lesson.Done != 0 {
		t.Errorf("the project says %+v", info)
	}
	if err := s.StartCheck("first-program"); err == nil {
		t.Error("a lesson has a check")
	}
}

// A step that waits for the station is done once someone does it there, however short the button
// is pressed; the next opens only then, and the project keeps how far it is.
func TestALessonNoticesTheStation(t *testing.T) {
	s, l, _ := aLesson(t)
	if _, err := l.GoTo(1); err == nil {
		t.Error("the second step is open at once")
	}
	if _, err := l.State(); err != nil {
		t.Fatal(err)
	}
	done := func() bool { st, _ := l.State(); return st.Done == 1 }
	if done() {
		t.Fatal("the step is done by itself")
	}
	if err := s.SetControl("console.start", true); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the button to be seen", func() bool { return s.Project().Lesson.Done == 1 })
	st, err := l.GoTo(1)
	if err != nil || st.At != 1 || st.Done != 1 {
		t.Errorf("after the first step: %+v, %v", st, err)
	}
	if st, err = l.GoTo(0); err != nil || st.At != 0 || st.Done != 1 {
		t.Errorf("back at the first step: %+v, %v", st, err)
	}
	path := s.Project().Path
	s.CloseProject()
	if _, err := s.OpenProjectFile(path, OpenOptions{}); err != nil {
		t.Fatal(err)
	}
	if st, err := l.State(); err != nil || st.Done != 1 {
		t.Errorf("opened again, the lesson is %+v, %v", st, err)
	}
}

// A lesson on a step chain shows which step it is in, so a step of the lesson can wait for that.
func TestALessonSeesTheStepChain(t *testing.T) {
	s, _ := newService(t)
	if _, err := s.NewProject("Chain", Base{Exercise: "step-chain"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(softPLCs.Close)
	p := NewProgramService(s)
	l := NewLessonService(s, p)
	if st, err := l.State(); err != nil || !st.Steps[0].Sees || !st.Steps[0].Drives {
		t.Fatalf("the first step is %+v, %v", st, err)
	}
	if res, err := p.Run("", ""); err != nil || !res.OK {
		t.Fatalf("%+v, %v", res, err)
	}
	if err := s.RunAction("belt.put", map[string]string{"kind": "carton-large"}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "step 10 to be seen", func() bool { return s.Project().Lesson.Done == 1 })
}

// Running the program is what a step can wait for, and what it then does; asking what is missing
// does not finish it. A step can be begun again, and passed over.
func TestALessonJudgesTheProgram(t *testing.T) {
	s, l, p := aLesson(t)
	skip := func() {
		t.Helper()
		st, err := l.Skip()
		if err == nil && st.Done < len(st.Steps) {
			_, err = l.GoTo(st.Done)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	skip()
	if v, err := l.Judge("", false, false); err != nil || v.OK {
		t.Errorf("without a run: %+v, %v", v, err)
	}
	if v, err := l.Judge("", true, false); err != nil || !v.OK || s.Project().Lesson.Done != 2 {
		t.Errorf("run: %+v, %v", v, err)
	}
	if _, err := l.GoTo(2); err != nil {
		t.Fatal(err)
	}
	skip()
	if at := s.Project().Lesson.At; at != 3 {
		t.Fatalf("the lesson is at step %d", at+1)
	}
	if lines, err := l.Solution(); err != nil || !slices.Equal(lines, []string{"lGreen := start;"}) {
		t.Errorf("the solution is %q, %v", lines, err)
	}
	wrong := writes(t, s, p, "lAmber := start;")
	if v, err := l.Judge(wrong, true, false); err != nil || v.OK || !strings.Contains(v.Say, "lGreen") {
		t.Errorf("the wrong light: %+v, %v", v, err)
	}
	right := writes(t, s, p, "lGreen := start;")
	if v, err := l.Judge(right, false, true); err != nil || !v.OK || s.Project().Lesson.Done != 3 {
		t.Errorf("asked before a run: %+v, %v, %d done", v, err, s.Project().Lesson.Done)
	}
	if v, err := l.Judge("", true, false); err != nil || !v.OK || s.Project().Lesson.Done != 4 {
		t.Errorf("the right light: %+v, %v", v, err)
	}
	if err := l.StartStep(); err != nil {
		t.Fatal(err)
	}
	src, _ := p.ReadFile("", "", lessonFile)
	if want, _ := Library().LessonProgram("first-program", 3); src != want {
		t.Errorf("begun again, the program is %q", src)
	}
	// The last step has no solution before it is done.
	if _, err := l.GoTo(4); err != nil {
		t.Fatal(err)
	}
	skip()
	if _, err := l.Solution(); err == nil {
		t.Error("the last step shows its solution")
	}
	if _, err := l.Skip(); err != nil {
		t.Fatal(err)
	}
	if lines, err := l.Solution(); err != nil || !slices.Equal(lines, []string{"lAmber := cartonAtStart;"}) {
		t.Errorf("afterwards the solution is %q, %v", lines, err)
	}
}
