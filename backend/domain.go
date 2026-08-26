package main

type TreatmentUnit struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Capacity int    `json:"capacity_m3_per_hour"`
	Mode     string `json:"mode"`
}

var modeTransitions = map[string]map[string]bool{
	"standby":   {"filtering": true},
	"filtering": {"backwash": true, "standby": true},
	"backwash":  {"standby": true},
}
