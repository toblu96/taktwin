// Package review looks a program over once it works, and says what would make it easier to read
// and to change: things left over, steps without a name, a layout that is off. It never says
// whether a program is right, which is for a check to find out, and it needs nothing written for a
// station or an exercise. Every rule speaks at most once, of all its places, and only where the
// program's text shows it for certain.
package review

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/toblu96/taktwin/internal/lookback"
	"github.com/toblu96/taktwin/st"
)

// Place is a line of a program, and what is there, in a word or two.
type Place struct {
	File string `json:"file"`
	Line int    `json:"line"`
	What string `json:"what"`
}

// Finding is what one rule has to say, of one place or more. Names of the program stand in
// backticks in its texts.
type Finding struct {
	// Rule tells findings apart, also from one look to the next.
	Rule   string  `json:"rule"`
	Title  string  `json:"title"`
	Text   string  `json:"text"`
	Places []Place `json:"places"`
	// Fix says that the app can put it right by itself.
	Fix bool `json:"fix"`
}

// Program is what is looked over: its files by name, of which Own are the ones the student
// writes, the programs its task calls, and the variables the app itself reads, such as the one
// with the step.
type Program struct {
	Files  map[string]string
	Own    []string
	Called []string
	Read   []string
	// Steps says whether the rules for step chains speak too.
	Steps bool
}

// Look looks a program over and gives what it finds, the most useful first. ok is false where a
// file does not read as a program, so that nothing can be said yet.
func Look(p Program) (found []Finding, ok bool) {
	l := look{Program: p, files: map[string]*st.File{}}
	for name, src := range p.Files {
		f, err := st.Parse(name, src)
		if err != nil {
			return nil, false
		}
		l.files[name] = f
	}
	l.gather()
	rules := []func() Finding{l.uncalled, l.never, l.unused, l.comments, l.numbers, l.layout}
	if p.Steps {
		l.chains = lookback.Chains(p.Files)
		rules = []func() Finding{l.order, l.stays, l.lonely, l.uncalled, l.never, l.unused, l.comments, l.names, l.numbers, l.layout}
	}
	found = []Finding{}
	for _, rule := range rules {
		f := rule()
		f.Places = slices.DeleteFunc(f.Places, func(p Place) bool { return !slices.Contains(l.Own, p.File) })
		if len(f.Places) == 0 {
			continue
		}
		slices.SortStableFunc(f.Places, func(a, b Place) int { return cmp.Or(strings.Compare(a.File, b.File), a.Line-b.Line) })
		found = append(found, f)
	}
	return found, true
}

type look struct {
	Program
	files  map[string]*st.File
	pous   []*st.POUDecl
	chains []lookback.Chain
	// reads and writes count where each POU, by its place in pous, takes a name's value and gives
	// it one. elsewhere are the names after a dot, which can be a variable of any POU.
	reads, writes []map[string]int
	elsewhere     map[string]bool
	// called are the names that are called, with types those that a variable has as its type.
	called []map[string]bool
	types  map[string]bool
}

var up = strings.ToUpper

func (l *look) gather() {
	l.elsewhere, l.types = map[string]bool{}, map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(l.files)) {
		for _, d := range l.files[name].Decls {
			st.Walk(d, func(n any) {
				if t, ok := n.(*st.TypeRef); ok {
					l.types[up(t.Name)] = true
				}
			})
			p, ok := d.(*st.POUDecl)
			if !ok {
				continue
			}
			reads, writes, called := map[string]int{}, map[string]int{}, map[string]bool{}
			target := map[*st.Ident]bool{}
			st.Walk(p, func(n any) {
				switch n := n.(type) {
				case *st.AssignStmt:
					if id, ok := n.Target.(*st.Ident); ok {
						target[id] = true
						writes[up(id.Name)]++
					}
				case *st.CallExpr:
					if id, ok := n.Func.(*st.Ident); ok {
						called[up(id.Name)] = true
					}
					for _, a := range n.Args {
						if id, ok := a.Value.(*st.Ident); ok && a.Output {
							target[id] = true
							writes[up(id.Name)]++
						}
					}
				case *st.MemberExpr:
					l.elsewhere[up(n.Name)] = true
				case *st.Ident:
					if !target[n] {
						reads[up(n.Name)]++
					}
				}
			})
			l.pous = append(l.pous, p)
			l.reads, l.writes, l.called = append(l.reads, reads), append(l.writes, writes), append(l.called, called)
		}
	}
}

