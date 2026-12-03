//go:build agent

package main

import (
	"cmp"
	"math"
	"slices"
)

const (
	selfTrust            = 0.5 // Trust we give ourselves when ranking the harvest order.
	bufferForecastDays   = 3
	bufferCarrotsPerPlot = 1
)

func fieldStock(stock *int) int {
	if stock == nil {
		return 0
	}
	return *stock
}

// Every actor receipt includes the resulting balance, including a zero balance.
func publicBalances(v View) map[int]int {
	balances := map[int]int{}
	for _, e := range v.Actions {
		if e.Actor >= 0 {
			balances[e.Actor] = e.Food
		}
	}
	return balances
}

func (m *memory) ranking(v View) []int {
	p := v.Plots[v.Self.Plot]
	if p.Rules["harvestOrder"].Mode == "random" {
		return nil
	}
	order := slices.Clone(p.Residents)
	food := publicBalances(v)
	food[v.Self.ID] = v.Self.Food
	trust := func(id int) float64 {
		if id == v.Self.ID {
			return selfTrust
		}
		return m.trust(id)
	}
	slices.SortFunc(order, func(a, b int) int {
		if byTrust := cmp.Compare(trust(b), trust(a)); byTrust != 0 {
			return byTrust
		}
		if byFood := cmp.Compare(food[a], food[b]); byFood != 0 {
			return byFood
		}
		return cmp.Compare(a, b)
	})
	return order
}

func earlyHarvest(v View, k, n int) int {
	if n*v.Settings.CapacityPerAgent <= k {
		return v.Settings.DailyFood + 1
	}
	return v.Settings.DailyFood
}

// For a pre-harvest stock S, next stock is (S - harvest) * (1 + growth).
func needPerResident(v View) float64 {
	food := float64(v.Settings.DailyFood)
	if food == 0 {
		return 0
	}
	if v.Settings.DailyGrowthPercent == 0 {
		return math.Inf(1)
	}
	return food * (1 + 100/float64(v.Settings.DailyGrowthPercent))
}

// Use post-harvest stock, before any relief. At default settings the three
// thresholds are 7, 8 and 9 carrots per resident.
func nextQuota(v View, capacity, residents, stock, activeQuota, privateQuota int) int {
	need := v.Settings.DailyFood
	growth := 1 + float64(v.Settings.DailyGrowthPercent)/100
	forecast := min(float64(capacity), float64(stock)*(1+float64(v.Settings.DailyGrowthPercent)/100))
	needLine := needPerResident(v)
	safeLine := needLine + float64(max(0, need-1))
	highLine := math.Ceil(float64(need+1) + safeLine/growth - 1e-9)
	if remaining(v) == 1 {
		if forecast >= float64((need+2)*residents) {
			return need + 2
		}
		if activeQuota >= 0 {
			return activeQuota
		}
		return privateQuota
	}
	if remaining(v) == 2 && forecast >= needLine*float64(residents) {
		return need + 2
	}
	if forecast < highLine*float64(residents) {
		return need
	}
	if activeQuota < 0 || forecast >= .95*float64(capacity) || activeQuota == need+1 {
		return need + 1
	}
	return need
}

func (m *memory) previousQuota(v View, plot int) int {
	if plot < len(m.Plots) {
		return m.Plots[plot].Private
	}
	return v.Settings.DailyFood
}

func (m *memory) harvest(v View) int {
	p := v.Plots[v.Self.Plot]
	need := v.Settings.DailyFood
	baseTarget := need
	if v.Self.Body < v.Settings.BodyCapacity {
		baseTarget++ // One carrot restores body after the ordinary meal.
	}
	privateLimit := m.previousQuota(v, p.ID)
	if v.Day <= 2 {
		privateLimit = earlyHarvest(v, p.Capacity, len(p.Residents))
	}

	target := baseTarget
	if baseTarget > 0 && v.Self.Food < baseTarget+storeTarget &&
		m.canAllocateBuffer(v) && duty(v, float64(bufferCarrotsPerPlot)) {
		target += bufferCarrotsPerPlot
	}
	// The private forecast and public quota are ceilings, not a reason to take
	// extra food. Preserve an immediate meal and body repair if a rule is lower.
	if privateLimit >= 0 {
		target = min(target, privateLimit)
	}
	if activeLimit := quota(p.Rules["quota"]); activeLimit >= 0 {
		target = min(target, activeLimit)
	}
	target = max(target, baseTarget)
	request := max(0, target-v.Self.Food)
	room := v.Settings.PersonalCapacity
	if holder(p.Roles, "trade") == v.Self.ID {
		room = v.Settings.RepresentativeCapacity
	}
	return max(0, min(request, room-v.Self.Food, fieldStock(p.Stock)))
}

// canAllocateBuffer forecasts whether the plot can meet recent demand and
// maintain a productive stock over the next few days, including observed
// harvest pressure and conservative environmental shocks. The extra carrot is
// offered to a randomly selected FRED resident only when the whole plot has
// room for it in that forecast.
func (m *memory) canAllocateBuffer(v View) bool {
	p := v.Plots[v.Self.Plot]
	n := len(p.Residents)
	need := float64(v.Settings.DailyFood * n)
	capacity := float64(p.Capacity)
	stock := float64(fieldStock(p.Stock))
	rate := float64(v.Settings.DailyGrowthPercent) / 100
	if n == 0 || need <= 0 || capacity <= 0 || rate <= 0 || stock < need {
		return false
	}

	projectedHarvest := need
	shock := 0.0
	if p.ID >= 0 && p.ID < len(m.Plots) && m.Plots[p.ID].FieldFlowSeen {
		prior := m.Plots[p.ID]
		projectedHarvest = math.Max(projectedHarvest, prior.FieldHarvest)
		// A recent negative production surprise tightens the forecast. Positive
		// surprises do not count as a recurring source of extra supply.
		shock = math.Min(0, prior.FieldShock)
	}

	for day := 0; day < bufferForecastDays; day++ {
		if day > 0 {
			growth := math.Min(capacity-stock, stock*rate)
			stock = math.Max(0, stock+growth+shock)
			shock *= 0.5 // A recent blight is a caution signal, not a permanent loss.
			// Account for the chance of another crop event over the forecast horizon.
			if v.Settings.BlightChance > 0 {
				stock -= v.Settings.BlightChance * math.Min(need, stock)
			}
			if v.Settings.BumperChance > 0 {
				stock += v.Settings.BumperChance * math.Min(need, capacity-stock)
			}
			stock = math.Max(0, math.Min(capacity, stock))
		}
		if stock < projectedHarvest {
			return false
		}
		postHarvest := stock - projectedHarvest - float64(bufferCarrotsPerPlot)
		// After the optional buffer, leave enough stock to regrow the plot's
		// expected daily harvest rather than borrowing from tomorrow.
		if postHarvest < projectedHarvest/rate {
			return false
		}
		stock = postHarvest
	}
	return true
}
