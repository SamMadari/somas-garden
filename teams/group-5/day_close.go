//go:build agent

package main

import "slices"

func (m *memory) closeDay(v View) {
	m.decayReputations(v.AbsoluteDay)
	if m.Trade == nil {
		m.Trade = map[int]tradeRecord{}
	}
	if m.Sanctions == nil {
		m.Sanctions = map[int]int{}
	}
	if m.Body == nil {
		m.Body = map[int]float64{}
	}
	morning := m.morningRules(v)
	m.observeBreaches(v)
	m.reviewOwnBallots(v)
	day := m.readDailyActions(v, morning)
	m.reviewOpenBreaches(v, morning, &day)
	m.closePlots(v, morning, &day)
	day.apply(m, v.AbsoluteDay)
}

// Offices and rules can disappear during transfers or eating. Start with
// yesterday's closing state and apply this morning's successful decisions.
func (m *memory) morningRules(v View) []plotMemory {
	today := slices.Clone(m.Plots)
	if len(today) != len(v.Plots) {
		today = make([]plotMemory, len(v.Plots))
		for i := range today {
			today[i] = plotMemory{Private: v.Settings.DailyFood, Quota: -1, Trade: -1, Justice: -1}
		}
	}
	for _, b := range v.Proposals {
		if b.Activate != v.AbsoluteDay || b.Status != "activated" {
			continue
		}
		p := &today[b.Plot]
		in := b.Input
		switch in.Kind {
		case "found", "dissolve":
			p.Quota, p.Trade, p.Justice = -1, -1, -1
		case "elect", "revoke":
			id := in.Target
			if in.Kind == "revoke" {
				id = -1
			}
			if in.Key == "trade" {
				p.Trade = id
			} else if in.Key == "justice" {
				p.Justice = id
			}
		case "policy", "repeal":
			if in.Key == "quota" {
				p.Quota = quota(in.Rule)
			}
		}
	}
	return today
}

func (m *memory) closePlots(v View, morning []plotMemory, day *dailyEvidence) {
	m.Plots = make([]plotMemory, len(v.Plots))
	for target, shares := range day.tradeRelief {
		delivered := 0.0
		for _, amount := range shares {
			delivered += amount
		}
		needed := delivered + float64(v.Plots[target].AidNeeded)
		if needed > 0 {
			for id, amount := range shares {
				day.signal(id, reputationTrade, min(1, amount/needed))
			}
		}
	}
	harvestedByPlot := make([]int, len(v.Plots))
	for _, p := range v.Plots {
		for _, id := range p.HarvestOrder {
			harvestedByPlot[p.ID] += day.harvested[id]
		}
	}

	for _, p := range v.Plots {
		n := len(p.HarvestOrder)
		old := morning[p.ID]
		stockAtHarvest := max(0, fieldStock(p.Stock)-day.planted[p.ID]+harvestedByPlot[p.ID])
		pressure := float64(stockAtHarvest) < needPerResident(v)*float64(n)
		if remaining(v) > 2 && n > 0 && v.Settings.DailyFood > 0 {
			pressureFactor := 0.25
			if pressure {
				pressureFactor = 1
			}
			for _, id := range p.HarvestOrder {
				startFood := day.openingFood[id]
				need := v.Settings.DailyFood
				body := day.bodyBefore[id]
				if body == 0 && v.Settings.BodyCapacity > 0 {
					if _, seen := day.bodyBefore[id]; !seen {
						body = v.Settings.BodyCapacity
					}
				}
				if body < v.Settings.BodyCapacity {
					need++
				}
				immediateNeed := max(0, need-startFood)
				surplusHarvest := day.harvested[id] - immediateNeed
				if surplusHarvest > 0 {
					severity := min(1, float64(surplusHarvest)/float64(max(1, need)))
					day.signal(id, reputationStewardship, -severity*pressureFactor)
				} else if pressure && startFood >= need {
					day.signal(id, reputationStewardship, 0.5)
				}
			}
		}

		if old.Trade >= 0 && !day.sentRelief[old.Trade] &&
			day.foodBeforeGifts[old.Trade] > v.Settings.DailyFood+storeTarget {
			for target := range v.Plots {
				if target != p.ID && morning[target].Trade >= 0 && v.Plots[target].AidNeeded > 0 {
					day.signal(old.Trade, reputationTrade, -0.5)
					break
				}
			}
		}

		// No harvest occurs after proposals. Subtract actual planting to recover
		// post-harvest stock for tomorrow's quota forecast.
		postHarvest := max(0, fieldStock(p.Stock)-day.planted[p.ID])
		q := nextQuota(v, p.Capacity, n, postHarvest, old.Quota, old.Private)
		m.Plots[p.ID] = plotMemory{
			Private: q,
			Quota:   quota(p.Rules["quota"]),
			Trade:   holder(p.Roles, "trade"),
			Justice: holder(p.Roles, "justice"),
		}
	}
}
