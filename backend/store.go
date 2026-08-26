package main

import "sync"

type UnitStore struct {
	mu    sync.RWMutex
	units map[string]TreatmentUnit
}

func newUnitStore() *UnitStore {
	return &UnitStore{units: map[string]TreatmentUnit{
		"U-01": {ID: "U-01", Name: "澄清池一线", Capacity: 120, Mode: "filtering"},
		"U-02": {ID: "U-02", Name: "活性炭单元", Capacity: 80, Mode: "standby"},
	}}
}

func (s *UnitStore) List() []TreatmentUnit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	units := make([]TreatmentUnit, 0, len(s.units))
	for _, unit := range s.units {
		units = append(units, unit)
	}
	return units
}

func (s *UnitStore) ChangeMode(id, mode string) (TreatmentUnit, bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	unit, ok := s.units[id]
	if !ok {
		return TreatmentUnit{}, false, false
	}
	if !modeTransitions[unit.Mode][mode] {
		return unit, true, false
	}
	unit.Mode = mode
	s.units[id] = unit
	return unit, true, true
}
