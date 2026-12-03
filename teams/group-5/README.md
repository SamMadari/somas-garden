# Team F.R.E.D. strategy

FRED is a cooperative strategy for sharing a renewable but uncertain resource. It tries to keep a plot productive through restrained harvesting, adaptive local rules and coordination between plots. It prioritises the current meal and recovery from body damage, while allowing only a tightly limited, forecast-gated food buffer.

This guide explains what the Group 5 agent does and how its design connects to the SOMAS module material. The lecture links are conceptual: FRED is a programmed coursework strategy, not a complete implementation of any one theory or institution.

## The strategy in one pass

1. **Choose a plot with a workable social and resource position.** Estimate final load from current placements and the remaining population, using last month's plot distribution when available. Prefer plots projected to stay within sustainable yield; then consider low-trust residents, crowding and average trust.
2. **Share harvest access by need and trust.** Rank residents with higher trust first. Break ties by current food balance, then agent ID. Ask for a conservative amount based on a forecast of the field and next day's growth.
3. **Create local institutions when useful.** FRED agents sometimes sponsor founding and policy motions. Quota changes use a tolerance band and a persistence check to avoid repeatedly overturning nearby values. A proposal is not repeated while the same motion is already pending.
4. **Use elected roles to coordinate.** A Trade representative pools donations and sends gifts, prioritising plots that need aid after blight. A Justice representative reviews recorded breaches and can apply graduated sanctions.
5. **Update private experience at day close.** Public actions change trust estimates, field forecasts, remembered office holders, breach records and responses to failed ballots. Trust fades daily and receives additional month-end forgiveness.
6. **Use a small buffer only when the field can support it.** FRED learns recent plot-wide harvest and field production from public receipts. It forecasts three days ahead and gives at most one optional carrot per plot per day to a randomly selected FRED resident when that forecast says the plot can meet demand and remain productive. Shortage never triggers a coordinated multi-day stockpile.

## What FRED does by phase

| Game phase | FRED's policy | Main code |
| --- | --- | --- |
| Placement | Project final resident load from current placements and the remaining population. Prefer plots within sustainable yield; use the previous month's resident distribution to anticipate repeated crowding, then consider trust and crowding. | [`placement.go`](placement.go) |
| Harvest order | If the plot uses ranked harvest, order residents by trust, then available food, then ID. | [`harvest.go`](harvest.go) |
| Harvest | First request enough for today's meal and, when needed, one carrot to recover body condition. Private and active quotas cap optional harvest. A three-day flow forecast gates a one-carrot plot-wide buffer, allocated by a deterministic lottery with about one FRED recipient expected per plot per day. | [`harvest.go`](harvest.go), [`day_close.go`](day_close.go), [`evidence.go`](evidence.go) |
| Founding and proposals | Sponsor government, Trade and Justice appointments, ranked harvest, and restoration of an unusually high vote threshold. Propose quota changes only when the forecast is at least two carrots away from the active/default level; a two-carrot change must persist across two daily forecasts, while a larger gap can act immediately. | [`governance.go`](governance.go) |
| Voting | Vote on preferred candidates and policies. One expected clerk handles routine ballots; after a backed ballot fails, helper turnout scales with the yes-vote deficit from the failed tally and the failure count. One-carrot quota alternatives are inside FRED's tolerance band and do not receive opposition votes. | [`voting.go`](voting.go), [`governance.go`](governance.go) |
| Transfers | Residents donate surplus to their local Trade holder. Trade sends relief to blighted plots, or may make a small local gift to a hungry resident. If a FRED resident would still die after eating all their food, it first offers the carrots to its local Trade holder, then divides expected overflow among up to three of the most trusted local residents with nonnegative trust. Justice submits evidence-backed orders. | [`trade.go`](trade.go), [`justice.go`](justice.go) |
| Eating | Reserve an ordinary meal, manage personal stores and avoid eating pooled donations. Free mind is used for thinking. | [`trade.go`](trade.go), [`governance.go`](governance.go) |
| Day close and month end | Read public action receipts, assess compliance and outcomes, update trust and field memory, and apply monthly trust forgiveness. | [`day_close.go`](day_close.go), [`evidence.go`](evidence.go), [`trust.go`](trust.go), [`memory.go`](memory.go) |

All FRED residents run the same policy, but each resident has its own JSON memory. A deterministic random draw decides which residents act as the day's proposal clerks or extra voters. When a backed ballot fails, each FRED resident records the yes-vote deficit and uses it to raise the expected helper count on the next attempt. All votes in a phase are submitted simultaneously, so an agent cannot react to another FRED resident's vote from that same phase; participation adjusts on later attempts.

## How the strategy relates to the modules

### Shared-resource cooperation and game theory

The carrots are a **common-pool resource**: residents can access the same field, and one resident's harvest leaves less for everyone else. This creates the collective-action tension covered in **P2-L3 Game Theory** and **P2-L6 Ostrom Institution Theory**. Individually taking extra food can be attractive in the short term while making the group worse off through depletion.

