# Design queue

## Resume here

**Next session — design the Operations screen with Justin.** Start with [the opening and the two loops](../MECHANICS.md#2-from-launch-to-the-second-sale), [Operations](../MECHANICS.md#4-operations) and the [Arcade art references](art/README.md). See [TODO](../TODO.md) for implementation and remaining hardware checks. The [new game checklist](new-game-checklist.md) collects reusable practices.

**First question.** How should the opening pig coin give way to the live studio? I recommend showing it over the running board with the header visible. That lets the player see the credited token and game #2 progressing before the first click. Decide how to dismiss it and prevent that input from also triggering Marketing.

Sketch the opening board and a crowded version before commissioning individual assets. Keep Next Sale, Next Game, balance, catalog size and next payout readable. Show the first working engineer, manual Marketing, a purchase bubble and the route to Research. Check mouse and controller focus at actual play size. The opening sale is credited once. Prices and cadence still need tuning.

## Demo and open decisions

The demo remembers the selected player across three local slots and stops at the three-click reward. Research has no purchases yet. The planned studio starts with a sale already credited. Name entry uses eight cells and uppercase QWERTY keys. The opening presentation and final slot count remain open.

The working design returns the player to Operations after a purchase. The newer fog reveal also rewards staying on the tree. Should every purchase still return automatically, or should the player be able to stay for successive purchases? Preserve the visible result for each upgrade either way. Avoid replaying economic effects when the player returns.

## Later decisions and dependencies

1. Map the solo developer phase. Set the first agent prices and research costs together. Decide which model improvements occupy the space before the first human hire. Settle the split between one-time upgrades and repeatable units.
2. Define sale and build targets, baseline cadence, manual contribution, excess work, travel duration, simultaneous events, amplified quantities and stacking. These determine the headless reference examples.
3. Choose upkeep deadlines, whether payment is pooled, treatment of humans, and safe recovery. Decide if agent cost growth uses total ever bought. For humans, distinguish lifetime hires from remaining workers after consumption.
4. Define population membership on hire, indirect conversions, [industrial acquisition](#population-before-late-game-pricing) and the last consumer safeguard. A recipe can never remove the same person twice. Decide how a machine doing different work preserves the original scope of inherited benefits. Specify whether later research improves inherited benefits.
5. Decide how research hides distant routes, how an actual silhouette reads inside a circle, and how controllers inspect tooltip details. Test asset scale before locking graph density.
6. Decide how Research shows arrivals while Operations is offscreen. Determine banking, saving, pause and offline behavior across menus and profile switches.
7. Author 100 or more achievement triggers as features settle. Decide spoiler handling and local versus platform progress. Confirm target platforms. Test the recap with real studio totals when the economy supplies them.
8. Parked ideas include prompt engineers reducing targets, channel-specific marketing pigs, separate energy capacity, a technical debt mechanic, and partial offline earnings. The slogan's placement on Steam artwork needs a current platform check.
9. Would recent token transactions help explain a missed payment? Try a short history from the balance showing sales, wages and upkeep. Compare it with inspecting the existing routes and cost breakdowns.

## Population before late-game pricing

At industrial scale, is the studio still hiring specialists in batches or unlocking a new way to put whole populations to work?

**Proposed comparison.** Keep individual pricing for early specialists. Test research that unlocks cohorts priced per operation or facility level, with a separate count of people acquired. Compare direct conversion by machines under explicit player orders. Bulk buying alone leaves the price curve intact. Even an illustrative 1% increase per person multiplies the starting price by about 1.64 × 10⁴³ after 10,000 steps. Decide whether cohorts supply specialists, generic labor or another input, and whether a million people grant a million specialist bonuses.

**Reachability test.** Suppose an optional machine absorbed every engineer, four consumers remain and the next mandatory machine requires five engineers. More tokens cannot fix this. Test reserving required workers, accepting substitute professions or allowing separately authorized population transfers. Check that permanent purchases leave a legal route to the ending and that each person leaves demand only once.

**Final consumer test.** With an empty bank and dwindling demand, verify that the last action stays reachable and deliberate. If The End is a research node, does it perform the conversion or reveal an Operations action? A routine research confirmation must never trigger an unexpected ending.

## Prototype and evidence plan

### Proposed first playable milestone

Aim for the first larger sale after a real investment. Keep tuning adjustable. These checks describe future experiments.

1. Start with one title, one credited token, one paid-for engineer and #2 underway. Check the opening grant and award independently, each once. Vary the first upkeep deadline.
2. Launch a manual Marketing delivery. Check the bar just before and at arrival. Repeat with a switch to Research in flight and compare amount and simulation time.
3. From identical starts, hire another engineer on one route and research Marketing then hire a marketer on the other. Record affordability through the hire. Finish #2, start #3 automatically and verify the next ordinary sale pays two. Keep simultaneous sale and build completion as a separate open case.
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
| Engineer first versus marketer first, early hybrid, balanced and reckless purchases | Use matched click budgets and decision intervals. Log every choice, cost, reason and rejected action. Compare time to first hire, release, +2 sale and next viable choice |
| Long playthroughs with light, frequent and zero manual clicks | Time to reveal, afford and actually buy each milestone. Report longest wait between new choices, income, burn, catalog, time to ending and remaining research. Zero clicks is a diagnostic case |
| Token starvation | Empty bank on payroll day. Record restart delay, productive time after recovery and repeated stalls. Verify the player can escape through legal actions |
| Human recipe | Count before/after heads, wages, inherited bonus and consumers. Reload and repeat calculations. Verify transfer exactly once |
| Presentation parity | Same command log in Research, Operations, headless and interrupted by save/reload. Compare final state and event totals |
| Late-game web | Use representative density and tiny icons. Can a player trace an amplified delivery and identify what costs too much while everything moves? |
| Ending | Verify final authorization, zero further sales, clear cause and a rapid collapse. Check hidden research and achievement spoilers |

Record actual findings with the game revision, scenario/configuration, and observation. Simulation can expose a long wait. A player needs to tell us whether it was boring.
