package st

import "slices"

// FixAll mends the mistakes of a file that the compiler knows how to mend, such as a ; or a
// THEN missing at the end of a line, or = written for :=, and then those that mending them
// brings to light. It gives the file and how many mistakes it mended. Mistakes it cannot mend
// stay as they are, and so does a file whose characters do not read, such as one with a
// comment that is not closed.
func FixAll(name, src string) (string, int) {
	n := 0
	for range 10 {
		_, errs, err := parseAll(name, src)
		if err != nil {
			break
		}
		var fixes []*SyntaxError
		for _, e := range errs {
			if e.Fix != nil {
				fixes = append(fixes, e)
			}
		}
		if len(fixes) == 0 {
			break
		}
		src = applyFixes(src, fixes)
		n += len(fixes)
	}
	return src, n
}

// applyFixes makes the changes of fixes, which are in the order of their places, from the
// last to the first, so that each place stays where it was.
func applyFixes(src string, fixes []*SyntaxError) string {
	text := []rune(src)
	// Where each line starts, as the lexer counts lines and columns: in characters.
	starts := []int{0}
	for i, r := range text {
		if r == '\n' {
			starts = append(starts, i+1)
		}
	}
	for _, e := range slices.Backward(fixes) {
		if e.Pos.Line < 1 || e.Pos.Line > len(starts) {
			continue
		}
		at := min(starts[e.Pos.Line-1]+e.Pos.Col-1, len(text))
		end := min(at+e.Fix.Delete, len(text))
		text = slices.Concat(text[:at], []rune(e.Fix.Insert), text[end:])
	}
	return string(text)
}
