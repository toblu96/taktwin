package simapp

import (
	"encoding/json"
	"errors"
	"sync"

	"github.com/toblu96/taktwin/internal/engine"
	"github.com/toblu96/taktwin/internal/model"
	"github.com/toblu96/taktwin/internal/modhelp"
)

// helps keeps the help of the modules of one station, as it takes a moment to run a module
// through all it can do.
type helps struct {
	mu     sync.Mutex
	bundle *model.Bundle
	made   map[string]*modhelp.Help
}

// of is the help of a module of a station, as it is set there now.
func (h *helps) of(b *model.Bundle, e *engine.Engine, instance string) (*modhelp.Help, error) {
	alone, err := b.Alone(e.Plan(), instance)
	if err != nil {
		return nil, err
	}
	// The same module with other settings behaves differently.
	key, err := json.Marshal(alone.Station.Modules[0])
	if err != nil {
		return nil, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.bundle != b || h.made == nil {
		h.bundle, h.made = b, map[string]*modhelp.Help{}
	}
	if made := h.made[string(key)]; made != nil {
		return made, nil
	}
	made, err := modhelp.Make(alone)
	if err != nil {
		return nil, err
	}
	h.made[string(key)] = made
	return made, nil
}

// ModuleHelp says what a module of the station does by its signals, worked out from the module
// itself with the settings it has.
func (s *Service) ModuleHelp(instance string) (*modhelp.Help, error) {
	s.mu.Lock()
	e, b := s.engine, s.bundle
	s.mu.Unlock()
	if e == nil {
		return nil, errNoProject
	}
	return s.helps.of(b, e, instance)
}

// ModuleHelp is the help of a module in the preview: the one that is open, or one it holds.
func (s *LibraryService) ModuleHelp(instance string) (*modhelp.Help, error) {
	s.mu.Lock()
	e, b, own := s.engine, s.bundle, len(s.own) == 0
	s.mu.Unlock()
	if e == nil {
		return nil, errors.New("nothing is open in the library")
	}
	h, err := s.helps.of(b, e, instance)
	if err != nil {
		return nil, err
	}
	return h.Fits(own), nil
}
