//go:build agent

package main

import (
	"slices"
)

const (
	storeTarget         = 3
	alternateSunnyMeals = true
	endOfLifeGiftLimit  = 3
	endOfLifeMinTrust   = 0.0
)

type endOfLifeRecipient struct {
	id, room int
	trust    float64
}

func remaining(v View) int { return v.Settings.Days - v.Day }

// The base meal is reserved before transfers. Any personal surplus that was
// not donated is available at eating. Trade can still send relief on day 30.
func baseMeal(v View, trade bool) int {
	need := v.Settings.DailyFood
	if v.Self.Body < v.Settings.BodyCapacity {
		return need + 1
	}
	if !alternateSunnyMeals || trade || remaining(v) <= 2 || need < 1 ||
		v.Self.Body <= 1 || v.Self.Food-(need-1) < need {
		return need
	}
	p := v.Plots[v.Self.Plot]
	if p.Weather != 0 {
		return need
	}
	stock := fieldStock(p.Stock)
	for _, e := range v.Actions {
		if e.AbsoluteDay != v.AbsoluteDay || e.Plot != p.ID {
			continue
		}
		switch e.Kind {
		case "harvest":
			stock += int(e.Amount)
		case "relief_planted":
			stock -= int(e.Amount)
		}
	}
	if stock*5 >= 4*p.Capacity {
		return need - 1
	}
	return need
}

func (m *memory) eat(v View) int {
	trade := holder(v.Plots[v.Self.Plot].Roles, "trade") == v.Self.ID
	food, need := v.Self.Food, v.Settings.DailyFood
	meal := baseMeal(v, trade)
	switch {
	case remaining(v) == 0:
		return food
	case m.Doomed == v.AbsoluteDay:
		// Ration the hoard: no meal trick and no surplus eating.
		meal = need
		if v.Self.Body < v.Settings.BodyCapacity {
			meal++
		}
		meal = max(meal, food-need*remaining(v))
	case !trade && remaining(v) <= 2:
		// Eat today's ordinary meal even if it uses tomorrow's reserve.
		meal = max(meal, food-need)
	case !trade && meal == need:
		meal = max(meal, food-storeTarget)
	}
	return min(food, meal)
}

func (m *memory) tradeTransfers(v View) Action {
	if m.wouldDieAfterEating(v) {
		return m.endOfLifeTransfers(v)
	}

	representative := holder(v.Plots[v.Self.Plot].Roles, "trade")
	if representative < 0 {
		return Action{}
	}
	holdsTrade := representative == v.Self.ID
	spare := v.Self.Food - baseMeal(v, holdsTrade) - storeTarget
	if spare <= 0 {
		return Action{}
	}
	if holdsTrade {
		return Action{Gift: m.tradeGift(v, spare)}
	}
	if v.Day < 3 || remaining(v) <= 2 || m.misusedTradeOffice(representative) || m.Doomed == v.AbsoluteDay {
		return Action{}
	}
	return Action{Donate: min(spare, donationRoom(v, representative))}
}

// If eating all available food would still exhaust the agent's body reserve,
// send the food to residents who can use it before the agent is excluded.
func (m *memory) wouldDieAfterEating(v View) bool {
	return v.Self.Body+float64(v.Self.Food-v.Settings.DailyFood) <= 0
}