FRED separates **need** from **optional storage**. It requests the current meal, plus one carrot when its body needs recovery. Those immediate needs can exceed a quota if necessary; the active quota and FRED's private quota are ceilings on optional harvesting, not targets that cause FRED to fill its stores. One extra carrot can be requested only if the plot-wide forecast passes and the resident wins the daily allocation draw.

The forecast learns what actually happens on each plot instead of treating every stock decrease as proof of collapse. At day close, let `S` be field stock after harvest but before relief planting, `H` be total recorded harvest, and `G = min(capacity - yesterday's stock, yesterday's stock × growth rate)` be expected growth. FRED estimates realized production as `P = (S - yesterday's stock) + H` and the production surprise as `X = P - G`. It smooths both recent plot harvest and production surprise with `new = 0.6 × old + 0.4 × observed`. Negative surprises are used as a fading caution signal; positive surprises do not count as dependable future supply.

At harvest, expected daily demand is `D = max(residents × daily food, smoothed plot harvest)`. Across three projected days, the model applies capped growth, the fading negative production signal, and expected blight and bumper effects. Each projected field must cover `D`; after deducting `D` and the optional carrot, it must retain at least `D ÷ growth rate` so that the plot can regrow a day's expected harvest. If any day fails either check, no optional buffer is allocated.

The optional buffer uses the same deterministic random-duty mechanism as FRED's proposal clerks. It aims for one selected FRED resident per plot each day, accounting for the expected number of FRED residents on that plot. This limits synchronized saving: a stressed forecast removes the optional buffer for everyone, while an ordinary shortage never activates a two-day reserve or suspends local donations. The lottery is an allocation heuristic; it cannot coordinate with other teams or guarantee that a randomly selected resident has room to store the carrot.

The 40-game emergent-behaviour study found a carrying-capacity cliff: plots above sustainable load collapsed quickly, and a high-population plot attracted repeated returns. FRED cannot see team labels, so placement estimates future load from current assignments and the remaining population. After the first month, it uses each plot's previous resident peak to estimate where later placements are likely to go. The estimate is a forecast, not a guarantee: other strategies can change their choices, and one team can still push a plot past its sustainable yield.

### Institutions, rules and self-organisation

**P1-L1 Autonomous Agents & Multi-Agent Systems** introduces institutionalised power: an action by an authorised role can change an institutionally recognised state. In FRED, residents propose and vote; elected Trade and Justice holders have powers that ordinary residents do not have. **P1-L2 Autonomic & Self-Organising Systems** and **P2-L6** connect to the strategy's attempt to adjust plot rules in response to changing resource conditions.

FRED can propose a limited harvest quota when its forecast differs materially and persistently from the active rule, elect or replace role holders, restore ranked harvesting, and undo an unusually high rule-change threshold. A one-carrot difference is treated as acceptable, which reduces quota limit cycles when another team consistently prefers a nearby value. This is a small self-organisation loop: observe conditions, propose a rule or role change through the available procedure, then update memory from the outcome. Quotas remain advisory; they cannot prevent determined over-harvesting. It does not autonomously rewrite rules outside the game's ballot process.

This buffer responds to the study's observed 3↔4 quota cycle between FRED and a team that repeatedly preferred 4, plus a 2↔3 cycle in all-FRED plots. Those repeated motions spent political mind without establishing a stable rule. The updated forecast also keeps growth arithmetic in floating point so integer truncation does not discard fractional regrowth before the quota comparison.

### Collective choice and voting

The proposals and ballots connect to **P2-L4 Computational Social Choice** and the collective-choice arrangements discussed in **P2-L6**. FRED uses ranked orders for harvest and token-weighted votes for institutions. Its randomized voter selection estimates the affirmative votes still needed and allocates a limited expected number of helpers; a failed ballot raises that expected turnout. This is a practical response to the mind cost of participation, not a guarantee of passage or a claim that abstention is always optimal.

The policy is intentionally selective about mind expenditure. Every accepted Yes or No vote costs mind, so FRED abstains when a motion does not need its support or opposition. When a FRED-backed motion fails, more team members join key ballots on the next attempt. This is a heuristic for overcoming coordination failure, not a claim that majority or token voting always finds the best decision. The knowledge-management lectures also warn that aggregating individual judgements can create inconsistent outcomes; FRED does not solve that broader problem.

The previous simulation showed that quota churn also made other teams spend more mind on ballots. FRED now remembers the yes-vote shortfall from its last failed ballot and uses a deterministic random draw to select an expected number of helpers for the next attempt. Because all residents' decisions in a voting phase are simultaneous, the helper group cannot adapt to votes cast in that same phase; it adjusts after observing a failed tally.

### Monitoring, trust and social relations

