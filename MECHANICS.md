# slopdev

*sling slop. make money.*

Ambivalent Systems · Full game design · Button demo available

Read [architecture](ARCHITECTURE.md), [design questions and experiments](docs/design-queue.md), [art direction](docs/art/README.md), and [copy bank](docs/copy-bank.md) alongside this document.

**Status convention.** Decisions are accepted design intent. Targets guide experiments. Proposals are suggestions. Open items need a decision. Verification requires separate evidence from a build, scenario or playtest. The [button demo](README.md) tests startup and interaction through a three-click reward. The planned opening below credits a sale already made. Demo clicks do not establish a Marketing rate or an extra opening payout.

## 1. Experience and scope

**Controls.** Players must be able to play from startup through the ending using a mouse alone or a controller alone. Provide an on-screen keyboard for player names. A physical keyboard is optional. Each player can remap controller actions. Swapping occupied buttons keeps Select and Back available. The D-pad and left stick always move focus. Offer automatic controller labels with a manual override. Keep reduced motion and animation speed independent of gameplay timing.

**Profiles.** Name entry uses eight cells, digits, uppercase QWERTY keys and spaces. Done requires a nonblank name. Cancel preserves the previous name. Deleting a profile requires explicit confirmation with Cancel focused. Other slots keep their progress.

**Decision.** One indie developer orchestrates an AI slop studio. The player clicks Marketing, researches capabilities, buys labor and infrastructure, and optimizes an endlessly growing catalog of interchangeable games. The player never designs an individual title. Sales finance more production. Eventually every potential customer has become an input to that production.

The player should enjoy reading the studio, predicting where an investment pays off, and watching it work. Manual Marketing stays available. The intention is an active incremental with light automation. Thinking through research while the studio runs should feel productive. Every expansion requires the player's authorization. Once authorized, workers perform their jobs automatically. The player owns the consequences all the way to the final conversion.

**Playtest goal.** In a mature studio, players should spend more time weighing investments, reading Research and watching production than pressing Marketing. Check whether light clickers stay engaged between purchases. Give each investment a turn as the attractive choice, from adding another agent to buying a stronger generation, improving existing agents through research or hiring a human to amplify their work.

**Working targets.** About US $4.99. A satisfying first trip to an ending. Three hours was an early estimate. Let the content and measured play determine duration. The first human hire around 60–90 minutes is equally provisional. There is no established replay, prestige or reset system. Partial offline earnings are a candidate for late research. Full passive play falls outside the current direction.

## 2. From launch to the second sale

**Decisions.** Use the Ambivalent Systems splash from DUELLO, including music and animation. Provide a slopdev-specific title screen, local player profiles, settings and achievements. On a new studio, present the cartoon pig coin with the owner's opening line:

> congratulations, you've sold your first ai generated game and earned your first slop-token

The opening award represents a sale already made. Start with one completed game, one credited slop-token, one paid-for, working slop-engineer and game #2 underway. Both header bars move from the outset. A returning studio resumes its existing progress. Engineering starts researched under the current research model.

The catalog supplies slow automatic sale progress. The player can immediately click Marketing. Each click launches a visible delivery. An active player should be able to afford another pig soon. The first genuine choice is a second engineer versus researching Marketing and hiring the first marketer. Compare the whole cost to get each working. Marketing research alone opens the tile.

**Prototype.** Try 30–60 seconds for the starting engineer to finish #2 without upgrades. Measure the first hire, the first completed build and the first increased payout independently. Keep all numerical values in this example tunable.

## 3. The two loops

**Decisions.** Slop-tokens are the common currency for research, purchases, wages and agent upkeep. Clocks measure build work. Sales progress measures work toward the next payout. Catalog size counts unnamed completed games.

| Delivery | Destination | On completion |
|---|---|---|
| Passive sales, player clicks, marketing work | Next Sale | Credit the catalog-sized base payout and begin the next sale |
| Engineering work | Next Game | Add a game and immediately start the next build |

Base tokens per sale equal completed games at payout. One game yields one, two yield two, three yield three. A build changes future payouts. Keep sales frequency distinct from payout size. The pipeline runs continuously while funded. The initial design uses labor and upkeep costs. Any additional per-build fee would require a design decision.

