package model

import (
	"encoding/json"
	"testing"
)

// A number is written as the file had it, so that a file the app writes again reads the same:
// a flag as true or false, a number as one, and an expression as a string.
func TestANumberIsWrittenAsItWasRead(t *testing.T) {
	for _, in := range []string{`true`, `false`, `7`, `2.5`, `"length - 20"`, `null`} {
		var n Num
		if err := json.Unmarshal([]byte(in), &n); err != nil {
			t.Fatal(err)
		}
		out, err := json.Marshal(n)
		if err != nil || string(out) != in {
			t.Errorf("%s was written as %s (%v)", in, out, err)
		}
	}
}

// A number without a value is written as null, and read back as one without a value, so that
// any file the app writes reads again.
func TestANumberWithoutAValueReadsBack(t *testing.T) {
	var n Num
	if err := json.Unmarshal([]byte(`null`), &n); err != nil || n.Set() {
		t.Errorf("null read as %+v (%v)", n, err)
	}
}