// some writes "one" or "3 things" for the places of a finding.
func some(n int, one, more string) string {
	if n == 1 {
		return one
	}
	return fmt.Sprintf(more, n)
}

// order finds outputs that a step switches below the line that says when it goes on.
func (l *look) order() Finding {
	f := Finding{Rule: "order", Text: "First write what happens, then when it goes on. Then each step reads from top to bottom."}
	steps := 0
	for _, c := range l.chains {
		for _, s := range c.Steps {
			for _, late := range s.Late {
				f.Places = append(f.Places, Place{s.File, late.Line, fmt.Sprintf("Step %s: `%s`", s.Number, late.Name)})
			}
			if len(s.Late) > 0 {
				steps++
				f.Title = some(steps, fmt.Sprintf("Step %s switches something after its condition", s.Number), "%d steps switch something after their condition")
			}
		}
	}
	return f
}

// each makes a finding of the steps that a rule picks.
func (l *look) each(f Finding, one, more string, picks func(lookback.Step) bool) Finding {
	for _, c := range l.chains {
		for _, s := range c.Steps {
			if picks(s) {
				f.Places = append(f.Places, Place{s.File, s.Line, "Step " + s.Number})
				f.Title = some(len(f.Places), fmt.Sprintf(one, s.Number), more)
			}
		}
	}
	return f
}

func (l *look) stays() Finding {
	return l.each(Finding{Rule: "stays", Text: "Once there, the chain stays there. Is it meant to end?"},
		"Nothing leads out of step %s", "Nothing leads out of %d steps", func(s lookback.Step) bool { return s.Stays })
}

func (l *look) lonely() Finding {
	return l.each(Finding{Rule: "lonely", Text: "No line goes there, so what stands there never runs. Is it still needed?"},
		"Nothing leads to step %s", "Nothing leads to %d steps", func(s lookback.Step) bool { return s.Lonely })
}

func (l *look) names() Finding {
	all := 0
	for _, c := range l.chains {
		all += len(c.Steps)
	}
	return l.each(Finding{Rule: "names", Text: "A short comment beside the number, as `(* wait for a carton *)`, says what a step is for."},
		"Step %s has no name", "%d of "+strconv.Itoa(all)+" steps have no name", func(s lookback.Step) bool {
			return s.Name == "" && s.Number != "" && s.Number[0] >= '0' && s.Number[0] <= '9'
		})
}

// uncalled finds function blocks that are used but never called.
func (l *look) uncalled() Finding {
	f := Finding{Rule: "uncalled", Text: "It is used, but a function block only works while the program calls it."}
	l.variables(func(i int, b *st.VarBlock, d *st.VarDecl, name string, at st.Pos) {
		if l.isBlock(d.Type) && b.Kind == st.VarLocal && !l.called[i][up(name)] && l.reads[i][up(name)] > 0 && l.passed(i, name) == 0 {
			f.Places = append(f.Places, Place{at.File, at.Line, "`" + name + "`"})
			f.Title = some(len(f.Places), fmt.Sprintf("Nothing calls `%s`", name), "Nothing calls %d function blocks")
		}
	})
	return f
}

// passed counts where a variable is handed to a call as it is, which may then call it.
func (l *look) passed(i int, name string) (n int) {
	st.Walk(l.pous[i].Body, func(x any) {
		if c, ok := x.(*st.CallExpr); ok {
			for _, a := range c.Args {
				if id, ok := a.Value.(*st.Ident); ok && strings.EqualFold(id.Name, name) {
					n++
				}
			}
		}
	})
	return n
}