**Worked example.** A player launches a marketing blip while the catalog contains one game. Game #2 completes before that blip lands. If the blip completes the sale, the payout is two. The tie case where both land on the same tick is open.

**Proposal.** Carry excess progress across boundaries. With a target of 100, a delivery of 25 at 90 completes one cycle and leaves 15. Handle several completions from one arrival and account for every token. Validate the rule at late-game speeds.

## 4. Operations

**Decisions.** Operations and Research are the two gameplay views. Both display the same persistent live header with the token balance and progress toward Next Sale and Next Game. Keep the catalog count and effect of the next sale easy to see. The studio continues while browsing Research.

Operations is a growing web of clickable medallions and glowing routes. Fit more of it on screen as the studio expands. Each worker type and tier has a medallion and an owned count. Clicking it opens a glossy nearby bubble with controls for buying more. A player should see the price, change in output and recurring cost before committing. Details belong on hover or equivalent focus. Every displayed total should be explainable from its contributors.

Every completed research purchase visibly changes Operations. A newly researched type fades into view at zero owned with a route drawing toward the affected system. Hiring activates its output. A change to an existing capability can emphasize its affected routes and visibly alter traffic. The working design returns automatically to Operations after research. The alternative of staying to buy several technologies is under discussion.

**Example.** With Marketing researched and zero marketers hired, the player can research and hire a slop-artist. The artist helps engineering immediately. Hiring the first marketer visibly activates the artist's sales route. The player pays for that artist only once.

### Blips and feedback

The first pig coin teaches the sight and sound of success. Keep that coin recognizable even in a flood of transactions. A tiny manual delivery alongside all that machinery is part of the joke.

- Only arriving blips advance a bar. A manual click reacts locally and launches immediately. Its progress registers on arrival. Passive progress also needs a visible source.
- A modifier can sit inline. A blip grows smoothly through it and arrives on the original schedule. As an example, +2 leaves a marketer and +4 arrives after amplification. A modifier's exact contribution must be inspectable.
- More frequent work produces more frequent traffic. Stronger deliveries produce larger hits. Show regular positive work and negative upkeep amounts at their sources. Identify currency clearly so that clocks and sales progress cannot be mistaken for income.
- Larger gains deserve bigger visual emphasis. Preserve a stable readable header. Individual numbered blips, symbols, route thickness, grouping crowded traffic and launch/arrival labels are candidates for visual testing.
- Make changes perceptible even when the web is offscreen. A proposal for Research is to show the final leg of each delivery inside the header. Headless play uses the same arrival schedule.

## 5. Purchases and labor

**Decisions.** Research a capability with tokens, then buy units in Operations with tokens. Repeat purchases of the same type become increasingly expensive. Quantity, quality and acquiring a stronger generation are competing investments. Generations coexist, with distinct counts and output. Keep earlier investments active. The player cannot sell, fire, deactivate, downgrade or undo purchases. Agents never purchase or expand on their own. Human consumption is an explicit recipe exception.

| Role | Effect |
|---|---|
| Slop-engineer | Produces build clocks from the start |
| Slop-marketer | Automates Marketing in visible beats alongside player clicks |
| Slop-artist | Modest hybrid support for engineering and marketing. Marketing support requires a purchased slop-marketer |
| Meat engineer | Amplifies engineering output |
| Meat marketer | Amplifies automated sales work as blips pass through |
| Meat artist | Modest amplification of both agent specialties |
| Slop-machine | Physical robot capable of work in meatspace, including eventual replacement of human tasks |
| Infrastructure | Enables expansion. Dedicated servers precede industrial and political absurdity |

Software agents are pigs. Physical robots are slop-machines. Humans arrive after a substantial solo phase. Every human job should eventually be automatable. Human and artist stacking, any bonus to manual clicks, tier pricing curves and hard capacity constraints remain open.

**Content candidates.** Model parodies Cletus, Bistro and Mun. Candidate research includes prompt caching, data-driven architecture, agent harnesses, parallel tool use and Consulting Agents of Agentic Agency. Favor recognizable consequences for genuine engineering techniques. Consultants can improve independent work within a task. Spending authority stays with the player. Specialty channels like TikTok and Reddit are deferred. Prompt engineers shrinking build targets are parked.

## 6. Upkeep and recovery

