# Team F.R.E.D. strategy

FRED is a cooperative strategy for sharing a renewable but uncertain resource. It tries to keep a plot productive through restrained harvesting, adaptive local rules and coordination between plots. It also has a survival fallback: when a field is already collapsing, an individual protects its own food supply instead of relying on restraint that other residents are not showing.

This guide explains what the Group 5 agent does and how its design connects to the SOMAS module material. The lecture links are conceptual: FRED is a programmed coursework strategy, not a complete implementation of any one theory or institution.

## The strategy in one pass

1. **Choose a plot with a workable social and resource position.** Prefer plots with fewer residents showing repeated, well-supported resource overuse, then lower crowding and stronger average stewardship evidence.
2. **Share harvest access by need, with stewardship as a tie-breaker.** Rank residents with less food first. For residents with the same food balance, prefer stronger stewardship evidence, then use agent ID. Ask for a conservative amount based on a forecast of the field and next day's growth.
3. **Create local institutions when useful.** FRED agents sometimes sponsor founding and policy motions. A proposal is not repeated while the same motion is already pending. Enough residents must vote for founding and cover the mind cost.
4. **Use elected roles to coordinate.** A Trade representative pools donations and sends gifts, prioritising plots that need aid after blight. A Justice representative reviews recorded breaches and can apply graduated sanctions.
5. **Update private experience at day close.** Public actions update separate estimates of stewardship, provision, Trade performance and Justice performance, alongside field forecasts, remembered office holders, breach records and responses to failed ballots. Reputation evidence gradually fades over game time.
6. **Protect survival under severe shortage.** When evidence suggests a plot is collapsing through over-harvest, FRED stores enough food for its own remaining days. This fallback is conditional, not the cooperative target.

## What FRED does by phase

| Game phase | FRED's policy | Main code |
| --- | --- | --- |
| Placement | Minimise the number of residents with a strongly negative stewardship estimate, then favour lower crowding and higher average stewardship. | [`placement.go`](placement.go) |
| Harvest order | If the plot uses ranked harvest, order residents by current food balance first, then stewardship estimate, then ID. | [`harvest.go`](harvest.go) |
| Harvest | Use an adaptive request based on field stock, growth, plot capacity, the active quota and stored food. Observe an emergency fallback on a doomed field. | [`harvest.go`](harvest.go) |
| Founding and proposals | When there is time, sponsor government, Trade and Justice appointments, a local quota, ranked harvest, and restoration of the default vote threshold if another rule raised it. | [`governance.go`](governance.go) |
| Voting | Vote on preferred candidates and policies. Prioritise founding, dissolution, Trade, quota and other institutional ballots; spend scarce mind and tokens in that order. Add voters after a backed ballot fails, then scale participation back after success. | [`voting.go`](voting.go), [`governance.go`](governance.go) |
| Transfers | Residents donate surplus to their local Trade holder. Trade sends relief to blighted plots, or may make a small local gift to a hungry resident. If a FRED resident would still die after eating all their food, it first offers the carrots to its local Trade holder, then divides expected overflow among up to three of the most trusted local residents with nonnegative trust. Justice submits evidence-backed orders. | [`trade.go`](trade.go), [`justice.go`](justice.go) |
| Eating | Reserve an ordinary meal, manage personal stores and avoid eating pooled donations. Free mind is used for thinking. | [`trade.go`](trade.go), [`governance.go`](governance.go) |
| Day close and month end | Read public action receipts, assess compliance and outcomes, update reputations and field memory, and decay old evidence over time. | [`day_close.go`](day_close.go), [`evidence.go`](evidence.go), [`trust.go`](trust.go), [`memory.go`](memory.go) |

All FRED residents run the same policy, but each resident has its own JSON memory. A deterministic random draw decides which residents act as the day's proposal clerks or extra voters. This spreads mind costs across a large team instead of having every copy submit every motion.

## How the strategy relates to the modules

### Shared-resource cooperation and game theory

The carrots are a **common-pool resource**: residents can access the same field, and one resident's harvest leaves less for everyone else. This creates the collective-action tension covered in **P2-L3 Game Theory** and **P2-L6 Ostrom Institution Theory**. Individually taking extra food can be attractive in the short term while making the group worse off through depletion.

