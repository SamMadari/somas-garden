//go:build agent

// somas:api=8
// Team FRED. Decide is the entry point for the coursework simulator.
package main

import (
	"encoding/json"
)

// Decide returns Team FRED's action for the current game phase.
func Decide(v View) Action {
	if v.Phase == "records" || v.Phase == "record_pages" {
		return Action{}
	}

	var m memory
	if len(v.Memory) > 0 {
		// A saved agent may have older memory. Keep the fields that decode.
		_ = json.Unmarshal(v.Memory, &m)
	}
	switch v.Phase {
	case "placement":
		if len(v.Plots) == 0 {
			return Action{}
		}
		plot := m.placement(v)
		return Action{PlotChoice: &plot}
	case "close":
		m.closeDay(v)
		return m.withMemory(Action{})
	case "month_end":
		for id := range m.Trust {
			m.Trust[id] *= forgiveness
		}
		lastPlotLoad := m.PlotLoad
		if len(lastPlotLoad) == 0 {
			lastPlotLoad = m.LastPlotLoad
		}
		m = memory{Trust: m.Trust, LastPlotLoad: lastPlotLoad}
		return m.withMemory(Action{})
	}

	if v.Self.Plot < 0 || v.Self.Plot >= len(v.Plots) {
		return Action{}
	}
	switch v.Phase {
	case "harvest_order":
		return Action{HarvestRanking: m.ranking(v)}
	case "harvest":
		amount := m.harvest(v)
		return m.withMemory(Action{Harvest: amount})
	case "pledges":
		if !v.Plots[v.Self.Plot].Government {
			return Action{Pledge: map[string]float64{"local": pledge(v)}}
		}
	case "proposals":
		return m.propose(v)
	case "voting":
		return Action{OrderedVotes: m.voting(v)}
	case "transfers":
		a := m.tradeTransfers(v)
		a.Orders = m.justiceOrders(v)
		return a
	case "eating":
		return Action{Eat: m.eat(v), Think: freeMind(v)}
	}
	return Action{}
}
