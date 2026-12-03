//go:build agent

package main

import "math"

const (
	reputationStewardship = "stewardship"
	reputationProvision   = "provision"
	reputationTrade       = "trade"
	reputationJustice     = "justice"

	reputationHalfLifeDays = 60
	stewardshipPriorWeight = 2.5
	otherPriorWeight       = 4.0
	reputationEvidenceCap  = 8.0
)

// evidence stores decaying, weighted observations. Positive and negative
// evidence are kept separately so the estimate remains neutral when unknown.
type evidence struct {
	Positive float64 `json:"positive,omitempty"`
	Negative float64 `json:"negative,omitempty"`
	Updated  int     `json:"updated,omitempty"`
}

type reputation struct {
	Stewardship evidence `json:"stewardship,omitempty"`
	Provision   evidence `json:"provision,omitempty"`
	Trade       evidence `json:"trade,omitempty"`
	Justice     evidence `json:"justice,omitempty"`
}

type dailySignals struct {
	Sum float64
}

type reputationSignals struct {
	Stewardship dailySignals
	Provision   dailySignals
	Trade       dailySignals
	Justice     dailySignals
}

func (e *evidence) decay(day int) {
	if e.Updated == 0 {
		e.Updated = day
		return
	}
	if day <= e.Updated {
		return
	}
	retention := math.Pow(0.5, float64(day-e.Updated)/reputationHalfLifeDays)
	e.Positive *= retention
	e.Negative *= retention
	e.Updated = day
}

func (e *evidence) add(day int, signal float64) {
	e.decay(day)
	signal = max(-1, min(1, signal))
	if signal == 0 {
		return
	}
	weight := math.Abs(signal)
	old := e.Positive + e.Negative
	if old+weight > reputationEvidenceCap && old > 0 {
		keep := max(0, reputationEvidenceCap-weight) / old
		e.Positive *= keep
		e.Negative *= keep
	}
	if signal > 0 {
		e.Positive += weight
	} else {
		e.Negative += weight
	}
}

func reputationPrior(kind string) float64 {
	if kind == reputationStewardship {
		return stewardshipPriorWeight
	}
	return otherPriorWeight
}

// score is a neutral-prior estimate in [-1, 1]. The more frequently observed
// stewardship category can respond sooner; sparse categories remain cautious.
func (e evidence) score(prior float64) float64 {
	return (e.Positive - e.Negative) / (prior + e.Positive + e.Negative)
}

func (r *reputation) decay(day int) {
	r.Stewardship.decay(day)
	r.Provision.decay(day)
	r.Trade.decay(day)
	r.Justice.decay(day)
}

func (r *reputation) forKind(kind string) *evidence {
	switch kind {
	case reputationStewardship:
		return &r.Stewardship
	case reputationProvision:
		return &r.Provision
	case reputationTrade:
		return &r.Trade
	case reputationJustice:
		return &r.Justice
	default:
		return nil
	}
}

func (s *dailySignals) add(signal float64) {
	if signal == 0 {
		return
	}
	s.Sum += signal
}

func (s dailySignals) value() float64 {
	return max(-1, min(1, s.Sum))
}

func (r *reputationSignals) add(kind string, signal float64) {
	switch kind {
	case reputationStewardship:
		r.Stewardship.add(signal)
	case reputationProvision:
		r.Provision.add(signal)
	case reputationTrade:
		r.Trade.add(signal)
	case reputationJustice:
		r.Justice.add(signal)
	}
}

func (m *memory) decayReputations(day int) {
	for id, r := range m.Reputation {
		r.decay(day)
		m.Reputation[id] = r
	}
}

func (m *memory) addReputation(id int, kind string, signal float64, day int) {
	if signal == 0 {
		return
	}
	if m.Reputation == nil {
		m.Reputation = map[int]reputation{}
	}
	r := m.Reputation[id]
	if evidence := r.forKind(kind); evidence != nil {
		evidence.add(day, signal)
	}
	m.Reputation[id] = r
}

func (m *memory) reputationScore(id int, kind string, day int) float64 {
	if m.Reputation == nil {
		m.Reputation = map[int]reputation{}
	}
	r := m.Reputation[id]
	r.decay(day)
	m.Reputation[id] = r
	if evidence := r.forKind(kind); evidence != nil {
		return evidence.score(reputationPrior(kind))
	}
	return 0
}

func (m *memory) moreReliable(a, b int, kind string, day int) bool {
	return b < 0 || m.reputationScore(a, kind, day) > m.reputationScore(b, kind, day) ||
		(m.reputationScore(a, kind, day) == m.reputationScore(b, kind, day) && a < b)
}

func (m *memory) moreSuitable(a, b int, kind string, day int) bool {
	if b < 0 {
		return true
	}
	aRole := m.reputationScore(a, kind, day)
	bRole := m.reputationScore(b, kind, day)
	if aRole != bRole {
		return aRole > bRole
	}
	return m.moreReliable(a, b, reputationStewardship, day)
}

func (m *memory) misusedTradeOffice(id int) bool {
	r := m.Reputation[id].Trade
	return r.Negative >= 1 && r.score(otherPriorWeight) <= -0.20
}

func (m *memory) underperformedJusticeOffice(id int) bool {
	r := m.Reputation[id].Justice
	return r.Negative >= 1 && r.score(otherPriorWeight) < 0
}
