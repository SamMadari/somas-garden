//go:build agent

package main

import (
	"cmp"
	"math"
	"slices"
)

const (
	selfTrust                 = 0.5 // Trust we give ourselves when ranking the harvest order.
	criticalSupplyDays        = 1
	criticalReserveDays       = 2
	sustainedDeclineThreshold = 2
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
	n := len(p.Residents)
	limit := quota(p.Rules["quota"])
	request := m.previousQuota(v, p.ID)
	if v.Day <= 2 {
		request = earlyHarvest(v, p.Capacity, n)
	}
	if reserveDays := m.emergencyReserveDays(v); reserveDays > 0 {
		// Use a short, rolling reserve rather than trying to store food for the
		// rest of the month. Re-evaluate the field trend again tomorrow.
		if reserveDays > 1 {
			m.Doomed = v.AbsoluteDay
		}
		room := v.Settings.PersonalCapacity
		if holder(p.Roles, "trade") == v.Self.ID {
			room = v.Settings.RepresentativeCapacity
		}
		bufferDays := min(reserveDays, remaining(v)+1)
		want := need*bufferDays + int(math.Ceil(v.Settings.BodyCapacity-v.Self.Body))
		return max(0, min(want-v.Self.Food, room-v.Self.Food, fieldStock(p.Stock)))
	}
	if float64(fieldStock(p.Stock)) < needPerResident(v)*float64(n) {
		meal := need
		if v.Self.Body < v.Settings.BodyCapacity {
			meal++
		}
		request = max(0, meal-v.Self.Food)
	}
	if limit >= 0 {
		// Only an immediate shortfall for the ordinary meal justifies a breach.
		request = min(request, limit)
		if limit < need {
			request = max(request, need-v.Self.Food)
		}
	}
	room := v.Settings.PersonalCapacity
	if holder(p.Roles, "trade") == v.Self.ID {
		room = v.Settings.RepresentativeCapacity
	}
	return max(0, min(request, room-v.Self.Food, fieldStock(p.Stock)))
}

// emergencyReserveDays escalates only when current supply is critical or the
// field has been below its sustainable stock line while declining for several
// closes. A low starting stock by itself is not evidence that the field is
// doomed.
func (m *memory) emergencyReserveDays(v View) int {
	p := v.Plots[v.Self.Plot]
	n := len(p.Residents)
	stock := float64(fieldStock(p.Stock))
	if n == 0 || v.Day <= 1 || stock >= needPerResident(v)*float64(n) {
		return 0
	}
	if stock < float64(criticalSupplyDays*v.Settings.DailyFood*n) {
		return criticalReserveDays
	}
	if p.ID < len(m.Plots) && m.Plots[p.ID].FieldDeclineDays >= sustainedDeclineThreshold {
		return 1
	}
	return 0
}
