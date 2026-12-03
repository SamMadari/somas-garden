//go:build agent

package main

import (
	"math"
)

const (
	crowdingTie = 0.1
	avoidTrust  = -0.5
)

func (m *memory) placement(v View) int {
	type option struct {
		id, avoided           int
		crowding, trust, load float64
	}
	options := make([]option, 0, len(v.Plots))
	leastLoad := math.Inf(1)
	safeLoadExists := false
	for _, p := range v.Plots {
		o := option{
			id:       p.ID,
			crowding: float64(len(p.Residents)*v.Settings.CapacityPerAgent) / float64(max(1, p.Capacity)),
			load:     m.projectedPlotLoad(v, p.ID, p.Capacity, len(p.Residents)),
		}
		leastLoad = math.Min(leastLoad, o.load)
		safeLoadExists = safeLoadExists || o.load <= 1
		for _, id := range p.Residents {
			o.trust += m.trust(id)
			if m.trust(id) <= avoidTrust {
				o.avoided++
			}
		}
		o.trust /= float64(max(1, len(p.Residents)))
		options = append(options, o)
	}
	loadEligible := func(o option) bool {
		if safeLoadExists {
			return o.load <= 1
		}
		return o.load <= leastLoad+0.05
	}
	fewest := math.MaxInt
	for _, o := range options {
		if loadEligible(o) {
			fewest = min(fewest, o.avoided)
		}
	}
	least := math.Inf(1)
	for _, o := range options {
		if loadEligible(o) && o.avoided == fewest {
			least = min(least, o.crowding)
		}
	}
	best, bestTrust := -1, math.Inf(-1)
	for _, o := range options {
		if loadEligible(o) && o.avoided == fewest && o.crowding <= least+crowdingTie+1e-9 &&
			(o.trust > bestTrust || (o.trust == bestTrust && (best < 0 || o.id < best))) {
			best, bestTrust = o.id, o.trust
		}
	}
	return best
}

// projectedPlotLoad estimates final demand using current placements plus the
// plot's share of agents still to place. Last month's distribution supplies a
// better share after the first month.
func (m *memory) projectedPlotLoad(v View, plotID, capacity, residents int) float64 {
	totalCapacity, placed := 0, 0
	for _, plot := range v.Plots {
		totalCapacity += plot.Capacity
		placed += len(plot.Residents)
	}
	if totalCapacity <= 0 {
		return math.Inf(1)
	}
	totalAgents := totalCapacity / max(1, v.Settings.CapacityPerAgent)
	remainingAgents := max(0, totalAgents-placed)
	share := float64(capacity) / float64(totalCapacity)
	if totalPrior := sumInts(m.LastPlotLoad); totalPrior > 0 && plotID < len(m.LastPlotLoad) {
		share = float64(m.LastPlotLoad[plotID]) / float64(totalPrior)
	}
	projectedResidents := float64(residents) + float64(remainingAgents)*share
	if v.Settings.DailyFood <= 0 {
		return 0
	}
	growth := float64(v.Settings.DailyGrowthPercent)
	if growth <= 0 {
		if projectedResidents > 0 {
			return math.Inf(1)
		}
		return 0
	}
	sustainableResidents := float64(capacity) * growth / (100 + growth) / float64(max(1, v.Settings.DailyFood))
	return projectedResidents / sustainableResidents
}

func sumInts(values []int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}
