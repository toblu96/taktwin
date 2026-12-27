// Package lookback looks back at a check that failed: it records the station while the check
// runs, and tells from the recording and from the program's text what the last steps did. It says
// only what was measured, or what the text shows for certain, so that a student can find the
// mistake, and it needs nothing written for a station, an exercise or a program.
package lookback

import (
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/toblu96/taktwin/st"
)

// chart is what a program's text says about its step chains and its inputs and outputs.
//
// A name in it is a variable's key: its name in capitals, after the program or function block it
// is declared in and a dot, or alone for a global one. The variables of a function block have the
// same key in each of its instances. An input or output is a key too: its address, as %QX0.1.
type chart struct {
	chains []chain
	// at is the address of the variables declared at one, and as what each input is also called.
	at map[string]string
	// sets are the places that set a variable, by its key.
	sets map[string][]set

	lines  map[string][]string
	pous   map[string]*st.POUDecl
	vars   map[string]*variable
	lists  map[string]bool
	consts map[string]int64
	// calls are the calls of function blocks, which hand variables on.
	calls []call
}

type variable struct {
	typ, at string
	init    st.Expr
}

// set is a place that sets a variable: the value it gets, and what that is in the program's
// words. From is the key of the variable it is copied from, if it is a copy.
type set struct {
	pos   st.Pos
	value st.Expr
	scope string
	from  string
}

type call struct {
	scope, block string
	args         []st.Arg
}

// chain is a step chain: a CASE over a variable that its own steps set.
type chain struct {
	// path is the variable as a programming tool reads it, and name what tells the chain from
	// others of the program.
	path, name, key string
	steps           []step
	// goes are the variables that say where the chain goes on, itself among them.
	goes map[string]bool
	// shared says that several instances run the same lines, so that a line that ran is of any.
	shared bool
	// rest says that the CASE has an ELSE.
	rest bool
}

// step is one branch of the CASE.
type step struct {
	file      string
	line, end int
	labels    []label
	// number is what its label says and name its comment.
	number, name string
	ways         []way
	late         []Late
}

type label struct {
	name   string
	lo, hi int64
	isNum  bool
}

// way is a way on from a step: the place that says where the chain goes, and the conditions that
// all have to hold for it, none if it always does. line is where the innermost of them stands.
type way struct {
	at    st.Pos
	to    st.Expr
	line  int
	conds []st.Expr
	scope string
	// maybe says that the place runs also while the chain stays, as with SEL(go, 10, 20), so that
	// it running says nothing.
	maybe bool
}

// readChart reads the sources of a program, by file. What it cannot read it leaves out.
func readChart(files map[string]string) *chart {
	c := &chart{at: map[string]string{}, sets: map[string][]set{}, lines: map[string][]string{}, pous: map[string]*st.POUDecl{}, vars: map[string]*variable{}, lists: map[string]bool{}, consts: map[string]int64{}}
	names := slices.Sorted(maps.Keys(files))
	for _, name := range names {
		f, err := st.Parse(name, files[name])
		if err != nil {
			continue
		}
		c.lines[name] = strings.Split(files[name], "\n")
		c.lists[strings.ToUpper(strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)))] = true
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *st.POUDecl:
				up := strings.ToUpper(d.Name)
				c.pous[up] = d
				for _, b := range d.Vars {
					c.declare(up+".", b)
				}
			case *st.GlobalDecl:
				c.declare("", d.Vars)
			case *st.TypeDecl:
				for _, t := range d.Types {
					next := int64(0)
					for _, v := range t.Enum {
						if n, ok := c.number("", v.Value); ok {
							next = n
						}
						c.consts[strings.ToUpper(v.Name)] = next
						c.consts[strings.ToUpper(t.Name+"."+v.Name)] = next
						next++
					}
				}
			}
		}
	}
	pous := slices.Sorted(maps.Keys(c.pous))
	for _, p := range pous {
		c.walk(p, c.pous[p].Body)
	}
	c.handOn()
	for _, p := range pous {
		c.findChains(p, c.pous[p].Body)
	}
	slices.SortStableFunc(c.chains, func(a, b chain) int { return len(b.steps) - len(a.steps) })
	return c
}

func (c *chart) declare(prefix string, b *st.VarBlock) {
	for _, d := range b.Vars {
		for _, n := range d.Names {
			key := prefix + strings.ToUpper(n)
			v := &variable{at: strings.ToUpper(d.At), init: d.Init}
			if d.Type != nil {
				v.typ = strings.ToUpper(d.Type.Name)
			}
			c.vars[key] = v
			if v.at != "" {
				c.at[key] = v.at
			}
			if n, ok := c.number(strings.TrimSuffix(prefix, "."), d.Init); ok && b.Constant {
				c.consts[key] = n
			}
		}
	}
}

