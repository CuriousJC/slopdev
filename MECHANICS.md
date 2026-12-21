# slopdev

*sling slop. make money.*

Ambivalent Systems · Full game design · Operations demo available

Read [architecture](ARCHITECTURE.md), [design questions and experiments](docs/design-queue.md), [art direction](docs/art/README.md), and [copy bank](docs/copy-bank.md) alongside this document.

**Status convention.** Decisions are accepted design intent. Targets guide experiments. Proposals are suggestions. Open items need a decision. Verification requires separate evidence from a build, scenario or playtest. The [Operations demo](README.md) allows unlimited manual sales at three clicks per sale. After the first two, each sale pays one token per completed game. Later Marketing rates for the full game remain open.

## 1. Experience and scope

**Controls.** Players must be able to play from startup through the ending using a mouse alone or a controller alone. Provide an on-screen keyboard for player names. A physical keyboard is optional. Each player can remap controller actions. Swapping occupied buttons keeps Select and Back available. The D-pad and left stick always move focus. Offer automatic controller labels with a manual override. Keep reduced motion and animation speed independent of gameplay timing.

**Profiles.** Name entry uses eight cells, digits, uppercase QWERTY keys and spaces. Done requires a nonblank name. Cancel preserves the previous name. Deleting a profile requires explicit confirmation with Cancel focused. Other slots keep their progress.

**Decision.** One indie developer orchestrates an AI slop studio. The player clicks Marketing, researches capabilities, buys labor and infrastructure, and optimizes an endlessly growing catalog of interchangeable games. The player never designs an individual title. Sales finance more production. Eventually every potential customer has become an input to that production.

The player should enjoy reading the studio, predicting where an investment pays off, and watching it work. Manual Marketing stays available. The intention is an active incremental with light automation. Thinking through research while the studio runs should feel productive. Every expansion requires the player's authorization. Once authorized, workers perform their jobs automatically. The player owns the consequences all the way to the final conversion.

**Playtest goal.** In a mature studio, players should spend more time weighing investments, reading Research and watching production than pressing Marketing. Check whether light clickers stay engaged between purchases. Give each investment a turn as the attractive choice, from adding another agent to buying a stronger generation, improving existing agents through research or hiring a human to amplify their work.

**Working targets.** About US $4.99. A satisfying first trip to an ending. Three hours was an early estimate. Let the content and measured play determine duration. There is no established replay, prestige or reset system. Partial offline earnings are a candidate for late research. Full passive play falls outside the current direction.

## 2. From launch to the second sale

**Decisions.** Use the Ambivalent Systems splash from DUELLO, including music and animation. Fade the intro MIDI with the logo. Start a bright, silly slopdev theme when the splash ends and loop it continuously across menus and gameplay. Provide a slopdev-specific title screen, local player profiles, settings and achievements. A new studio opens on Operations with the token counter showing **−10**. The first tile blooms into view beneath the counters. A pig beside the tile says in a speech bubble:

> Congratulations on your first game.  Now you need to market it

The first tile is manual Marketing. Start with **0 sales** and one completed game. The −10 balance already includes the ten slop-tokens spent making that game. An empty progress bar appears directly beneath the tile. Each click fills exactly one third of that bar.

| Marketing clicks | Bar beneath tile | Sales | Tokens |
|---|---|---|---|
| 0 | Empty | 0 | −10 |
| 1 | ⅓ | 0 | −10 |
| 2 | ⅔ | 0 | −10 |
| 3 | Full | 1 | −9 |

Only when the continuous bar fills, draw a glowing route from Marketing to Sales and another from Sales to the balance. A small pig coin travels to Sales. On arrival show the count rising from 0 to 1, then send a pig coin from Sales to the balance. Flash **+1** beside the spinning coin as the balance rises from −10 to −9. From that point, bloom a large gold pig coin out over the entire interface. Introduce the slop-token with this line:

> you've earned your first slop token!  of course, you had to spend ten slop tokens to make your first game so you'll need to earn a couple more

Both wires and the coin reveal show a single transaction. The first sale pays once, even if the player skips the animation or resumes the studio.

Reset the bar for the second sale. Only after the player clicks again, show this line once:

> that's a good little meat puppet.

Fade the line away over about two seconds. Marketing stays responsive throughout the fade. The second sale takes three clicks, each filling one third. It brings Sales to **2** and Tokens to **−8**. The player can finish before the line disappears.

The click that clears the coin also fills the first third. This keeps the three-click rhythm and earns the second token on click six.