The agent uses public action receipts as evidence. **P3-L08 Social Relations** and **P3-L09 Knowledge Management** provide useful lenses for this memory: the code stores dyadic trust estimates and uses them when choosing plots, harvest order, nominees and gifts. Trust rises for observed contributions such as pledges, quota compliance and successful relief; it falls for breaches, skipped relief, misuse of donations and disagreement with FRED's votes. Quota compliance now adds `+0.005` rather than `+0.02`, vote agreement adds `+0.005` or `-0.005`, and each known score retains 98% of its value per game day before that day's evidence is applied. Month-end forgiveness multiplies remaining scores by `0.8`. This gives recent evidence more influence and reduces long-run drift toward the score limits.

This is a compact reputation heuristic, not a model of human belief, friendship or social networks. Agreement with FRED's own vote still affects trust slightly, so the score can reward alignment as well as helpful behaviour; that signal is deliberately small and decays over time. The trust values should be interpreted as policy signals used by the agent, not as objective measures of character.

### Dispute resolution and computational justice

**P2-L5 Alternative Dispute Resolution** and **P3-L7 Computational Justice** distinguish responding to a breach from distributing resources fairly. FRED's Justice role uses recorded evidence and a graduated response: a first offence or a breach while the resident's store was empty receives a warning; repeated offences can move to last place in the harvest queue and then a fine. Justice is also assessed for missed sanctions, while fining an empty-store resident reduces trust in the office holder.

That distinction matters. FRED does not sanction every excess harvest automatically: the code preserves an emergency exception for a resident who lacks enough food for an ordinary meal. The agent is trying to balance compliance with need and proportionality, but its evidence and thresholds are simplified. Sanctions depend on a government and an elected Justice holder being in place.

### Ostrom's design principles and governance

The clearest connections to **P2-L6 Ostrom Institution Theory**, **P3-L7 Computational Justice** and **P3-L10 Governance** are:

- **Collective choice:** residents can propose and vote on local rules and office holders.
- **Monitoring:** the agent reads a public record of harvests, donations, gifts and sanctions.
- **Graduated sanctions:** Justice can escalate responses to repeated breaches.
- **Conflict resolution and cooperation across plots:** elected Trade representatives route relief to a plot with blight.
- **Adaptation:** quota hysteresis responds to sustained stock forecasts while avoiding small rule oscillations; failed ballots change how many FRED residents participate next time.

These are partial correspondences, not a claim that FRED meets all of Ostrom's principles. It does not establish fully negotiated boundaries, locally crafted rules with all affected residents, independent monitoring, low-cost conflict-resolution forums, or recognition by external authorities. Trade and Justice are code-level roles within the simulator, not real-world institutions.

## Design choices and trade-offs

- **Need and sustainability:** ordinary harvesting follows a field forecast and a changing quota; it is not a guarantee that the plot will remain viable if other residents take more.
- **Need versus equal treatment:** harvest priority uses trust and current food balance rather than a pure equal-share allocation. This may help residents who are short of food, but it is not a neutral fairness rule.
- **Cooperation versus self-preservation:** FRED no longer declares its field doomed or builds a group-wide emergency reserve. It protects today's meal and body recovery, and permits only a forecast-supported, randomized one-carrot buffer. If the forecast is wrong or other agents suddenly harvest more, FRED can still face a shortage; it intentionally accepts that risk instead of contributing to a synchronized run on the field.
- **Trust versus dissent:** vote disagreement can lower trust slightly. That may help coordinate a consistent team policy, but it risks treating legitimate dissent as a negative signal.
- **Efficiency versus participation cost:** probabilistic clerks and vote-deficit-based helpers limit expected proposal and voting costs; ballot failure brings more voters in on the next attempt. Some ballots may still fail or take several days.
- **Local choice versus crowding:** FRED projects load from current placements, capacity and last month's plot popularity. This can avoid a plot that repeatedly attracts too many residents, but other teams can still change their placement patterns and overwhelm a field.
- **Relief versus local reserves:** Trade sends only surplus after reserving a meal and a small personal store. The amount of aid therefore depends on local abundance and representative capacity.

## Code map

- [`agent.go`](agent.go) dispatches the simulator callbacks.
- [`memory.go`](memory.go) defines the state saved separately for each FRED resident.
- [`harvest.go`](harvest.go) handles harvest ranking, quotas and the forecast-gated buffer.
- [`governance.go`](governance.go) defines proposal selection, nominations, founding pledges and participation sampling.
- [`voting.go`](voting.go) chooses ballots, allocates tokens and adapts after failures.
- [`trade.go`](trade.go) handles meals, donations, gifts and cross-plot relief.
- [`justice.go`](justice.go) records breach evidence and chooses sanctions.
- [`evidence.go`](evidence.go), [`trust.go`](trust.go) and [`day_close.go`](day_close.go) interpret public events and update memory.
- [`team.json`](team.json) gives the team's display name.

For the simulator interface and action semantics, see the project [agent API guide](../../docs/AGENT_API.md). For the existing mixed-plot blight experiment, see [FRED's blight study](../../docs/FRED_BLIGHT_PLOT_STUDY.md). That study examines outcomes; the strategy explanation here does not claim that FRED outperforms other teams without evidence from a specified experiment.
