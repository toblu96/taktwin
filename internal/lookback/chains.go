package lookback

import (
	"slices"
	"strings"

	"github.com/toblu96/taktwin/st"
)

// Chain is a step chain as a program's text has it, for others who read programs, such as the
// lessons and the review: a CASE over a variable that its own steps set.
type Chain struct {
	Steps []Step
	// Rest says that the CASE has an ELSE, which stands for all other steps.
	Rest bool
}

// Step is one step of a chain. Number is what its label says, and Name its comment.
type Step struct {
	File         string
	Line         int
	Number, Name string
	// Stays says that nothing in the step says where the chain goes on, and Lonely that nothing
	// in the program leads to it.
	Stays, Lonely bool
	// Late are the outputs it switches only below the line that says when to go on.
	Late   []Late
	labels []label
}

// Late is a place that switches an output, by the name the program has for it.
type Late struct {
	Line int
	Name string
}

// Chains reads the step chains of a program, by file. A chain of a function block comes once,
// however many instances run it.
func Chains(files map[string]string) []Chain {
	c := readChart(files)
	var out []Chain
	seen := map[string]bool{}
	for _, x := range c.chains {
		if seen[x.key] {
			continue
		}
		seen[x.key] = true
		alone := c.lonely(x)
		chain := Chain{Rest: x.rest}
		for _, s := range x.steps {
			chain.Steps = append(chain.Steps, Step{
				File: s.file, Line: s.line, Number: s.number, Name: s.name, labels: s.labels, Late: s.late,
				Stays:  len(s.ways) == 0,
				Lonely: slices.ContainsFunc(alone, func(l step) bool { return l.file == s.file && l.line == s.line }),
			})
		}
		out = append(out, chain)
	}
	return out
}

// Has says whether a chain has a step of a number, or may have one, as a step can have a name of
// its own.
func (c Chain) Has(number int64) bool {
	return c.Rest || slices.ContainsFunc(c.Steps, func(s Step) bool {
		return slices.ContainsFunc(s.labels, func(l label) bool { return !l.isNum || number >= l.lo && number <= l.hi })
	})
}

// late finds the outputs that a step switches below the first line that says where it goes on.
// Other variables are left alone, such as a count that goes up on the way out. An output of a
// function block counts as one of the PLC.
func (c *chart) late(scope string, list []st.Stmt, goes map[string]bool) []Late {
	var out []Late
	left := false
	for _, s := range list {
		leaves, sets := false, []Late{}
		each([]st.Stmt{s}, func(s st.Stmt) {
			a, ok := s.(*st.AssignStmt)
			if !ok {
				return
			}
			key := c.key(scope, a.Target)
			switch {
			case goes[key]:
				leaves = true
			case strings.HasPrefix(c.address(key), "%Q") || strings.HasPrefix(key, "%Q") || c.gives(key):
				sets = append(sets, Late{Line: a.Pos.Line, Name: exprText(a.Target)})
			}
		})
		if leaves {
			left = true
		} else if left {
			out = append(out, sets...)
		}
	}
	return out
}

// gives says whether a variable is an output of the function block it is declared in.
func (c *chart) gives(key string) bool {
	owner, name, ok := strings.Cut(key, ".")
	p := c.pous[owner]
	if !ok || p == nil {
		return false
	}
	return slices.ContainsFunc(p.Vars, func(b *st.VarBlock) bool {
		return b.Kind == st.VarOutput && slices.ContainsFunc(b.Vars, func(d *st.VarDecl) bool {
			return slices.ContainsFunc(d.Names, func(n string) bool { return strings.EqualFold(n, name) })
		})
	})
}