Waiting cannot fill either opening bar or change either payout. Engineering starts researched with one paid-for Engineering Agent for game #2. The starter engineer begins building immediately and continues while Research is open. The prototype pauses in menus, including the hire confirmation. The first upkeep timer starts on sale two.

**Decision.** After the second sale, manual Marketing is still the only source of sale progress until the player spends their first positive slop-token on Marketing Agent. The purchase includes one working Marketing Agent beside the engineer. Every ten seconds it visibly delivers one third of a sale to Marketing. A lone funded marketer produces two sales per minute without clicks. Manual clicks and automated deliveries share one bar. Every source of progress or expense must have visible feedback.

**Prototype.** The starting engineer takes 45 seconds per game without upgrades, within the 30–60 second test range. Measure the first hire, the first completed build and the first increased payout independently. Keep all numerical values in this example tunable.

## 3. The two loops

**Decisions.** Slop-tokens fund opening research, purchases, wages and agent upkeep. **Vibe tokens** are the second currency. Earn one for every game built after the starting title and spend them alongside slop-tokens in early Research. Sales and games are counts.

**Planned.** Word of Mouth will introduce a visible source of passive sales that can keep paying during a shortage. It is a candidate for an early vibe-token purchase. Its price and cadence are open.

**Measures.** Clocks measure build work. Sales progress measures work toward the next payout. Catalog size counts unnamed completed games.

| Delivery | Destination | On completion |
|---|---|---|
| Player clicks, marketing work, later Word of Mouth | Next Sale | Credit the catalog-sized base payout and begin the next sale |
| Engineering work | Next Game | Add a game and immediately start the next build |

Sales counts completed sales. After the opening, base tokens per sale equal completed games at payout. One game yields one, two yield two, three yield three. A build changes future payouts. Keep sales frequency distinct from payout size. The pipeline runs continuously while funded. The initial design uses labor and upkeep costs. Any additional per-build fee would require a design decision.

**Worked example.** A player launches a marketing blip while the catalog contains one game. Game #2 completes before that blip lands. If the blip completes the sale, the payout is two. The tie case where both land on the same tick is open.

**Proposal.** Carry excess progress across boundaries. With a target of 100, a delivery of 25 at 90 completes one cycle and leaves 15. Handle several completions from one arrival and account for every token. Validate the rule at late-game speeds.

## 4. Operations

**Decisions.** Play or Resume opens Operations from the main menu. Operations and Research share one gameplay screen with two small browser-style tabs at the top left. The bottom-right gear opens Options, the only in-game route back to the main menu or Quit. Back during gameplay focuses the gear. The controller Options action opens it directly. Closing Options returns to the same tab. Keep Achievements on the main menu and omit gameplay footer instructions.

Operations and Research are the two gameplay views. Float a spinning gold pig coin and the token balance at the top left of both views. Reduced motion keeps the face stationary. Center Sales on Operations. Show the vibe balance at the top right of both tabs beside a silver pig coin wearing glasses. Keep Next Sale and Next Game progress, catalog size and the next payout easy to see. Place a continuous build bar and the number of the next game beneath the Engineering Agent. The studio continues while browsing Research.

**Navigation.** Drag empty space or a route to move the board. Research scrolls horizontally. Operations pans in both directions as the studio spreads. A draggable scrollbar along the bottom shows horizontal position and the visible fraction of the board. Keep the tabs, counters, gear and developer tools stationary. Group developer tools in a pop-out beside the tabs. During development, selecting an unfinished worker gives a brief notice and leaves production running. Each tab retains its own position during play. Keep Marketing reachable in the opening studio.

Operations is a growing web of clickable medallions and glowing routes. Fit more of it on screen as the studio expands. Each worker type and tier has a medallion and an owned count. Clicking it opens a glossy nearby bubble with controls for buying more. A player should see the price, change in output and recurring cost before committing. Details belong on hover or equivalent focus. Every displayed total should be explainable from its contributors.

Every completed research purchase visibly changes Operations. Marketing Agent arrives active. Other new roles can appear at zero owned with a route toward the affected system. Hiring activates their output. A change to an existing capability can emphasize its affected routes and visibly alter traffic. The prototype stays on the tree after purchase so players can inspect the newly available branches. The final return behavior is open.

**Example.** When a Slop-Artist Agent is hired, show its contributions to both the engineer and the working marketer. Charge one hire price and one recurring upkeep per artist, even when both bonuses apply.

### Blips and feedback

The first pig coin teaches the sight and sound of success. Keep that coin recognizable even in a flood of transactions. A tiny manual delivery alongside all that machinery is part of the joke.