FRED's normal harvest policy responds with a forecast rather than a fixed “always take the maximum” rule. `nextQuota` estimates post-harvest stock and expected regrowth, and `harvest` respects the active quota except when an immediate meal shortfall justifies a limited breach. When the field is already below the need line and yesterday's harvest indicates continued overuse, `doomedField` switches to self-protection. That fallback makes the tension explicit: cooperation is valuable while it can preserve the commons, but an individual cannot assume that others will cooperate once collapse is underway.

### Institutions, rules and self-organisation

**P1-L1 Autonomous Agents & Multi-Agent Systems** introduces institutionalised power: an action by an authorised role can change an institutionally recognised state. In FRED, residents propose and vote; elected Trade and Justice holders have powers that ordinary residents do not have. **P1-L2 Autonomic & Self-Organising Systems** and **P2-L6** connect to the strategy's attempt to adjust plot rules in response to changing resource conditions.

FRED can propose a limited harvest quota based on its stock forecast, elect or replace role holders, restore ranked harvesting, and undo an unusually high rule-change threshold. This is a small self-organisation loop: observe conditions, propose a rule or role change through the available procedure, then update memory from the outcome. It does not autonomously rewrite rules outside the game's ballot process.

### Collective choice and voting

The proposals and ballots connect to **P2-L4 Computational Social Choice** and the collective-choice arrangements discussed in **P2-L6**. FRED uses ranked orders for harvest and token-weighted votes for institutions. Its randomised clerk and escalation mechanisms are practical coordination choices for a team whose members do not have a shared-team label in their observations.

The policy is intentionally selective about mind expenditure. Every accepted Yes or No vote costs mind, so FRED abstains when a motion does not need its support or opposition. When a FRED-backed motion fails, more team members join key ballots on the next attempt. This is a heuristic for overcoming coordination failure, not a claim that majority or token voting always finds the best decision. The knowledge-management lectures also warn that aggregating individual judgements can create inconsistent outcomes; FRED does not solve that broader problem.

### Monitoring, reputation and social relations

The agent uses public action receipts as evidence. **P3-L08 Social Relations** and **P3-L09 Knowledge Management** are useful lenses for this design: FRED estimates how reliably an individual behaves in particular situations, rather than assigning one score for their overall character. Each resident stores four estimates for each observed agent:

- **Stewardship:** whether someone avoids unnecessary harvesting when the field is under pressure.
- **Provision:** whether someone makes observable contributions, such as a founding pledge, donation or gift.
- **Trade performance:** whether a Trade holder delivers useful relief or misuses pooled food.
- **Justice performance:** whether a Justice holder applies the expected graduated sanction and responds to actionable cases.

Each estimate keeps positive and negative evidence separate, applies a neutral prior, and stores an uncertainty-shrunk score. Unknown residents therefore begin neutral. Evidence is weighted by its strength, capped per category per day, and decays with a 60-day half-life. Stewardship uses a 2.5-unit prior because it is observed regularly; Provision, Trade and Justice use four-unit priors because their evidence is less frequent. Accumulated evidence is capped so new conduct can still change an old assessment.

For a category with prior weight `p`, positive evidence `P` and negative evidence `N`, the estimate is `(P - N) / (p + P + N)`. A single full-strength stewardship event therefore moves an unknown resident to `+0.286` or `-0.286`; in the less frequently observed categories, one full-strength event moves the estimate to `+0.200` or `-0.200`. Daily signals in each category are combined and clamped to `[-1, +1]`, so repeated same-day events cannot add more than one evidence unit in either direction. At most eight evidence units are retained per category, with older evidence scaled down proportionally when the cap is reached.

Older saved agent memories contain a single mixed trust score. FRED ignores that legacy value and starts the new, separate estimates at neutral because the old score combined behaviour with vote agreement and cannot be cleanly converted.

Harvest order puts current food balance ahead of stewardship. FRED uses stewardship only to distinguish residents with the same current balance. It no longer gives itself a fixed ranking bonus. Harvest above immediate meal need counts against stewardship, with a larger penalty when field stock is low; the quota-breach label by itself is not treated as proof of selfishness. An unavoidable meal does not count against a resident. The final two days of a month are excluded from this stewardship judgement because the resource reset changes the incentives.

Vote agreement no longer changes reputation. Disagreement is not evidence of poor resource stewardship or office performance. A delivered gift counts as provision; effective relief also informs the Trade-specific estimate in proportion to the share of the rescue need it met. Suspected misuse of donated food receives reduced weight because individual carrots are fungible. A missed sanction affects Justice reputation only when an actionable case remained unqueued while a Justice holder was in office; the agent does not separately model that holder's available mind. A sitting Justice holder is considered for replacement only after at least 1.0 accumulated negative Justice evidence (for example, two missed cases at `-0.5` each), preventing one weak or ambiguous event from triggering turnover. Trade misuse retains its separate gate of at least 1.0 negative evidence and a Trade score of `-0.20` or lower.