func (m *memory) endOfLifeTransfers(v View) Action {
	food := v.Self.Food
	if food <= 0 {
		return Action{}
	}

	balances := publicBalances(v)
	representative := holder(v.Plots[v.Self.Plot].Roles, "trade")
	action := Action{}
	leftForResidents := food
	if representative >= 0 && representative != v.Self.ID {
		// The engine transfers only what fits, leaving any overflow with us for
		// the direct resident gifts below.
		action.Donate = food
		if repFood, known := balances[representative]; known {
			room := max(0, v.Settings.RepresentativeCapacity-repFood)
			leftForResidents = max(0, food-room)
		} else {
			// Still try the Trade transfer, but prepare a resident fallback when
			// the representative's current balance is not visible in receipts.
			leftForResidents = food
		}
	}
	if leftForResidents == 0 {
		return action
	}

	var candidates []endOfLifeRecipient
	for _, id := range v.Plots[v.Self.Plot].Residents {
		if id == v.Self.ID || id == representative || m.trust(id) < endOfLifeMinTrust {
			continue
		}
		residentFood := balances[id]
		room := max(0, v.Settings.PersonalCapacity-residentFood)
		if room > 0 {
			candidates = append(candidates, endOfLifeRecipient{id: id, room: room, trust: m.trust(id)})
		}
	}
	slices.SortFunc(candidates, func(a, b endOfLifeRecipient) int {
		if a.trust > b.trust {
			return -1
		}
		if a.trust < b.trust {
			return 1
		}
		return a.id - b.id
	})
	if len(candidates) > endOfLifeGiftLimit {
		candidates = candidates[:endOfLifeGiftLimit]
	}
	action.Donations = splitResidentGifts(leftForResidents, candidates)
	return action
}

func splitResidentGifts(food int, candidates []endOfLifeRecipient) []Offer {
	var offers []Offer
	for food > 0 && len(candidates) > 0 {
		share := (food + len(candidates) - 1) / len(candidates)
		remaining := candidates[:0]
		for _, candidate := range candidates {
			amount := min(share, candidate.room, food)
			if amount > 0 {
				offers = append(offers, Offer{To: candidate.id, Amount: amount})
				food -= amount
				candidate.room -= amount
			}
			if candidate.room > 0 {
				remaining = append(remaining, candidate)
			}
		}
		if len(remaining) == len(candidates) && food > 0 {
			break
		}
		candidates = remaining
	}
	return offers
}

func donationRoom(v View, representative int) int {
	p := v.Plots[v.Self.Plot]
	balances := publicBalances(v)
	room := v.Settings.RepresentativeCapacity - balances[representative]
	// The engine accepts simultaneous donations in ID order. Reserve space
	// for the surplus earlier donors can send before us.
	minMeal := v.Settings.DailyFood
	if alternateSunnyMeals && p.Weather == 0 {
		minMeal = max(0, minMeal-1)
	}
	for _, id := range p.Residents {
		if id < v.Self.ID && id != representative {
			room -= max(0, balances[id]-storeTarget-minMeal)
		}
	}
	return max(0, room)
}

func (m *memory) tradeGift(v View, spare int) *Offer {
	var helpers, targets []int
	blight := false
	for _, other := range v.Plots {
		h := holder(other.Roles, "trade")
		if h >= 0 {
			helpers = append(helpers, other.ID)
		}
		if other.CropEvent == "blight" && other.AidNeeded > 0 {
			blight = true
			if h >= 0 {
				targets = append(targets, other.ID)
			}
		}
	}
	if blight {
		if len(targets) == 0 {
			return nil
		}
		slices.Sort(helpers)
		slices.Sort(targets)
		i := slices.Index(helpers, v.Self.Plot) % len(targets)
		if targets[i] == v.Self.Plot {
			i = (i + 1) % len(targets)
		}
		if targets[i] != v.Self.Plot {
			dest := v.Plots[targets[i]]
			return &Offer{To: holder(dest.Roles, "trade"), Amount: min(spare, dest.AidNeeded)}
		}
		return nil
	}
	return m.localGift(v, spare)
}

func (m *memory) localGift(v View, spare int) *Offer {
	if spare < 2 {
		return nil
	}
	balances := publicBalances(v)
	lastMeal := map[int]int{}
	for _, e := range v.Actions {
		if e.Kind == "eat" && e.AbsoluteDay == v.AbsoluteDay-1 {
			lastMeal[e.Actor] = int(e.Amount)
		}
	}
	best := -1
	for _, id := range v.Plots[v.Self.Plot].Residents {
		meal, known := lastMeal[id]
		if id != v.Self.ID && known && meal < v.Settings.DailyFood && balances[id] == 0 &&
			m.moreReliable(id, best, reputationProvision, v.AbsoluteDay) {
			best = id
		}
	}
	if best >= 0 {
		return &Offer{To: best, Amount: 2}
	}
	return nil
}