// key is the variable an expression names, as seen from a program or function block, or "".
func (c *chart) key(scope string, e st.Expr) string {
	switch e := e.(type) {
	case *st.ParenExpr:
		return c.key(scope, e.X)
	case *st.Ident:
		up := strings.ToUpper(e.Name)
		if strings.HasPrefix(up, "%") {
			return up
		}
		if _, ok := c.vars[scope+"."+up]; ok {
			return scope + "." + up
		}
		if _, ok := c.vars[up]; ok {
			return up
		}
	case *st.MemberExpr:
		up := strings.ToUpper(e.Name)
		if x, ok := e.X.(*st.Ident); ok && c.vars[scope+"."+strings.ToUpper(x.Name)] == nil {
			if c.lists[strings.ToUpper(x.Name)] && c.vars[up] != nil {
				return up
			}
			if k := strings.ToUpper(x.Name) + "." + up; c.vars[k] != nil {
				return k
			}
		}
		// A variable of a function block's instance.
		if v := c.vars[c.key(scope, e.X)]; v != nil && c.vars[v.typ+"."+up] != nil {
			return v.typ + "." + up
		}
	}
	return ""
}

// number is the value of a whole number, a constant or a value of an enumeration.
func (c *chart) number(scope string, e st.Expr) (int64, bool) {
	switch e := e.(type) {
	case nil:
		return 0, false
	case *st.ParenExpr:
		return c.number(scope, e.X)
	case *st.UnaryExpr:
		if n, ok := c.number(scope, e.X); ok && e.Op == "-" {
			return -n, true
		}
	case *st.Literal:
		return whole(e.Text)
	case *st.Ident:
		up := strings.ToUpper(e.Name)
		if n, ok := c.consts[scope+"."+up]; ok {
			return n, true
		}
		n, ok := c.consts[up]
		return n, ok
	case *st.MemberExpr:
		if x, ok := e.X.(*st.Ident); ok {
			if n, ok := c.consts[strings.ToUpper(x.Name+"."+e.Name)]; ok {
				return n, true
			}
			n, ok := c.consts[strings.ToUpper(e.Name)]
			return n, ok
		}
	}
	return 0, false
}

// whole reads a whole number as the language writes it, as 10, INT#10 or 16#0A.
func whole(text string) (int64, bool) {
	text = strings.ReplaceAll(text, "_", "")
	head, rest, ok := strings.Cut(text, "#")
	if !ok {
		n, err := strconv.ParseInt(text, 10, 64)
		return n, err == nil
	}
	if base, err := strconv.Atoi(head); err == nil && base >= 2 && base <= 16 {
		n, err := strconv.ParseInt(rest, base, 64)
		return n, err == nil
	}
	return whole(rest)
}

// walk collects what the statements set, and the blocks they call.
func (c *chart) walk(scope string, list []st.Stmt) {
	each(list, func(s st.Stmt) {
		switch s := s.(type) {
		case *st.AssignStmt:
			if k := c.key(scope, s.Target); k != "" {
				c.sets[k] = append(c.sets[k], set{pos: s.Pos, value: s.Value, scope: scope, from: c.key(scope, s.Value)})
			}
		case *st.CallStmt:
			if s.Call == nil {
				return
			}
			v := c.vars[c.key(scope, s.Call.Func)]
			block := ""
			if v != nil && c.pous[v.typ] != nil {
				block = v.typ
			}
			c.calls = append(c.calls, call{scope: scope, block: block, args: s.Call.Args})
			for _, a := range s.Call.Args {
				if k := c.key(scope, a.Value); a.Output && k != "" {
					from := ""
					if block != "" && !a.Not {
						from = block + "." + strings.ToUpper(a.Name)
					}
					c.sets[k] = append(c.sets[k], set{pos: a.Pos, scope: scope, from: from})
				}
			}
		}
	})
}

// each visits the statements of a list and all inside them, in the order they are written.
func each(list []st.Stmt, visit func(st.Stmt)) {
	for _, s := range list {
		visit(s)
		switch s := s.(type) {
		case *st.IfStmt:
			for _, t := range s.Thens {
				each(t, visit)
			}
			each(s.Else, visit)
		case *st.CaseStmt:
			for _, k := range s.Clauses {
				each(k.Body, visit)
			}
			each(s.Else, visit)
		case *st.ForStmt:
			each(s.Body, visit)
		case *st.WhileStmt:
			each(s.Body, visit)
		case *st.RepeatStmt:
			each(s.Body, visit)
		}
	}
}

