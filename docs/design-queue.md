# Design queue

## Resume here

**Next session — design the Operations screen with Justin.** Start with [the opening and the two loops](../MECHANICS.md#2-from-launch-to-the-second-sale), [Operations](../MECHANICS.md#4-operations) and the [Arcade art references](art/README.md). See [TODO](../TODO.md) for implementation and remaining hardware checks. The [new game checklist](new-game-checklist.md) collects reusable practices.

**First question.** Should players be able to pause one agent at a time? Try a control on each paid role that adjusts how many work. Show active and owned counts, idle routes and the revised bill before confirming. Preserve work and ownership. A manually paused agent stays paused after recovery. Test pausing the engineer so one token can restart the marketer. Decide how to handle paid time and prevent toggling just before a bill to escape upkeep.

### Opening decisions after the marketer prototype

1. Test earning one vibe per completed build against early employee unlocks. Should Word of Mouth spend only vibe tokens? Test a visible, upkeep-free source of passive sales during a shortage. Until then the only recovery action is manual Marketing.
2. Set the second engineer price and contribution after Marketing Agent. Compare doubling build speed with hiring a second marketer for two tokens.
3. Test the shared first deadline one minute after sale two. Should a hire just before collection owe a full token immediately? Compare a full minute per hire. Test full-team restart against priority funding.
4. Decide how long manual deliveries travel after sale two. Test credit on arrival with builds first on a tie, then payment, including across tab changes and reloads. The prototype credits manual input immediately.
5. Compare the next purchases. Try Prompt Caching against the first artist hire. Test the additive artist bonuses against specialist hires. Decide whether to stay in Research after purchase.
6. Check whether the engineer can finish too many games while the opening explanation is visible. Both opening payouts stay fixed. Compare the first larger sale for a fast player and one who pauses to read.

Sketch the opening board and a crowded version before commissioning individual assets. Keep Next Sale, Next Game, balance, catalog size and next payout readable. Show the first working engineer, manual Marketing, a purchase bubble and the route to Research. Check mouse and controller focus at actual play size. The opening sale is credited once. Prices and cadence still need tuning.

## Demo and open decisions

**Second sale check.** Wait on the coin explanation. The follow-up line must stay hidden until the next click. Finish the next three Marketing clicks within two seconds and again at a slower pace. Check that the line fades once without blocking input or restarting. Both runs should reach 2 sales and −8 tokens. Continue through sale 11 to verify a positive balance. Switch tabs and reopen the studio through Options to check partial progress.

The demo remembers the selected player across three local slots and saves every Marketing click. Compare the timing of the first purchase with the first completed game. Research saves each purchase. Test the provisional [tree](../data/research.json) for readable prerequisites, optional branches and reasonable waits between unlocks. Name entry uses eight cells and uppercase QWERTY keys. The final slot count remains open.

The prototype stays on the tree after a purchase. Should every purchase return automatically, or should the player be able to stay for successive purchases? Preserve the visible result for each upgrade either way. Avoid replaying economic effects when the player returns.

**Simulated pacing, December 22, 2026.** `go run ./tools/playthrough` with the current catalogs at one click per second reaches The End in 10.6 minutes without hiring, 9.2 with steady hiring and 4.4 to 4.9 on the fastest routes found. The simulated player buys instantly. Without heavy hiring almost all waiting is for vibes, so three clicks a second is no faster than one. Vibes arrive one per game while gold per sale grows with every game. Decide what should set the pace in the middle of the game and what gold should still be for.

## Later decisions and dependencies

1. Compare early meat hires with model improvements. Tune agent prices and research costs together. Settle the split between one-time upgrades and repeatable units.
2. Define sale and build targets, baseline cadence, manual contribution, excess work, travel duration, simultaneous events, amplified quantities and stacking. These determine the headless reference examples.
3. Choose upkeep deadlines, whether payment is pooled, treatment of humans, and safe recovery. Decide if agent cost growth uses total ever bought. For humans, distinguish lifetime hires from remaining workers after consumption.
4. Define population membership on hire, indirect conversions, [industrial acquisition](#population-before-late-game-pricing) and the last consumer safeguard. A recipe can never remove the same person twice. Decide how a machine doing different work preserves the original scope of inherited benefits. Specify whether later research improves inherited benefits.
5. Decide how research hides distant routes, how an actual silhouette reads inside a circle, and how controllers inspect tooltip details. Test asset scale before locking graph density.
6. Decide how Research shows arrivals while Operations is offscreen. Determine banking, saving, pause and offline behavior across menus and profile switches.
7. Author 100 or more achievement triggers as features settle. Decide spoiler handling and local versus platform progress. Confirm target platforms. Test the recap with real studio totals when the economy supplies them.
8. Parked ideas include prompt engineers reducing targets, channel-specific marketing pigs, separate energy capacity, a technical debt mechanic, and partial offline earnings. The slogan's placement on Steam artwork needs a current platform check.
9. Would recent token transactions help explain a missed payment? Try a short history from the balance showing sales, wages and upkeep. Compare it with inspecting the existing routes and cost breakdowns.
10. Should achievements unlock cosmetic slop-token designs? Try the same appearance in the balance, reward bloom and coin showers. Check that players still recognize one currency with the same value at every size.

## Population before late-game pricing

At industrial scale, is the studio still hiring specialists in batches or unlocking a new way to put whole populations to work?

**Proposed comparison.** Keep individual pricing for early specialists. Test research that unlocks cohorts priced per operation or facility level, with a separate count of people acquired. Compare direct conversion by machines under explicit player orders. Bulk buying alone leaves the price curve intact. Even an illustrative 1% increase per person multiplies the starting price by about 1.64 × 10⁴³ after 10,000 steps. Decide whether cohorts supply specialists, generic labor or another input, and whether a million people grant a million specialist bonuses.

**Reachability test.** Suppose an optional machine absorbed every engineer, four consumers remain and the next mandatory machine requires five engineers. More tokens cannot fix this. Test reserving required workers, accepting substitute professions or allowing separately authorized population transfers. Check that permanent purchases leave a legal route to the ending and that each person leaves demand only once.

**Final consumer test.** With an empty bank and dwindling demand, verify that the last action stays reachable and deliberate. If The End is a research node, does it perform the conversion or reveal an Operations action? A routine research confirmation must never trigger an unexpected ending.

## Prototype and evidence plan

### Proposed first playable milestone

Aim for the first larger sale after a real investment. Keep tuning adjustable. These checks describe future experiments.

1. Start with −10 tokens and 0 sales. Check ⅓ and ⅔ beneath Marketing with no wires or counter changes. Wait longer than a build, then click a third time. Verify a full bar, pig coins traveling from Marketing to Sales and then to the balance, one visible +1, −9 tokens and 1 sale. Check that the coin blooms from Tokens on payment arrival and the explanation stays readable above the board. Repeat with rapid clicks, reduced motion and reloads during the reveal. Check for duplicate credits or a second charge for the first game.
2. Launch a manual Marketing delivery. Check the bar just before and at arrival. Repeat with a switch to Research in flight and compare amount and simulation time.
3. Buy Marketing Agent for one token. From identical saves compare another engineer with a second marketer. Record affordability through the hire. Finish #2, start #3 automatically and verify the next ordinary sale pays two. Keep simultaneous sale and build completion as a separate open case.
4. Miss upkeep and check the red warnings. Measure useful work after recovery. Repeated restarts that never fund another purchase fail the test.
5. Compare both routes with equal click budgets, varied input rates and time spent reading Research. Track net tokens, catalog size, time to hire and first doubled payout, idle stretches and available choices.
6. Save mid-delivery and compare resumed play with uninterrupted play across two independent profiles. Replay identical commands with rendering and headless execution. Compare balances and event order.

### Additional proposed checks

- Decide how to handle version 1 demo slots. Test fresh, partial, completed and unreadable slots, including recovery from interrupted saves. Retain held-input, controller focus and slot isolation tests.
- Check English completeness, matching placeholders, long translated amounts, live language switching and hidden titles.
- Limit simulated purchase strategies to player-visible research. Use a separate full-graph validator for hidden dependencies and unreachable nodes. Compare research skipped on a minimal legal path and typical routes.
- Use a separate late-game scenario for mass acquisition, fog, busy effects and inherited bonuses. Compare output across eligible generations before and after a transfer to a machine with a different job.

### Playthrough comparisons

| Experiment | Measure or observe |
|---|---|
| Second engineer versus second marketer, early hybrid, balanced and reckless purchases | Use matched click budgets and decision intervals. Log every choice, cost, reason and rejected action. Compare time to first hire, release, +2 sale and next viable choice |
| Long playthroughs with light, frequent and zero manual clicks | Time to reveal, afford and actually buy each milestone. Report longest wait between new choices, income, burn, catalog, time to ending and remaining research. Zero clicks is a diagnostic case |
| Token starvation | Empty bank on payroll day. Record restart delay, productive time after recovery and repeated stalls. Verify the player can escape through legal actions |
| Human recipe | Count before/after heads, wages, inherited bonus and consumers. Reload and repeat calculations. Verify transfer exactly once |
| Presentation parity | Same command log in Research, Operations, headless and interrupted by save/reload. Compare final state and event totals |
| Late-game web | Use representative density and tiny icons. Can a player trace an amplified delivery and identify what costs too much while everything moves? |
| Ending | Verify final authorization, zero further sales, clear cause and a rapid collapse. Check hidden research and achievement spoilers |

Record actual findings with the game revision, scenario/configuration, and observation. Simulation can expose a long wait. A player needs to tell us whether it was boring.
