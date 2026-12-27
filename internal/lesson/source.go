package lesson

import (
	"fmt"
	"slices"
	"strings"

	"github.com/toblu96/taktwin/internal/lookback"
	"github.com/toblu96/taktwin/st"
)

// source is what a program's text says of its blocks and of the names it gives a value.
type source struct {
	blocks []*instance
	// sets are the lines that give a name a value each time round, by the name in capitals, and
	// written those of any line, also inside an IF.
	sets    map[string][]int
	written map[string]string
	chains  []lookback.Chain
}

// instance is a variable of a function block of the library.
type instance struct {
	name  string
	block st.Entry
	// called says that a line calls it, given which inputs a line gives it, and read that a line
	// takes one of its outputs.
	called, read bool
	given        map[string]bool
}

// missing are the inputs that no line gives.
func (i *instance) missing() []string {
	var out []string
	for _, p := range i.block.Pins {
		if p.Dir == "in" && !i.given[strings.ToUpper(p.Name)] && (p.Also == "" || !i.given[strings.ToUpper(p.Also)]) {
			out = append(out, p.Name)
		}
	}
	return out
}

// blockOf finds a function block of the library.
func blockOf(name string) (st.Entry, bool) {
	lib := st.Library()
	k := slices.IndexFunc(lib, func(e st.Entry) bool { return e.Kind == "fb" && strings.EqualFold(e.Name, name) })
	if k < 0 {
		return st.Entry{}, false
	}
	return lib[k], true
}

// read looks through the programs' texts, by file.
func read(texts map[string]string) source {
	x := source{sets: map[string][]int{}, written: map[string]string{}, chains: lookback.Chains(texts)}
	for name, src := range texts {
		f, err := st.Parse(name, src)
		if err != nil {
			continue
		}
		for _, d := range f.Decls {
			if p, ok := d.(*st.POUDecl); ok {
				x.pou(p)
			}
		}
	}
	return x
}

func (x *source) pou(p *st.POUDecl) {
	own := map[string]*instance{}
	for _, b := range p.Vars {
		for _, v := range b.Vars {
			block, ok := st.Entry{}, false
			if v.Type != nil {
				block, ok = blockOf(v.Type.Name)
			}
			if !ok {
				continue
			}
			for _, n := range v.Names {
				i := &instance{name: n, block: block, given: map[string]bool{}}
				own[strings.ToUpper(n)] = i
				x.blocks = append(x.blocks, i)
			}
		}
	}
	of := func(e st.Expr) *instance {
		if id, ok := e.(*st.Ident); ok {
			return own[strings.ToUpper(id.Name)]
		}
		return nil
	}
	for _, s := range p.Body {
		if a, ok := s.(*st.AssignStmt); ok {
			if id, ok := a.Target.(*st.Ident); ok {
				up := strings.ToUpper(id.Name)
				x.sets[up] = append(x.sets[up], a.Pos.Line)
			}
		}
	}
	st.Walk(p.Body, func(n any) {
		switch n := n.(type) {
		case *st.CallExpr:
			i := of(n.Func)
			if i == nil {
				return
			}
			i.called = true
			for _, a := range n.Args {
				if !a.Output {
					i.given[strings.ToUpper(a.Name)] = true
					continue
				}
				i.read = true
				if id, ok := a.Value.(*st.Ident); ok {
					x.written[strings.ToUpper(id.Name)] = id.Name
				}
			}
		case *st.AssignStmt:
			if id, ok := n.Target.(*st.Ident); ok {
				x.written[strings.ToUpper(id.Name)] = id.Name
			}
			if m, ok := n.Target.(*st.MemberExpr); ok {
				if i := of(m.X); i != nil {
					i.given[strings.ToUpper(m.Name)] = true
				}
			}
		case *st.MemberExpr:
			if i := of(n.X); i != nil && slices.ContainsFunc(i.block.Pins, func(p st.Pin) bool { return p.Dir == "out" && strings.EqualFold(p.Name, n.Name) }) {
				i.read = true
			}
		}
	})
}

// at says which step the chain is in, and with lacks also if the program has no such step.
func (x source) at(step int, lacks bool) string {
	if lacks && len(x.chains) == 1 && !x.chains[0].Has(int64(step)) {
		return fmt.Sprintf(" The chain was in step %d, and the program has no step %d.", step, step)
	}
	return fmt.Sprintf(" The chain was in step %d.", step)
}

// order finds a step that switches an output only after it said when to go on, and says so, or
// gives "".
func (x source) order() string {
	for _, c := range x.chains {
		for _, s := range c.Steps {
			if len(s.Late) > 0 {
				return fmt.Sprintf("Only the order is left: in step %s, %s stands below the condition. First write what happens, then when it goes on.", s.Number, s.Late[0].Name)
			}
		}
	}
	return ""
}

// uses finds what is missing for a block to be in the program, or, with calls, to be called.
// It gives "" once it is.
func (x source) uses(block string, calls bool) string {
	var other *instance
	var why string
	for _, i := range x.blocks {
		if !strings.EqualFold(i.block.Name, block) {
			other = i
			continue
		}
		if !calls {
			return ""
		}
		if w := i.unused(); w == "" {
			return ""
		} else if why == "" {
			why = w
		}
	}
	switch {
	case why != "":
		return why
	case other != nil:
		return fmt.Sprintf("There is no %s in the program yet; %s is a %s.", block, other.name, other.block.Name)
	}
	return fmt.Sprintf("There is no %s in the program yet.", block)
}

// unused says that an instance is not called, or not with all it needs, or is "".
func (i *instance) unused() string {
	if !i.called {
		return fmt.Sprintf("%s has a name, but nothing calls it yet.", i.name)
	}
	if m := i.missing(); len(m) > 0 {
		return fmt.Sprintf("%s is called, but nobody says what %s is.", i.name, m[0])
	}
	return ""
}

// hint says what in the program's text can be why a signal does not do what it should, for any
// block and any signal, or is "" where the text looks fine. outputs are the names of the PLC's
// outputs, in capitals.
func (x source) hint(signal string, outputs map[string]bool) string {
	for _, i := range x.blocks {
		if w := i.unused(); w != "" {
			return w
		}
	}
	if up := strings.ToUpper(signal); signal != "" {
		if x.written[up] == "" {
			var others []string
			for k, n := range x.written {
				if outputs[k] {
					others = append(others, n)
				}
			}
			if len(others) == 1 {
				return fmt.Sprintf("Nothing sets %s yet; %s is set instead.", signal, others[0])
			}
			return fmt.Sprintf("Nothing sets %s yet.", signal)
		}
		if l := x.sets[up]; len(l) > 1 {
			return fmt.Sprintf("%s is set in lines %d and %d. The last one wins.", signal, l[len(l)-2], l[len(l)-1])
		}
	}
	for _, i := range x.blocks {
		if !i.read {
			return fmt.Sprintf("Nothing reads what %s gives.", i.name)
		}
	}
	return ""
}