// handOn gives an input the names it is copied to, as in start := S1; which some programs do for
// all of them, and an output the variable it is copied from, by its sets. A variable that is set
// in more than one place is no other name of an input.
func (c *chart) handOn() {
	for range 4 {
		for k, sets := range c.sets {
			if c.at[k] == "" && len(sets) == 1 && strings.HasPrefix(c.address(sets[0].from), "%I") {
				c.at[k] = c.address(sets[0].from)
			}
		}
		// A block's input is the variable it is called with, if it is always the same.
		for _, k := range c.calls {
			for _, a := range k.args {
				p := k.block + "." + strings.ToUpper(a.Name)
				if at := c.address(c.key(k.scope, a.Value)); k.block != "" && !a.Output && strings.HasPrefix(at, "%I") && c.at[p] == "" && c.once(p) {
					c.at[p] = at
				}
			}
		}
	}
}

// address is where a variable is in the PLC's image, or "".
func (c *chart) address(key string) string {
	if strings.HasPrefix(key, "%") {
		return key
	}
	return c.at[key]
}

// once says whether a block's variable is handed in at one call only.
func (c *chart) once(param string) bool {
	n := 0
	for _, k := range c.calls {
		for _, a := range k.args {
			if k.block+"."+strings.ToUpper(a.Name) == param {
				n++
			}
		}
	}
	return n == 1
}

// findChains finds the step chains among the statements of a program or function block, each
// CASE over a variable of which some branch says where it goes on.
func (c *chart) findChains(scope string, list []st.Stmt) {
	each(list, func(s st.Stmt) {
		k, ok := s.(*st.CaseStmt)
		if !ok || len(k.Clauses) < 2 {
			return
		}
		key := c.key(scope, k.Value)
		if key == "" {
			return
		}
		goes := c.follow(key)
		steps, ways := []step{}, 0
		for _, clause := range k.Clauses {
			x := c.step(scope, clause, goes)
			ways += len(x.ways)
			steps = append(steps, x)
		}
		if ways == 0 {
			return
		}
		paths := c.paths(key)
		for _, p := range paths {
			// Another CASE over the same variable, such as one that only sets the outputs: the one
			// that moves the chain on is the chain.
			if i := slices.IndexFunc(c.chains, func(x chain) bool { return x.path == p }); i >= 0 {
				if ways > c.chains[i].count() {
					c.chains[i].steps, c.chains[i].rest = steps, k.HasElse
				}
				continue
			}
			c.chains = append(c.chains, chain{path: p, name: chainName(p), key: key, steps: steps, goes: goes, shared: len(paths) > 1, rest: k.HasElse})
		}
	})
}

func (c chain) count() int {
	n := 0
	for _, s := range c.steps {
		n += len(s.ways)
	}
	return n
}

// chainName tells a chain from others: by the instance it runs in, or its variable.
func chainName(path string) string {
	parts := strings.Split(path, ".")
	if len(parts) > 2 {
		return parts[len(parts)-2]
	}
	return parts[len(parts)-1]
}

// follow gives the variables that say where a chain goes on: its own, those copied into it, as in
// currentStep := nextStep, and those of the same type handed to a block along with it.
func (c *chart) follow(key string) map[string]bool {
	goes := map[string]bool{key: true}
	typ := c.vars[key].typ
	for range 4 {
		for k := range maps.Clone(goes) {
			for _, s := range c.sets[k] {
				if s.from != "" && c.vars[s.from] != nil && c.vars[s.from].typ == typ {
					goes[s.from] = true
				}
			}
			for _, x := range c.calls {
				if !slices.ContainsFunc(x.args, func(a st.Arg) bool { return c.key(x.scope, a.Value) == k }) {
					continue
				}
				for _, a := range x.args {
					if o := c.key(x.scope, a.Value); o != "" && c.vars[o] != nil && c.vars[o].typ == typ {
						goes[o] = true
					}
				}
			}
		}
	}
	return goes
}

// paths are where a variable can be read in the running program: itself, or for one of a
// function block that in each of its instances.
func (c *chart) paths(key string) []string {
	owner, name, local := strings.Cut(key, ".")
	if !local {
		return []string{key}
	}
	p := c.pous[owner]
	if p == nil {
		return nil
	}
	if p.Kind == st.KindProgram {
		return []string{p.Name + "." + c.spelled(p, name)}
	}
	var out []string
	for _, k := range slices.Sorted(maps.Keys(c.vars)) {
		if c.vars[k].typ == owner {
			for _, path := range c.paths(k) {
				out = append(out, path+"."+c.spelled(p, name))
			}
		}
	}
	return out
}