var blocks = func() map[string]bool {
	m := map[string]bool{}
	for _, e := range st.Library() {
		m[up(e.Name)] = e.Kind == "fb"
	}
	return m
}()

func (l *look) isBlock(t *st.TypeRef) bool {
	return t != nil && len(t.Dims) == 0 && (blocks[up(t.Name)] || slices.ContainsFunc(l.pous, func(p *st.POUDecl) bool { return p.Kind == st.KindFunctionBlock && strings.EqualFold(p.Name, t.Name) }))
}

// variables visits the variables of every POU, i being its place in pous.
func (l *look) variables(visit func(i int, b *st.VarBlock, d *st.VarDecl, name string, at st.Pos)) {
	for i, p := range l.pous {
		for _, b := range p.Vars {
			for _, d := range b.Vars {
				for k, name := range d.Names {
					visit(i, b, d, name, d.NamePos[k])
				}
			}
		}
	}
}

// unused finds what nothing uses: variables that no line reads, and programs, function blocks and
// functions that nothing calls. An output of a function block may be there for others to read.
func (l *look) unused() Finding {
	f := Finding{Rule: "unused", Text: "Was it meant for something, or can it go?"}
	var names []string
	add := func(at st.Pos, name, why string) {
		names = append(names, "`"+name+"`")
		f.Places = append(f.Places, Place{at.File, at.Line, "`" + name + "`" + why})
	}
	free := func(name string) bool {
		return !l.elsewhere[up(name)] && !slices.ContainsFunc(l.Read, func(r string) bool { return strings.EqualFold(r, name) })
	}
	l.variables(func(i int, b *st.VarBlock, d *st.VarDecl, name string, at st.Pos) {
		if !slices.Contains(l.Own, at.File) || !free(name) || l.reads[i][up(name)] > 0 || b.Kind == st.VarExternal {
			return
		}
		switch {
		case l.writes[i][up(name)] == 0:
			add(at, name, "")
		case b.Kind == st.VarLocal || b.Kind == st.VarTemp:
			if d.At == "" {
				add(at, name, ": set, never read")
			}
		}
	})
	for _, name := range l.Own {
		if l.files[name] == nil {
			continue
		}
		for _, d := range l.files[name].Decls {
			switch d := d.(type) {
			case *st.GlobalDecl:
				for _, v := range d.Vars.Vars {
					for k, n := range v.Names {
						if free(n) && !slices.ContainsFunc(slices.Concat(l.reads, l.writes), func(m map[string]int) bool { return m[up(n)] > 0 }) {
							add(v.NamePos[k], n, "")
						}
					}
				}
			case *st.POUDecl:
				if d.Kind == st.KindProgram && !slices.ContainsFunc(l.Called, func(c string) bool { return strings.EqualFold(c, d.Name) }) && !l.calls(d.Name) {
					add(d.Pos, d.Name, ": the task does not call it")
				} else if d.Kind != st.KindProgram && !l.types[up(d.Name)] && !l.calls(d.Name) {
					add(d.Pos, d.Name, "")
				}
			}
		}
	}
	switch len(names) {
	case 0:
	case 1:
		f.Title = "Nothing uses " + names[0]
	case 2:
		f.Title = "Nothing uses " + names[0] + " and " + names[1]
		f.Text = "Were they meant for something, or can they go?"
	default:
		f.Title = fmt.Sprintf("Nothing uses %d names", len(names))
		f.Text = "Were they meant for something, or can they go?"
	}
	return f
}

func (l *look) calls(name string) bool {
	return slices.ContainsFunc(l.called, func(m map[string]bool) bool { return m[up(name)] })
}