- For the first two sales, clicks fill the local bar directly. After the second sale, only arriving blips advance a bar. A manual click reacts locally and launches immediately. Its progress registers on arrival. Passive progress also needs a visible source.
- A modifier can sit inline. A blip grows smoothly through it and arrives on the original schedule. As an example, +2 leaves a marketer and +4 arrives after amplification. A modifier's exact contribution must be inspectable.
- More frequent work produces more frequent traffic. Stronger deliveries produce larger hits. Show regular positive work and negative upkeep amounts at their sources. Identify currency clearly so that clocks and sales progress cannot be mistaken for income.
- Larger gains deserve bigger visual emphasis. Preserve a stable readable header. Individual numbered blips, symbols, route thickness, grouping crowded traffic and launch/arrival labels are candidates for visual testing.
- Make changes perceptible even when the web is offscreen. Research can show incoming payments at the floating balance. Headless play uses the same arrival schedule.

## 5. Purchases and labor

**Decisions.** Marketing Agent includes the first unit. Buy additional units in Operations. Repeat purchases of the same type become increasingly expensive. Quantity, quality and acquiring a stronger generation are competing investments. Generations coexist, with distinct counts and output. Keep earlier investments active. The player cannot sell, fire, downgrade or undo purchases. Agents never purchase or expand on their own. Human consumption is an explicit recipe exception.

| Role | Effect |
|---|---|
| Engineering Agent | Produces build clocks from the start |
| Marketing Agent | Automates Marketing in visible beats alongside player clicks |
| Slop-Artist Agent | Modest hybrid support for engineering and marketing. Marketing support requires a purchased Marketing Agent |
| Meat engineer | Amplifies engineering output |
| Meat marketer | Amplifies automated sales work as blips pass through |
| Meat artist | Modest amplification of both agent specialties |
| Slop-machine | Physical robot capable of work in meatspace, including eventual replacement of human tasks |
| Infrastructure | Enables expansion. Dedicated servers precede industrial and political absurdity |

Software agents are pigs. Physical robots are slop-machines. Meat employees become available early. Place each immediately right of its corresponding agent in Research and Operations. Include Agent in software worker names to distinguish them from employees. Every human job should eventually be automatable. Human and artist stacking, any bonus to manual clicks, tier pricing curves and hard capacity constraints remain open.

**Content candidates.** Model parodies Cletus, Bistro and Mun. Candidate research includes prompt caching, data-driven architecture, agent harnesses, parallel tool use and Consulting Agents of Agentic Agency. Favor recognizable consequences for genuine engineering techniques. Consultants can improve independent work within a task. Spending authority stays with the player. The tree previews Reddit, TikTok and Prompt Engineering as optional research. Their production effects remain open.

## 6. Upkeep and recovery

**Decisions.** Operating agents consume tokens and employed humans draw visible wages. Insufficient tokens interrupt agent production. Show large flashing red OUT OF TOKENS on affected pigs. Automatically restart when affordable. The player needs a recoverable route back to production, including after reckless permanent purchases.

**Balance inspection.** Hovering over the token counter on either tab shows sales income and the upkeep of each owned agent type per minute. Show the net after scheduled upkeep and the next payment or recovery amount.

**Prototype for tuning.** Additional marketers cost 2, 4, 6 and so on. Combine their work with manual clicks. Each agent costs one token per minute and each meat employee costs two. The [worker catalog](internal/profile/workers.go) sets hire prices and additive support bonuses. Support affects builds and automated Marketing only. Compare gross sale proceeds over the last minute of play with the scheduled cost of the current team. A one-time purchase is excluded from that rate.

The first shared bill falls 60 seconds after sale two. A new hire joins the next bill even if hired just before it. When the balance cannot cover the full team, preserve progress, suspend both jobs and stop accumulating charges. Manual sales can pay the bill and restart everyone for a full minute. Until Word of Mouth exists, recovery requires manual Marketing. Builds finish before automated sales, then upkeep is due, then player input runs. These are test rules.

**Working rule to test.** Check affordability at the payment deadline. Honor paid work and deliver in-flight blips. Manual Marketing and any unlocked Word of Mouth sales remain available. Measure how long recovery lasts. Payment priority, partial funding, human behavior during a deficit and threshold for restart are open. Check whether the first upkeep deadline interrupts the opening engineer before the player understands the balance.

## 7. Research and discovery

**Interactive prototype.** The [catalog](internal/research/catalog.go) sets the provisional prices, prerequisites and layout. Hover or focus a medallion to see a tooltip with its effect and requirements. Select an affordable technology to expose the purchase button on its caption. Keep the bottom scrollbar. A successful purchase bursts into pig coins, followed by a popup describing the new role, speed increase or research progress. Reduced motion skips the burst.