func (c *chart) spelled(p *st.POUDecl, up string) string {
	for _, b := range p.Vars {
		for _, d := range b.Vars {
			for _, n := range d.Names {
				if strings.EqualFold(n, up) {
					return n
				}
			}
		}
	}
	return up
}

// step reads one branch of a chain's CASE.
func (c *chart) step(scope string, k st.CaseClause, goes map[string]bool) step {
	x := step{file: k.Pos.File, line: k.Pos.Line, end: k.Pos.Line}
	var words []string
	for _, r := range k.Labels {
		l := label{name: exprText(r.Lo)}
		words = append(words, l.name)
		if l.lo, l.isNum = c.number(scope, r.Lo); l.isNum {
			l.hi = l.lo
			if hi, ok := c.number(scope, r.Hi); ok {
				l.hi = hi
				words[len(words)-1] += ".." + exprText(r.Hi)
			}
		}
		if i := strings.LastIndexByte(l.name, '.'); i >= 0 {
			l.name = l.name[i+1:]
		}
		x.labels = append(x.labels, l)
	}
	x.number = strings.Join(words, ", ")
	each(k.Body, func(s st.Stmt) { x.end = max(x.end, st.StmtPos(s).Line) })
	lines := c.lines[x.file]
	for x.end < len(lines) && ends.MatchString(lines[x.end]) {
		x.end++
	}
	x.name = comment(lines, k.Pos)
	x.late = c.late(scope, k.Body, goes)
	// Staying where it is is no way on.
	own := func(n int64) bool { return x.is(strconv.FormatInt(n, 10)) }
	for _, w := range c.ways(scope, k.Body, goes, nil, 0) {
		n, ok := c.values(scope, w.to)
		if ok && !slices.ContainsFunc(n, func(n int64) bool { return !own(n) }) {
			continue
		}
		if sel, isSel := w.to.(*st.CallExpr); isSel && ok && own(n[0]) != own(n[1]) {
			on := sel.Args[0].Value
			if own(n[1]) {
				on = &st.UnaryExpr{Pos: st.ExprPos(on), Op: "NOT", X: on}
			}
			w.maybe, w.line, w.conds = true, w.at.Line, append(slices.Clone(w.conds), on)
		}
		x.ways = append(x.ways, w)
	}
	return x
}

var ends = regexp.MustCompile(`(?i)^\s*END_(IF|FOR|WHILE|REPEAT)\b`)

// ways finds where the statements of a step say how the chain goes on, each with the conditions
// around it.
func (c *chart) ways(scope string, list []st.Stmt, goes map[string]bool, conds []st.Expr, line int) []way {
	var out []way
	for _, s := range list {
		switch s := s.(type) {
		case *st.AssignStmt:
			if goes[c.key(scope, s.Target)] {
				out = append(out, way{at: s.Pos, to: s.Value, line: cmpOr(line, s.Pos.Line), conds: conds, scope: scope})
			}
		case *st.IfStmt:
			for i, t := range s.Thens {
				at := s.Pos.Line
				if i > 0 {
					at = firstLine(s.Conds[i])
				}
				out = append(out, c.ways(scope, t, goes, append(slices.Clone(conds), s.Conds[i]), at)...)
			}
			out = append(out, c.ways(scope, s.Else, goes, conds, line)...)
		}
	}
	return out
}

// firstLine is where an expression starts, which that of an operator is not.
func firstLine(e st.Expr) int {
	switch e := e.(type) {
	case *st.BinaryExpr:
		return firstLine(e.X)
	case *st.MemberExpr:
		return firstLine(e.X)
	case *st.CallExpr:
		return firstLine(e.Func)
	}
	return st.ExprPos(e).Line
}

// is says whether a value, as a programming tool reads it, is the step's.
func (x step) is(value string) bool {
	n, isNum := whole(value)
	return slices.ContainsFunc(x.labels, func(l label) bool {
		return isNum && l.isNum && n >= l.lo && n <= l.hi || !isNum && strings.EqualFold(l.name, value)
	})
}

