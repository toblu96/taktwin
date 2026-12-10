package sim

import (
	"slices"
	"testing"

	"github.com/toblu96/taktwin/internal/model"
)

// A name a PLC gives two of its inputs, or two of its outputs, is a problem of how the station
// is built, as an exercise or a program cannot tell which one it means. A digital and an
// analogue input of one sensor may share a name, and so may an input and an output.
func TestAPLCNamesEachSignalOnce(t *testing.T) {
	plc := model.ScenePLC{
		Inputs:  []model.SceneSignal{{Name: "B1", Address: "%IX0.0"}, {Name: "B16", Address: "%IX7.4"}, {Name: "B1", Address: "%IX0.5"}},
		Outputs: []model.SceneSignal{{Name: "B16", Address: "%QX0.0"}},
		Analog:  []model.SceneAnalog{{Name: "B16", Address: "%IW8"}},
	}
	plan := &model.Plan{Scene: model.Scene{PLC: plc, PLCs: []model.ScenePLC{plc}}}
	var got []string
	for _, c := range doubleNames(plan) {
		got = append(got, c.Text)
	}
	want := []string{"The inputs %IX0.0, %IX0.5 are both called B1: give each its own name"}
	if !slices.Equal(got, want) {
		t.Errorf("only the two inputs called B1 are a problem: %q", got)
	}
}
