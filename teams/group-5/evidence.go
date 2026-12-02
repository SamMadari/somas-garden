//go:build agent

package main

import (
	"math"
	"strconv"
	"strings"
)

// dailyEvidence holds public observations used to update role-specific
// reputations at close. Signals are combined and capped by type and day.
type dailyEvidence struct {
	reputation      map[int]reputationSignals
	harvested       map[int]int
	openingFood     map[int]int
	bodyBefore      map[int]float64
	sentRelief      map[int]bool
	foodBeforeGifts map[int]int
	planted         []int
	tradeRelief     map[int]map[int]float64 // plot -> Trade agent -> delivered aid
}

func (d *dailyEvidence) signal(id int, kind string, value float64) {
	if id < 0 || value == 0 {
		return
	}
	if d.reputation == nil {
		d.reputation = map[int]reputationSignals{}
	}
	s := d.reputation[id]
	s.add(kind, value)
	d.reputation[id] = s
}

func (d *dailyEvidence) apply(m *memory, day int) {
	for id, signals := range d.reputation {
		signals.applyTo(m, id, day)
	}
}

func (s reputationSignals) applyTo(m *memory, id, day int) {
	m.addReputation(id, reputationStewardship, s.Stewardship.value(), day)
	m.addReputation(id, reputationProvision, s.Provision.value(), day)
	m.addReputation(id, reputationTrade, s.Trade.value(), day)
	m.addReputation(id, reputationJustice, s.Justice.value(), day)
}

func (m *memory) readDailyActions(v View, morning []plotMemory) dailyEvidence {
	day := dailyEvidence{
		reputation:      make(map[int]reputationSignals),
		harvested:       make(map[int]int),
		openingFood:     make(map[int]int),
		bodyBefore:      make(map[int]float64),
		sentRelief:      make(map[int]bool),
		foodBeforeGifts: make(map[int]int),
		planted:         make([]int, len(v.Plots)),
		tradeRelief:     make(map[int]map[int]float64),
	}
	giftSender := map[int]int{}
	expectedDonation := map[int]int{} // donor -> local Trade recipient
	for _, e := range v.Actions {
		if e.AbsoluteDay == v.AbsoluteDay-1 && e.Actor >= 0 {
			day.openingFood[e.Actor] = e.Food
			day.foodBeforeGifts[e.Actor] = e.Food
		}
		if e.AbsoluteDay != v.AbsoluteDay || e.Plot < 0 || e.Plot >= len(morning) {
			continue
		}
		p := morning[e.Plot]
		id := e.Actor
		// Keep the Trade holder's last public balance before gifts are sent.
		if e.Phase == "environment" || e.Phase == "harvest_order" || e.Phase == "harvest" ||
			e.Phase == "proposals" || e.Phase == "voting" || e.Kind == "donation" {
			if id >= 0 {
				day.foodBeforeGifts[id] = e.Food
			}
		}
		switch e.Kind {
		case "harvest":
			amount := int(e.Amount)
			day.harvested[id] = amount
			day.openingFood[id] = max(0, e.Food-amount)
		case "pledge":
			if e.Amount > 0 {
				weight := min(0.5, e.Amount/max(1, v.Settings.GovernmentCost))
				day.signal(id, reputationProvision, weight)
			}
		case "donation":
			r := m.Trade[e.Target]
			r.Pool += int(e.Amount)
			m.Trade[e.Target] = r
			expectedDonation[id] = e.Target
			day.signal(id, reputationProvision, contributionWeight(v, e.Amount))
		case "received":
			if recipient, ok := expectedDonation[e.Target]; ok && recipient == id {
				day.foodBeforeGifts[id] = e.Food
				delete(expectedDonation, e.Target)
			}
		case "gift":
			r := m.Trade[id]
			r.Pool = max(0, r.Pool-int(e.Amount))
			m.Trade[id] = r
			giftSender[e.Target] = id
			day.signal(id, reputationProvision, contributionWeight(v, e.Amount))
		case "relief_planted", "relief_used":
			if e.Kind == "relief_planted" {
				day.planted[e.Plot] += int(e.Amount)
			}
			if sender, ok := giftSender[id]; ok {
				bySender := day.tradeRelief[e.Plot]
				if bySender == nil {
					bySender = map[int]float64{}
				}
				bySender[sender] += e.Amount
				day.tradeRelief[e.Plot] = bySender
				day.sentRelief[sender] = true
			}
		case "eat":
			if m.recordMeal(v, id, int(e.Amount), e.Food, p.Trade == id, &day) {
				// This is evidence of possible office misuse, with reduced weight
				// because food is fungible and its provenance is inferred.
				day.signal(id, reputationTrade, -0.5)
			}
		case "excluded":
			delete(m.Body, id)
			if r, ok := m.Trade[id]; ok {
				r.Pool = 0
				m.Trade[id] = r
			}
		case "sanction_applied":
			m.recordSanction(e.Message, id, p.Justice, &day)
		}
	}
	return day
}

func contributionWeight(v View, amount float64) float64 {
	return min(1, amount/float64(max(1, 2*v.Settings.DailyFood)))
}

// recordMeal updates the observed body and pool. It flags possible excess
// eating by a Trade holder who still holds donated carrots.
func (m *memory) recordMeal(v View, id, meal, balance int, heldTrade bool, day *dailyEvidence) bool {
	body, ok := m.Body[id]
	if !ok {
		body = v.Settings.BodyCapacity
	}
	if _, seen := day.bodyBefore[id]; !seen {
		day.bodyBefore[id] = body
	}

	repair := int(math.Ceil(v.Settings.BodyCapacity - body))
	r := m.Trade[id]
	misused := heldTrade && remaining(v) > 2 && r.Pool > 0 && meal > v.Settings.DailyFood+repair
	if r.Pool > 0 {
		r.Pool = min(r.Pool, balance)
		m.Trade[id] = r
	}
	body = min(v.Settings.BodyCapacity, body+float64(meal-v.Settings.DailyFood))
	if body < v.Settings.BodyCapacity {
		m.Body[id] = body
	} else {
		delete(m.Body, id)
	}

	return misused
}

func (m *memory) recordSanction(message string, id, justice int, day *dailyEvidence) {
	// The receipt names the offender as its actor. Its message contains the
	// sanction in word three and the evidence ID in word six.
	parts := strings.Fields(message)
	if len(parts) != 6 {
		return
	}
	evidence, err := strconv.Atoi(parts[5])
	b, known := m.Breaches[evidence]
	if err != nil || !known {
		return
	}
	if justice >= 0 {
		if parts[2] == sanctionFor(b, m.Sanctions[id]) {
			day.signal(justice, reputationJustice, 0.5)
		} else if parts[2] == "fine" && b.Empty {
			day.signal(justice, reputationJustice, -0.75)
		} else {
			day.signal(justice, reputationJustice, -0.5)
		}
	}
	m.Sanctions[id]++
	delete(m.Breaches, evidence)
}
