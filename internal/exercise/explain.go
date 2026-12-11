package exercise

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"github.com/toblu96/taktwin/internal/model"
)

// explain says in words why an expression does not hold now, for students to see what went
// wrong rather than signal names and numbers. It follows the expression down to the parts that
// made it fail: of a && b the part that is false, of a || b each, of a comparison both sides, of
// a condition the parts of its own expression. It names them as the station does, by the
// descriptions of the PLC's signals, the names of its modules and of the kinds of workpiece, so
// it needs nothing written for a station or an exercise. Nil when it cannot say more. The
// modules it names are noted in r.about, for the station to show them.
func (r *runner) explain(src string) []string {
	return r.reasons(src, true, 0)
}

// reasons explains why the expression src is not what it should be: want true when it should
// hold, false when it should not.
func (r *runner) reasons(src string, want bool, depth int) []string {
	node, err := parser.ParseExpr(src)
	if err != nil || depth > 4 {
		return nil
	}
	return r.why1(src, node, want, depth)
}

func (r *runner) why1(src string, n ast.Expr, want bool, depth int) []string {
	text := func(e ast.Expr) string { return src[e.Pos()-1 : e.End()-1] }
	value := func(e ast.Expr) (float64, bool) {
		f, err := r.compile(text(e))
		if err != nil {
			return 0, false
		}
		return f(nil), true
	}
	holds := func(e ast.Expr) bool { v, ok := value(e); return ok && v >= 0.5 }

	switch e := n.(type) {
	case *ast.ParenExpr:
		return r.why1(src, e.X, want, depth)
	case *ast.UnaryExpr:
		if e.Op == token.NOT {
			return r.why1(src, e.X, !want, depth)
		}
	case *ast.BinaryExpr:
		switch e.Op {
		case token.LAND, token.LOR:
			// a && b fails where a part is false; a || b where every part is. Turned round by
			// a not, a && b that should not hold fails where every part holds.
			var out []string
			for _, part := range []ast.Expr{e.X, e.Y} {
				if holds(part) != want {
					out = append(out, r.why1(src, part, want, depth)...)
				}
			}
			return out
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return []string{r.compare(e, text, value, want)}
		}
	case *ast.Ident, *ast.SelectorExpr:
		name := text(e)
		if cond, ok := r.ex.Conditions[name]; ok {
			if inner := r.reasons(cond, want, depth+1); len(inner) > 0 {
				return inner
			}
		}
	}
	return []string{r.leaf(n, text, value, want)}
}

// leaf says that one name or function is not as it should be, as "Start lamp (out.P1) is off".
func (r *runner) leaf(n ast.Expr, text func(ast.Expr) string, value func(ast.Expr) (float64, bool), want bool) string {
	what := r.describe(n, text)
	v, _ := value(n)
	if call, ok := n.(*ast.CallExpr); ok {
		if fn, ok := call.Fun.(*ast.Ident); ok {
			switch {
			case fn.Name == "at" && want:
				return "No workpiece is at " + strings.TrimPrefix(what, "a workpiece at ")
			case fn.Name == "at":
				return capital(what) + " is there, but should not be"
			case fn.Name == "rules" && want:
				return "Not every workpiece put in is where its rule wants it"
			case fn.Name == "rules":
				return "Every workpiece put in is where its rule wants it, but should not be"
			}
		}
	}
	switch {
	case r.isSignal(text(n)) && want:
		return what + " is off"
	case r.isSignal(text(n)):
		return what + " is on"
	case want && v != 0 && v != 1:
		return fmt.Sprintf("%s is %s", what, number(v))
	case want:
		return capital(what) + ": no"
	default:
		return capital(what) + ": yes, but it should not be"
	}
}

// compare says how a comparison is off, as "Branch belt took 0, but should take 1".
func (r *runner) compare(e *ast.BinaryExpr, text func(ast.Expr) string, value func(ast.Expr) (float64, bool), want bool) string {
	left, right, op := e.X, e.Y, e.Op
	// The side that reads the station goes first: 3 < count(…) reads as count(…) > 3.
	if _, lit := left.(*ast.BasicLit); lit {
		left, right, op = right, left, flip(op)
	}
	if !want {
		op = negate(op)
	}
	a, _ := value(left)
	b, _ := value(right)
	should := map[token.Token]string{
		token.EQL: "should be", token.NEQ: "should not be", token.LSS: "should be less than",
		token.LEQ: "should be at most", token.GTR: "should be more than", token.GEQ: "should be at least",
	}[op]
	target := number(b)
	if _, lit := right.(*ast.BasicLit); !lit {
		target = fmt.Sprintf("%s (now %s)", r.describe(right, text), number(b))
	}
	return fmt.Sprintf("%s is %s, but %s %s", capital(r.describe(left, text)), number(a), should, target)
}

func flip(op token.Token) token.Token {
	switch op {
	case token.LSS:
		return token.GTR
	case token.GTR:
		return token.LSS
	case token.LEQ:
		return token.GEQ
	case token.GEQ:
		return token.LEQ
	}
	return op
}

