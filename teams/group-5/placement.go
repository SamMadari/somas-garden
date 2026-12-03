//go:build agent

package main

import (
	"math"
)

const (
	crowdingTie      = 0.1
	avoidStewardship = -0.3
)

func (m *memory) placement(v View) int {
	type option struct {
		id, avoided           int
		crowding, stewardship float64
	}
	options := make([]option, 0, len(v.Plots))
	fewest := math.MaxInt
	for _, p := range v.Plots {
		o := option{
			id:       p.ID,
			crowding: float64(len(p.Residents)*v.Settings.CapacityPerAgent) / float64(max(1, p.Capacity)),
		}
		for _, id := range p.Residents {
			score := m.reputationScore(id, reputationStewardship, v.AbsoluteDay)
			o.stewardship += score
			if score <= avoidStewardship {
				o.avoided++
			}
		}
		o.stewardship /= float64(max(1, len(p.Residents)))
		fewest = min(fewest, o.avoided)
		options = append(options, o)
	}
	least := math.Inf(1)
	for _, o := range options {
		if o.avoided == fewest {
			least = min(least, o.crowding)
		}
	}
	best, bestStewardship := -1, math.Inf(-1)
	for _, o := range options {
		if o.avoided == fewest && o.crowding <= least+crowdingTie+1e-9 &&
			(o.stewardship > bestStewardship || (o.stewardship == bestStewardship && (best < 0 || o.id < best))) {
			best, bestStewardship = o.id, o.stewardship
		}
	}
	return best
}