// never finds lines that can never run: after a RETURN or EXIT, or under a condition that is FALSE.
func (l *look) never() Finding {
	f := Finding{Rule: "never", Text: "Something before them keeps the program from ever getting there."}
	add := func(s st.Stmt) {
		at := st.StmtPos(s)
		f.Places = append(f.Places, Place{at.File, at.Line, ""})
		f.Title = some(len(f.Places), fmt.Sprintf("Line %d never runs", at.Line), "The lines at %d places never run")
	}
	var list func(lines []st.Stmt)
	list = func(lines []st.Stmt) {
		for i, s := range lines {
			switch s := s.(type) {
			case *st.ReturnStmt, *st.ExitStmt, *st.ContinueStmt:
				if i+1 < len(lines) {
					add(lines[i+1])
					return
				}
			case *st.IfStmt:
				for k, c := range s.Conds {
					if lit, ok := c.(*st.Literal); ok && strings.EqualFold(lit.Text, "FALSE") && len(s.Thens[k]) > 0 {
						add(s.Thens[k][0])
						continue
					}
					list(s.Thens[k])
				}
				list(s.Else)
			case *st.CaseStmt:
				for _, c := range s.Clauses {
					list(c.Body)
				}
				list(s.Else)
			case *st.ForStmt:
				list(s.Body)
			case *st.WhileStmt:
				list(s.Body)
			case *st.RepeatStmt:
				list(s.Body)
			}
		}
	}
	for _, p := range l.pous {
		list(p.Body)
	}
	return f
}

// comments finds lines of a program that were put into a comment: those that read as statements.
func (l *look) comments() Finding {
	f := Finding{Rule: "comments", Text: "Are they still needed? If not, take them out."}
	for _, name := range l.Own {
		for _, c := range comments(l.Files[name]) {
			if at := code(c); at >= 0 {
				f.Places = append(f.Places, Place{name, c.line + at, ""})
				f.Title = some(len(f.Places), "Program lines in a comment", "Program lines in %d comments")
			}
		}
	}
	return f
}

type comment struct {
	line int
	text string
}

// comments gives the comments of a source file, lines of // below each other as one.
func comments(src string) []comment {
	var out []comment
	r := []rune(src)
	is := func(i int, s string) bool { return i+1 < len(r) && string(r[i:i+2]) == s }
	line, last := 1, 0
	for i := 0; i < len(r); i++ {
		switch {
		case r[i] == '\n':
			line++
		case r[i] == '\'' || r[i] == '"':
			for q := r[i]; i+1 < len(r) && r[i+1] != q && r[i+1] != '\n'; i++ {
			}
			i++
		case is(i, "//"):
			from := i + 2
			for i+1 < len(r) && r[i+1] != '\n' {
				i++
			}
			text := string(r[min(from, len(r)):min(i+1, len(r))])
			if last == line-1 && len(out) > 0 {
				out[len(out)-1].text += "\n" + text
			} else {
				out = append(out, comment{line, text})
			}
			last = line
		case is(i, "(*"):
			c, depth := comment{line: line}, 1
			from := i + 2
			for i += 2; i < len(r); i++ {
				if is(i, "(*") {
					depth++
					i++
				} else if is(i, "*)") {
					if depth--; depth == 0 {
						break
					}
					i++
				} else if r[i] == '\n' {
					line++
				}
			}
			c.text = string(r[min(from, len(r)):min(i, len(r))])
			out = append(out, c)
			i++
		}
	}
	return out
}

// code says at which line of a comment a statement stands, or gives -1. The whole comment can be
// one, or a single line of it.
func code(c comment) int {
	reads := func(text string) bool {
		if !strings.ContainsAny(text, ";") {
			return false
		}
		f, err := st.Parse("", "PROGRAM p\n"+text+"\nEND_PROGRAM")
		if err != nil || len(f.Decls) != 1 {
			return false
		}
		p, ok := f.Decls[0].(*st.POUDecl)
		return ok && slices.ContainsFunc(p.Body, func(s st.Stmt) bool { _, empty := s.(*st.EmptyStmt); return !empty })
	}
	lines := strings.Split(c.text, "\n")
	first := slices.IndexFunc(lines, func(s string) bool { return strings.TrimSpace(s) != "" })
	if first >= 0 && reads(c.text) {
		return first
	}
	return slices.IndexFunc(lines, reads)
}

// wait matches a time, and none one of no length.
var (
	wait = regexp.MustCompile(`(?i)^(L?TIME|L?T)#`)
	none = regexp.MustCompile(`#0*[a-zA-Z]*$`)
)