**Decisions.** Operating agents consume tokens and employed humans draw visible wages. Insufficient tokens interrupt agent production. Show large flashing red OUT OF TOKENS on affected pigs. Automatically restart when affordable. The player needs a recoverable route back to production, including after reckless permanent purchases.

**Working rule to test.** Check affordability at the payment deadline. Honor paid work and deliver in-flight blips. Manual Marketing and baseline catalog sales remain available. Measure how long recovery lasts. Payment priority, partial funding, human behavior during a deficit and threshold for restart are open. Verify that the opening token survives long enough for a player to understand it.

## 7. Research and discovery

**Decisions.** A horizontally scrolling prerequisite graph grows to the right. There are multiple legal investment orders. Most branches converge before the end. Research completion alone satisfies research dependencies. Ownership counts affect operational output and explicit purchase recipes.

**Experience goal.** Reach the ending with a nearly full research tree. Branches can converge while leaving entire optional chains untouched. Compare how much research the shortest legal route skips with typical playthroughs before setting a target percentage.

Engineering and Marketing are the two root technologies. Engineering starts complete. Researching Marketing satisfies the second prerequisite for Slop-Artist even at zero marketers. This reveals the artist for research. Paying for that research adds its Operations tile. Buying an artist is a separate transaction. Human hiring and later industrial expansion need additional intervening research. The full sequence is open.

Distant nodes and routes disappear into fog. Near locked nodes use silhouettes derived from their actual artwork. Keep names and effects hidden. As prerequisites complete, reveal the actual artwork gradually. The End becomes identifiable only after the penultimate research. Preserve surprise in achievement descriptions and other previews too.

**Proposal.** Show one generation of silhouettes beyond available research. Light connecting edges, restore color and sweep a highlight across a new option. Prototype a short sequence around half a second. Multiple-parent reveal boundaries, visible category rims and scrolling limits need specification.

## 8. Human value and collapse

**Decisions.** Humans progress through three economic roles. Specialists improve output. Scarce professions become bottlenecks for stronger agents. Finally human labor becomes a material consumed in advanced contraptions. Each purchase explicitly shows its human cost. A consumed worker leaves payroll and transfers all production bonuses permanently to the contraption. Preserve the bonus even when zero employees of that kind remain. Keep the transfer and eliminated wage visible.

**Example.** A machine absorbs two of five engineers. Three keep drawing wages. The other two contributions persist under the machine, exactly once. The machine's own cost is accounted for separately. Whether a later upgrade improves inherited bonuses needs a rule.

Preserve the effective benefit across its original scope. Two absorbed marketers who amplified every eligible marketing pig must still benefit all those pigs across generations, even if the machine itself produces build work. Before purchase, show the number consumed by profession, bonuses retained, wages eliminated, machine upkeep and net recurring change. Total costs can rise even as payroll falls.

The population display eventually shows eight billion possible consumers bleeding into a red region of meat slaves. Give the player a long, visible warning as consumers disappear while sales can still grow. The economic impact becomes noticeable when very few consumers remain. The collapse is quick. The player sees the consequences before deliberately authorizing the final conversion. Zero consumers means zero further sales. The closing message explicitly ties the destruction of demand to optimizing slop-tokens. Follow the ending with a studio recap linking the size of the catalog, lifetime earnings and research progress to the loss of the last customer. Keep the three-click demo's reward summary separate.

**Candidates.** The first political recruit could be a willing participant, perhaps a senator whose purchase reveals the meter. Later, physical machines could force consumers into silicon mining. Clearing forests, draining a lake, and building orbital datacenters escalate the joke. The exact order, acquisition batches and population accounting are open. One proposal removes people from demand at hire, then transfers them between employed and consumed without a second subtraction. Reserve the final consumer conversion for the player's explicit action. Test a last Marketing click reporting zero reach and the familiar sound of coins falling silent.

## 9. Achievements and profiles

**Decisions.** At least 100 achievements. Their purpose is celebration, milestones and satire. All gameplay progression belongs to research and its purchases. Achievements grant zero gameplay benefits. Support multiple independent players on one installation. Preserve each player's progress, achievements and language preference.

**Proposals.** A short nonblocking medallion, sound and gold particle burst celebrates an achievement. Test simultaneous awards and spoiler concealment. Track cumulative earnings independently of current balance. Decide how local achievements relate to a shared Steam account and whether one profile can hold several studios.