These are task-specific predictions from observable behaviour, not claims about hidden intentions. Reputation influences plot choice, tie-breaking among equally food-poor residents, office appointments and the choice among similarly needy local gift recipients. Sanctions still depend on public breach evidence and the rules, rather than on someone's general reputation.

### Dispute resolution and computational justice

**P2-L5 Alternative Dispute Resolution** and **P3-L7 Computational Justice** distinguish responding to a breach from distributing resources fairly. FRED's Justice role uses recorded evidence and a graduated response: a first offence or a breach while the resident's store was empty receives a warning; repeated offences can move to last place in the harvest queue and then a fine. Justice performance is assessed for proportionate sanctions and missed actionable cases, while fining an empty-store resident lowers the office holder's Justice-specific estimate.

That distinction matters. FRED does not sanction every excess harvest automatically: the code preserves an emergency exception for a resident who lacks enough food for an ordinary meal. The agent is trying to balance compliance with need and proportionality, but its evidence and thresholds are simplified. Sanctions depend on a government and an elected Justice holder being in place.

### Ostrom's design principles and governance

The clearest connections to **P2-L6 Ostrom Institution Theory**, **P3-L7 Computational Justice** and **P3-L10 Governance** are:

- **Collective choice:** residents can propose and vote on local rules and office holders.
- **Monitoring:** the agent reads a public record of harvests, donations, gifts and sanctions.
- **Graduated sanctions:** Justice can escalate responses to repeated breaches.
- **Conflict resolution and cooperation across plots:** elected Trade representatives route relief to a plot with blight.
- **Adaptation:** quotas respond to stock and expected regrowth; failed ballots change how many FRED residents participate next time.

These are partial correspondences, not a claim that FRED meets all of Ostrom's principles. It does not establish fully negotiated boundaries, locally crafted rules with all affected residents, independent monitoring, low-cost conflict-resolution forums, or recognition by external authorities. Trade and Justice are code-level roles within the simulator, not real-world institutions.

## Design choices and trade-offs

- **Need and sustainability:** ordinary harvesting follows a field forecast and a changing quota; it is not a guarantee that the plot will remain viable if other residents take more.
- **Need and stewardship:** residents with lower food go first. Stewardship can decide priority among equal food balances, which rewards sustainable conduct without placing reputation ahead of immediate need.
- **Cooperation versus self-preservation:** the doomed-field fallback stores food for the individual and stops ordinary residents from donating that day. An elected Trade holder can still route stored surplus. This can protect FRED residents while weakening collective recovery.
- **Reputation uncertainty:** early scores are intentionally close to neutral; this reduces snap judgements and means role selection may rely on weak evidence early in a run.
- **Efficiency versus participation cost:** probabilistic clerks limit proposal costs; ballot failure brings more voters in. Some ballots may still fail or take several days.
- **Relief versus local reserves:** Trade sends only surplus after reserving a meal and a small personal store. The amount of aid therefore depends on local abundance and representative capacity.

## Code map

- [`agent.go`](agent.go) dispatches the simulator callbacks.
- [`memory.go`](memory.go) defines the state saved separately for each FRED resident.
- [`harvest.go`](harvest.go) handles harvest ranking, quotas and the collapse check.
- [`governance.go`](governance.go) defines proposal selection, nominations, founding pledges and participation sampling.
- [`voting.go`](voting.go) chooses ballots, allocates tokens and adapts after failures.
- [`trade.go`](trade.go) handles meals, donations, gifts and cross-plot relief.
- [`justice.go`](justice.go) records breach evidence and chooses sanctions.
- [`evidence.go`](evidence.go), [`trust.go`](trust.go) and [`day_close.go`](day_close.go) interpret public events and update memory.
- [`team.json`](team.json) gives the team's display name.

For the simulator interface and action semantics, see the project [agent API guide](../../docs/AGENT_API.md). For the existing mixed-plot blight experiment, see [FRED's blight study](../../docs/FRED_BLIGHT_PLOT_STUDY.md). That study examines outcomes; the strategy explanation here does not claim that FRED outperforms other teams without evidence from a specified experiment.
