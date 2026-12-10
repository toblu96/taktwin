package model

import (
	"testing"

	"github.com/toblu96/taktwin/catalog"
)

// Each PLC of a built-in station gives each of its signals a name of its own, digital or
// analogue, input or output, so that an exercise, a program and the wiring diagram each
// name one signal by it. The app only warns where a name cannot be told apart, as a digital
// and an analogue signal of one sensor may share one; the built-in stations keep the
// stricter rule.
func TestEachSignalOfABuiltInStationHasANameOfItsOwn(t *testing.T) {
	lib := NewLibrary(catalog.Reference, catalog.Base)
	for _, e := range lib.Entries() {
		if e.Level != LevelStation {
			continue
		}
		b, err := lib.Preview(e.Level, e.Ref)
		if err != nil {
			t.Errorf("%s: %v", e.Ref, err)
			continue
		}
		plan, err := b.Resolve(nil)
		if err != nil {
			t.Errorf("%s: %v", e.Ref, err)
			continue
		}
		for _, plc := range plan.Scene.PLCs {
			at := map[string]string{}
			see := func(name, address string) {
				if name == "" {
					return
				}
				if first, ok := at[name]; ok {
					t.Errorf("station %s: %s and %s are both called %s", e.ID, first, address, name)
				}
				at[name] = address
			}
			for _, s := range append(plc.Inputs, plc.Outputs...) {
				see(s.Name, s.Address)
			}
			for _, s := range append(plc.Analog, plc.AnalogOutputs...) {
				see(s.Name, s.Address)
			}
		}
	}
}