// comment is what the author called a step: the first sentence of the comment after its label,
// or of one alone on the line below or above.
func comment(lines []string, label st.Pos) string {
	i := label.Line - 1
	if i < 0 || i >= len(lines) {
		return ""
	}
	after := func(i int, line string) string {
		if _, text, ok := strings.Cut(line, "//"); ok && !strings.Contains(line, "(*") {
			return text
		}
		_, text, ok := strings.Cut(line, "(*")
		for ok && !strings.Contains(text, "*)") && i+1 < len(lines) {
			i++
			text += " " + strings.TrimSpace(lines[i])
		}
		text, _, _ = strings.Cut(text, "*)")
		return text
	}
	alone := func(i int) bool {
		return i >= 0 && i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "(*") || i >= 0 && i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "//")
	}
	line := string([]rune(lines[i])[min(max(label.Col-1, 0), len([]rune(lines[i]))):])
	text := after(i, line)
	if strings.TrimSpace(text) == "" && alone(i+1) {
		text = after(i+1, lines[i+1])
	}
	if strings.TrimSpace(text) == "" && alone(i-1) && strings.Contains(lines[i-1], "*)") == strings.Contains(lines[i-1], "(*") {
		text = after(i-1, lines[i-1])
	}
	text = strings.Trim(strings.TrimSpace(text), "*-= ")
	if first, _, ok := strings.Cut(text, ". "); ok {
		text = first
	}
	return strings.TrimSuffix(text, ".")
}

// lonely gives the steps of a chain that nothing in the program leads to. It says nothing of a
// chain of which some step is worked out rather than written down, or with fewer than three.
func (c *chart) lonely(x chain) []step {
	if len(x.steps) < 3 {
		return nil
	}
	used := []int64{0}
	for k := range x.goes {
		if v := c.vars[k]; v != nil && v.init != nil {
			owner, _, _ := strings.Cut(k, ".")
			n, ok := c.number(owner, v.init)
			if !ok {
				return nil
			}
			used = append(used, n)
		}
		for _, s := range c.sets[k] {
			if x.goes[s.from] {
				continue
			}
			n, ok := c.values(s.scope, s.value)
			if !ok {
				return nil
			}
			used = append(used, n...)
		}
	}
	// A block it is handed to with nothing that says where it goes could set it to anything.
	for _, k := range c.calls {
		for _, a := range k.args {
			if !x.goes[c.key(k.scope, a.Value)] || k.block == "" {
				continue
			}
			others := slices.ContainsFunc(k.args, func(b st.Arg) bool {
				o := c.key(k.scope, b.Value)
				return x.goes[o] && o != c.key(k.scope, a.Value)
			})
			if (a.Output || c.inOut(k.block, a.Name)) && !others {
				return nil
			}
		}
	}
	var out []step
	for _, s := range x.steps {
		if !slices.ContainsFunc(s.labels, func(l label) bool {
			return !l.isNum || slices.ContainsFunc(used, func(n int64) bool { return n >= l.lo && n <= l.hi })
		}) {
			out = append(out, s)
		}
	}
	return out
}

func (c *chart) inOut(block, name string) bool {
	for _, b := range c.pous[block].Vars {
		for _, d := range b.Vars {
			if b.Kind == st.VarInOut && slices.ContainsFunc(d.Names, func(n string) bool { return strings.EqualFold(n, name) }) {
				return true
			}
		}
	}
	return false
}

// values are the numbers an expression can be: its own, or either of a SEL.
func (c *chart) values(scope string, e st.Expr) ([]int64, bool) {
	if n, ok := c.number(scope, e); ok {
		return []int64{n}, true
	}
	if k, ok := e.(*st.CallExpr); ok && len(k.Args) == 3 {
		if f, ok := k.Func.(*st.Ident); ok && strings.EqualFold(f.Name, "SEL") {
			a, ok1 := c.number(scope, k.Args[1].Value)
			b, ok2 := c.number(scope, k.Args[2].Value)
			return []int64{a, b}, ok1 && ok2
		}
	}
	return nil, false
}

// exprText writes an expression as the program has it, on one line.
func exprText(e st.Expr) string {
	switch e := e.(type) {
	case *st.Ident:
		return e.Name
	case *st.Literal:
		return e.Text
	case *st.UnaryExpr:
		if e.Op == "-" {
			return "-" + exprText(e.X)
		}
		return e.Op + " " + exprText(e.X)
	case *st.BinaryExpr:
		return exprText(e.X) + " " + e.Op + " " + exprText(e.Y)
	case *st.MemberExpr:
		return exprText(e.X) + "." + e.Name
	case *st.IndexExpr:
		var in []string
		for _, i := range e.Indices {
			in = append(in, exprText(i))
		}
		return exprText(e.X) + "[" + strings.Join(in, ", ") + "]"
	case *st.ParenExpr:
		return "(" + exprText(e.X) + ")"
	case *st.CallExpr:
		return exprText(e.Func) + "(…)"
	}
	return "…"
}

func cmpOr(a, b int) int {
	if a != 0 {
		return a
	}
	return b
}