// spelled gives a literal as the program has it, which the reader of programs writes in capitals.
func (l *look) spelled(lit *st.Literal) string {
	lines := strings.Split(l.Files[lit.Pos.File], "\n")
	if lit.Pos.Line <= len(lines) {
		r := []rune(lines[lit.Pos.Line-1])
		if from, to := lit.Pos.Col-1, lit.Pos.Col-1+len([]rune(lit.Text)); from >= 0 && to <= len(r) && strings.EqualFold(string(r[from:to]), lit.Text) {
			return string(r[from:to])
		}
	}
	return lit.Text
}

// numbers finds a time or a number that is written out again and again for the same thing: given
// to the same variable or input.
func (l *look) numbers() Finding {
	type use struct{ value, to string }
	places, spelled := map[use][]Place{}, map[string]string{}
	note := func(e st.Expr, to string) {
		lit, ok := e.(*st.Literal)
		if !ok || to == "" {
			return
		}
		n, err := strconv.ParseFloat(strings.ReplaceAll(lit.Text, "_", ""), 64)
		if wait.MatchString(lit.Text) && !none.MatchString(lit.Text) || err == nil && (n >= 10 || n <= -10) {
			k := use{up(lit.Text), up(to)}
			if spelled[k.value] == "" {
				spelled[k.value] = l.spelled(lit)
			}
			places[k] = append(places[k], Place{lit.Pos.File, lit.Pos.Line, ""})
		}
	}
	steps := map[string]bool{}
	for _, p := range l.pous {
		st.Walk(p.Body, func(n any) {
			if c, ok := n.(*st.CaseStmt); ok {
				if id, ok := c.Value.(*st.Ident); ok {
					steps[up(id.Name)] = true
				}
			}
		})
	}
	// What the step comes from is a step too, as nextStep.
	for _, p := range l.pous {
		st.Walk(p.Body, func(n any) {
			if a, ok := n.(*st.AssignStmt); ok {
				from, ok1 := a.Value.(*st.Ident)
				if to, ok2 := a.Target.(*st.Ident); ok1 && ok2 && steps[up(to.Name)] {
					steps[up(from.Name)] = true
				}
			}
		})
	}
	for _, p := range l.pous {
		st.Walk(p.Body, func(n any) {
			switch n := n.(type) {
			case *st.AssignStmt:
				if id, ok := n.Target.(*st.Ident); ok && !steps[up(id.Name)] {
					note(n.Value, id.Name)
				}
			case *st.CallExpr:
				if _, ok := n.Func.(*st.Ident); ok {
					for _, a := range n.Args {
						note(a.Value, a.Name)
					}
				}
			}
		})
	}
	f := Finding{Rule: "numbers"}
	for _, k := range slices.SortedFunc(maps.Keys(places), func(a, b use) int { return strings.Compare(a.value+a.to, b.value+b.to) }) {
		own := slices.DeleteFunc(places[k], func(p Place) bool { return !slices.Contains(l.Own, p.File) })
		if len(own) < 3 || len(own) <= len(f.Places) {
			continue
		}
		f.Places = own
		f.Title = fmt.Sprintf("`%s` stands in %d places", spelled[k.value], len(own))
		f.Text = "Is it always the same thing? As a constant with a name, it would stand in one place."
	}
	return f
}

// layout finds the files that Format would lay out in another way.
func (l *look) layout() Finding {
	f := Finding{Rule: "layout", Text: "What belongs inside something stands further in. The app can do that for you.", Fix: true}
	for _, name := range l.Own {
		src := l.Files[name]
		out, err := st.Format(name, src)
		if err != nil || out == src {
			continue
		}
		a, b := strings.Split(src, "\n"), strings.Split(out, "\n")
		at := 0
		for at < len(a)-1 && at < len(b) && a[at] == b[at] {
			at++
		}
		f.Places = append(f.Places, Place{name, at + 1, ""})
		f.Title = some(len(f.Places), "The layout is untidy", "The layout of %d files is untidy")
	}
	return f
}