func negate(op token.Token) token.Token {
	return map[token.Token]token.Token{
		token.EQL: token.NEQ, token.NEQ: token.EQL, token.LSS: token.GEQ,
		token.GEQ: token.LSS, token.GTR: token.LEQ, token.LEQ: token.GTR,
	}[op]
}

// isSignal reports whether a name is a bit of the PLC's image.
func (r *runner) isSignal(name string) bool {
	return strings.HasPrefix(name, "in.") || strings.HasPrefix(name, "out.")
}

// describe names a part of an expression as the station names it, with the part as it is
// written for those who know it: "Start lamp (out.P1)", "parcels of kind Parcel A on Infeed
// belt, surface", "the number of the branch belt's taken.count".
func (r *runner) describe(n ast.Expr, text func(ast.Expr) string) string {
	src := text(n)
	switch e := n.(type) {
	case *ast.ParenExpr:
		return r.describe(e.X, text)
	case *ast.CallExpr:
		return r.describeCall(e, text)
	case *ast.BinaryExpr:
		return src
	case *ast.Ident, *ast.SelectorExpr:
		switch src {
		case "lost":
			return "the number of workpieces lost"
		case "hits":
			return "the number of collisions"
		case "step":
			return "the PLC's step"
		}
		if _, ok := r.ex.Conditions[src]; ok {
			return src
		}
		if signal, ok := strings.CutPrefix(src, "in."); ok {
			return r.signal(signal, src, true)
		}
		if signal, ok := strings.CutPrefix(src, "out."); ok {
			return r.signal(signal, src, false)
		}
		// A state: its module's name, then what of it.
		if module, rest, ok := strings.Cut(src, "."); ok {
			if name := r.moduleName(module); name != "" {
				return fmt.Sprintf("%s, %s", name, rest)
			}
		}
	}
	return src
}

// signal names a bit of the PLC's image by its description, as "Start lamp (out.P1)".
func (r *runner) signal(name, src string, input bool) string {
	for _, p := range append([]model.ScenePLC{r.plan.Scene.PLC}, r.plan.Scene.PLCs...) {
		list := p.Outputs
		if input {
			list = p.Inputs
		}
		for _, s := range list {
			if s.Name != name {
				continue
			}
			r.note(r.moduleAt(p.Module, s.Address))
			if s.Description != "" {
				return fmt.Sprintf("%s (%s)", s.Description, src)
			}
		}
	}
	return src
}

// moduleAt is the module whose own pins reach an address of a PLC, as the lamp or the sensor
// a signal is of, or "". plc is the PLC's module, which pins name only where a station has
// several PLCs.
func (r *runner) moduleAt(plc, address string) string {
	several := len(r.plan.Scene.PLCs) > 1
	for _, m := range r.plan.Scene.Instances {
		for _, c := range m.Connectors {
			for _, p := range c.Pins {
				// A terminal's pin names the module it passes on as its Source.
				if p.Address == address && p.Source == "" && (!several || p.PLC == plc) {
					return m.ID
				}
			}
		}
	}
	return ""
}

// note keeps a module the explanation names, once.
func (r *runner) note(id string) {
	if id != "" && !slices.Contains(r.about, id) {
		r.about = append(r.about, id)
	}
}

// moduleName is what the station calls one of its modules, by its id, or "".
func (r *runner) moduleName(id string) string {
	for _, m := range r.plan.Scene.Instances {
		if m.ID == id {
			r.note(id)
			return cmpOr(m.Name, id)
		}
	}
	return ""
}

// transportName names a transport by its module, as "Infeed belt, surface".
func (r *runner) transportName(t string) string {
	if module, rest, ok := strings.Cut(t, "."); ok {
		if name := r.moduleName(module); name != "" {
			return name + ", " + rest
		}
	}
	return t
}

// kind names a kind of workpiece by its label.
func (r *runner) kind(k string) string {
	for _, w := range r.plan.Scene.Workpieces.Kinds {
		if w.ID == k && w.Label != "" {
			return w.Label
		}
	}
	return k
}

func (r *runner) describeCall(e *ast.CallExpr, text func(ast.Expr) string) string {
	fn, _ := e.Fun.(*ast.Ident)
	args := make([]string, len(e.Args))
	for i, a := range e.Args {
		args[i] = text(a)
		if s, err := strconv.Unquote(args[i]); err == nil {
			args[i] = s
		}
	}
	if fn == nil {
		return text(e)
	}
	switch {
	case fn.Name == "count" && len(args) == 1:
		return "the number of workpieces on " + r.transportName(args[0])
	case fn.Name == "count" && len(args) == 2:
		return fmt.Sprintf("the number of workpieces of kind %s on %s", r.kind(args[1]), r.transportName(args[0]))
	case fn.Name == "loads" && len(args) == 1:
		return "the number of workpieces loaded onto those on " + r.transportName(args[0])
	case fn.Name == "loads" && len(args) == 2:
		return fmt.Sprintf("the number of workpieces of kind %s loaded onto those on %s", r.kind(args[1]), r.transportName(args[0]))
	case fn.Name == "at" && len(args) >= 2:
		return fmt.Sprintf("a workpiece at %s mm along %s", args[1], r.transportName(args[0]))
	case fn.Name == "rules":
		return "every workpiece put in is where its rule wants it"
	}
	return text(e)
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
