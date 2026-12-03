//go:build agent

package main

import (
	"encoding/json"
)

type plotMemory struct {
	Private, Quota, Trade, Justice int
}

type tradeRecord struct {
	Pool int // Estimated donated carrots still held.
}

type breach struct {
	Day, Plot, Target, Excess int
	Empty                     bool
}

type memory struct {
	Reputation map[int]reputation  `json:"reputation,omitempty"`
	Plots      []plotMemory        `json:"plots,omitempty"`
	Trade      map[int]tradeRecord `json:"trade,omitempty"`
	Sanctions  map[int]int         `json:"sanctions,omitempty"`
	Breaches   map[int]breach      `json:"breaches,omitempty"`
	Body       map[int]float64     `json:"body,omitempty"`     // Only bodies below capacity.
	Escalate   map[int]int         `json:"escalate,omitempty"` // Plot → extra voters after failed ballots.
	Doomed     int                 `json:"doomed,omitempty"`   // Absolute day our field was judged collapsing.
}

func (m *memory) withMemory(a Action) Action {
	data, err := json.Marshal(m)
	if err != nil {
		return Action{Error: "encode FRED memory: " + err.Error()}
	}
	a.Memory = data
	return a
}