The [prototype effects](internal/research/effects.go) activate the first marketer, add other unlocked worker types to Operations at zero owned and apply engineering speed bonuses as additive percentages of base speed. Some purchases advance research only. Hiring is active for the Marketing Agent, Slop-Artist Agent and three meat roles. Additional Engineering Agents, machines, offline earnings, population changes and the final conversion remain outside this pass. Developer reveal shows hidden nodes without changing the purchase rules.

The provisional political branch runs from Hostile Takeover through Bribe the Local Government, Bribe a Senator, Bribe the President and Stage a Coup. Silicon Mining and Drain a Lake lead to Datacenters, In Space! and then Dyson Sphere. The industrial and political branches converge on automation before the final customer.

**Decisions.** A horizontally scrolling prerequisite graph grows to the right. There are multiple legal investment orders. Most branches converge before the end. Research completion alone satisfies research dependencies. Ownership counts affect operational output and explicit purchase recipes.

**Experience goal.** Reach the ending with a nearly full research tree. Branches can converge while leaving entire optional chains untouched. Compare how much research the shortest legal route skips with typical playthroughs before setting a target percentage.

Engineering Agent starts complete. Marketing Agent is the first purchase and opens Slop-Artist Agent and Prompt Caching for slop-tokens alone. Meat Engineer and Meat Marketer open at the same time for both currencies. Meat Artist follows Slop-Artist Agent. Research adds these roles to Operations at zero owned. Hiring is a separate transaction. The full sequence is open.

Distant nodes and routes disappear into fog. Near locked nodes use silhouettes derived from their actual artwork. Keep names and effects hidden. As prerequisites complete, reveal the actual artwork gradually. The End becomes identifiable only after the penultimate research. Preserve surprise in achievement descriptions and other previews too.

**Proposal.** Show one generation of silhouettes beyond available research. Light connecting edges, restore color and sweep a highlight across a new option. Prototype a short sequence around half a second. Multiple-parent reveal boundaries, visible category rims and scrolling limits need specification.

## 8. Human value and collapse

**Decisions.** Humans progress through three economic roles. Specialists improve output. Scarce professions become bottlenecks for stronger agents. Finally human labor becomes a material consumed in advanced contraptions. Each purchase explicitly shows its human cost. A consumed worker leaves payroll and transfers all production bonuses permanently to the contraption. Preserve the bonus even when zero employees of that kind remain. Keep the transfer and eliminated wage visible.

**Example.** A machine absorbs two of five engineers. Three keep drawing wages. The other two contributions persist under the machine, exactly once. The machine's own cost is accounted for separately. Whether a later upgrade improves inherited bonuses needs a rule.

Preserve the effective benefit across its original scope. Two absorbed marketers who amplified every eligible marketing pig must still benefit all those pigs across generations, even if the machine itself produces build work. Before purchase, show the number consumed by profession, bonuses retained, wages eliminated, machine upkeep and net recurring change. Total costs can rise even as payroll falls.

The population display eventually shows eight billion possible consumers bleeding into a red region of meat slaves. Give the player a long, visible warning as consumers disappear while sales can still grow. The economic impact becomes noticeable when very few consumers remain. The collapse is quick. The player sees the consequences before deliberately authorizing the final conversion. Zero consumers means zero further sales. The closing message explicitly ties the destruction of demand to optimizing slop-tokens. Follow the ending with a studio recap linking the size of the catalog, lifetime earnings and research progress to the loss of the last customer. Reserve the recap for the ending.

**Candidates.** The first political recruit could be a willing participant, perhaps a senator whose purchase reveals the meter. Later, physical machines could force consumers into silicon mining. Clearing forests, draining a lake, and building orbital datacenters escalate the joke. The exact order, acquisition batches and population accounting are open. One proposal removes people from demand at hire, then transfers them between employed and consumed without a second subtraction. Reserve the final consumer conversion for the player's explicit action. Test a last Marketing click reporting zero reach and the familiar sound of coins falling silent.

## 9. Achievements and profiles

**Decisions.** At least 100 achievements. Their purpose is celebration, milestones and satire. All gameplay progression belongs to research and its purchases. Achievements grant zero gameplay benefits. Support multiple independent players on one installation. Preserve each player's progress, achievements and language preference.

**Proposals.** A short nonblocking medallion, sound and gold particle burst celebrates an achievement. Test simultaneous awards and spoiler concealment. Track cumulative earnings independently of current balance. Decide how local achievements relate to a shared Steam account and whether one profile can hold several studios.
