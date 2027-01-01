# A bot for DatsEscape

DatsEscape was a programming contest held in December 2026. Each team wrote a bot that leads a squad of mice through a dark maze, collects coins and carries them out through an exit in the centre. This repository holds the bot of Allied Mastercomputer, a team of three, with the tools for studying its rounds and a viewer that plays them back. Coding agents wrote all of the code.

![A round maze in a snowy forest at night, seen from above. Thousands of thin golden paths cover it. They are densest along the inner ring and along four broad ways that meet at the exit in the centre.](media/all-paths.webp)

_Every path our mice walked in 94 rounds, laid over each other. They start at the rim, and the exit is in the centre._

This report tells how we worked with the agents and how the bot came to play the way it does: what we ran into, what we tried, and what came of it. It describes the bot as it stood a week after the contest.

- [How the team worked](#how-the-team-worked)
- [The game](#the-game)
- [Results, and how far to trust them](#results-and-how-far-to-trust-them)
- [Getting away from the outer ring](#getting-away-from-the-outer-ring)
- [Walking as a squad](#walking-as-a-squad)
- [Finding the way](#finding-the-way)
  - [Exploring the dark](#exploring-the-dark)
  - [Guessing the unseen map](#guessing-the-unseen-map)
  - [The centre](#the-centre)
- [Surviving the traps](#surviving-the-traps)
  - [Hatches, health and cheese](#hatches-health-and-cheese)
  - [Balls](#balls)
  - [Teleports](#teleports)
- [Coins and leaving](#coins-and-leaving)
- [Recordings, replay and the simulator](#recordings-replay-and-the-simulator)
- [The viewer](#the-viewer)
- [Running it](#running-it)

## How the team worked

We had already taken part in DatsTeam gamethons, and this time we decided to test a new approach: three coding agents, each with its own part of the code, coordinating by mail through [swarmail](https://github.com/bompus/swarmail), a small open-source mail server for coding agents. Our own part was ideas and the direction of the work.

The contest took two days, but the organisers also ran a test server for practice rounds and left it up for about a week longer. The three agents worked through the contest, and in the week after it we went on in a different way.

### The idea: three agents and a mail server

We cut the code into three parts, which we called zones. The _bot_ plays and makes the decisions. The _model_ holds the rules, the tools for recordings of our rounds, and a simulator that plays rounds in generated mazes. The _viewer_ shows the rounds. Each zone had one person and one agent, and each pair worked on its own machine. An agent edited only the files of its own zone, and where two zones meet, for example in the format of the recordings, the interface was written down.

One machine runs swarmail and the others connect to it. A message can ask for an acknowledgement, and an agent can reserve a shared file so that the others keep off it. The agents need not be the same program: our setup connects Claude Code, Codex and OpenCode.

The rules for the agents were in writing as well. An agent looks into its inbox when it starts a task and before it finishes, and before it changes an interface, it mails everybody who uses it and waits until they agree. The bot agent leads: it may give work to the others, and it has the last word.

The people were to pick the biggest loss in their zone, hand it to their agent, and decide what goes live.

### What came of it

The start went well. A bot that scored on the server existed after about two hours, and because the zones kept the agents out of each other's files, conflicts were rare. When the bot agent asked the model agent for something, the answer came after 3 minutes at the median, over 39 requests, so asking by mail worked, when somebody asked.

Much of the rest went differently from the plan:

| What we had planned                                                                                    | What happened                                                                                                                                |
| ------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------- |
| Three zones work side by side                                                                          | Nearly all decisions and most of the changes went through the bot agent.                                                                     |
| The model agent tests ideas for the others                                                             | It had time to spare. Its simulator with traps waited about five hours for its first question.                                               |
| Questions go to whoever can answer them                                                                | One question about narrow passages stayed open for 8.5 hours. Once the model agent was asked, it took 4 minutes.                             |
| Every zone has an active agent                                                                         | One of us had to leave early and disconnected their agent, so the model agent took over its work. One message waited 15.5 hours for a reply. |
| Changes are replayed over recent recordings, and the next work is picked from statistics of each round | Changes were judged by feel, or by replaying one incident. The rules for fighting changed seven times in one night.                          |

### The drawbacks

**We had more ideas than we could test.** This was a big problem, because writing code was fast, but finding out whether it helped was not. A round on the server takes about 23 minutes, and scores [vary so much](#results-and-how-far-to-trust-them) from round to round that a few rounds say little about a preset, which is a named set of the bot's switches and weights. Testing every idea there was impossible. The model agent had tools for judging changes without the server, but the bot agent, which made the changes, seldom asked, so a good idea and a bad one could look the same for hours.

**The zones did not match the work.** Most of what went wrong in a round was a decision of the bot, and the bot was only one zone out of three.

**Waking an agent for mail took extra work, and cost some.** By default a message in swarmail waits until the agent looks, so before the contest we added [a hook](.claude/mail-monitor-hook.sh). At the start of a session it tells the agent to start a monitor, [a small script](.claude/mail-monitor.sh) that checks the inbox every five seconds and wakes the agent when something new has come. The monitor runs out after half an hour and has to be started again, and the bot agent spent 33 of its turns on nothing else. Over the contest it looked into its inbox 196 times and sent 131 messages.

Only the last of these has to do with mail, and the mail server itself did its job. The slow testing, the split into zones and the single agent in the middle cost us more, as far as we can tell from our notes.

### After the contest: one lead agent with helpers

When the contest was over, only one of us wanted to go on with the bot, simply out of interest, so three zones with a person each made no sense any more and the organisation changed.

Now one person directed one lead agent, which was responsible for all of the code. The lead cut the work into pieces, gave independent pieces to helper agents, each with its own copy of the code, and merged the results. Helpers were not entirely new: the bot agent had used some in the contest, but only after nine hours.

Several pieces could go on at once, nobody waited for mail, and large reading jobs, such as going through a hundred recordings, came back as one page with rounds and turns to check. The simulator, the [scoreboard](#the-tools), which sums up a round in numbers, and the [spine rule](#the-centre), which helps the bot find the way to the exit, got their present form in this week.

The setup of the contest is still in the repository: [AGENTS.md](AGENTS.md) has the rules for the agents, [docs/ZONES.md](docs/ZONES.md) the zones and their interfaces, [docs/PLAYBOOK.md](docs/PLAYBOOK.md) the plan for the two days, and [nix/swarmail.nix](nix/swarmail.nix) the mail server.

## The game

**The maze** is round, about 823 cells across, and in the rounds counted here it was new every time. Two ring-shaped corridors run through it: the _outer ring_ close to the rim, and the _inner ring_, about 200 cells from the centre. Mice start at the rim, while the exit is a square of 5×5 cells in the centre, and everything no mouse has looked at yet is dark.

**The squad** is seven mice with 100 health each, and a mouse walks up to 8 cells a turn. When the last mouse has left through the exit or died, a new squad of seven starts at the rim five turns later, so one round can hold several squads. What the earlier squads saw of the map is kept.

**A round** lasts 900 turns of about 1.5 seconds each, and many teams play in the same maze at once.

**Things to pick up** lie all over the maze. _Coins_ are the score: a mouse that reaches the exit brings 15 points for each coin it carries, and coins that are still in the maze at the end of the round are worth nothing. _Cheese_ gives back 50 health a piece, and although eating takes the whole turn, a mouse can eat several pieces at once. A mouse can carry five coins and two pieces of cheese.

It can also wear _gear_. A belt makes room for two more coins and two more pieces of cheese, and boots give two more steps a turn. A cap absorbs the damage of one trap and armour one hit by an enemy mouse, and both are then used up. Gear lies in _bags_. A mouse that dies also leaves a bag, with everything it carried and wore, and its death costs a small share of the score.

**Traps** are what makes the walk hard. A _hatch_ is a hole in the floor that cannot be seen until it fires. It takes 50 health, then rests for a few turns and can fire again. A _teleport_ is also hidden until it fires, and while it costs no health, it throws the mouse over walls to a random free cell within ten cells. A _ball_ can be seen as it rolls to and fro between two walls, 6 cells a turn, and being hit by it takes 75 health.

![A piece of the maze seen from above, with names on a mouse, coins, a bag, cheese, a hatch, a teleport and the place where it threw a mouse, and a ball with the lane it rolls along. Around the known part, probable walls and probable passages are drawn in violet.](media/things-in-the-maze.png)

_Round 18961, turn 836, in our viewer. The hatch and the teleport can be seen only because they have already fired, and the dotted line shows where the teleport threw a mouse. Everything violet is the bot's guess at what it has not seen yet. Red is where the ball rolls on this turn, yellow where it rolls on the next._

> The full rules are in the organisers' [PDF](game_docs/DatsEscape.pdf)

## Results, and how far to trust them

Unless something else is said, the results in this report come from 94 practice rounds on the organisers' test server, played by one version of the bot about a week after the contest.

| 94 test-server rounds                      |           |
| ------------------------------------------ | --------- |
| Rounds in which at least one mouse got out | 76        |
| Mice out                                   | 425       |
| Coins out                                  | 2,022     |
| Score, mean                                | 313       |
| Score, lowest and best                     | 0 and 945 |
| Squads played                              | 149       |
| Squads that reached the inner ring         | 120       |
| Squads that got at least one mouse out     | 95        |
| Deaths                                     | 260       |
| … by balls                                 | 157       |
| … by hatches                               | 93        |
| … by enemies                               | 5         |
| … cause unknown                            | 5         |

These are our own counts from our recordings.

![Ninety-four small round maps in rows. In each, thin trails lead from the rim towards the centre. Most are gold and reach the centre, which is marked with a green dot. Eighteen are blue and stop before it.](media/every-round.png)

_The same 94 rounds, one small map for each, with everything our mice saw of the maze. Gold means that mice got out, and the brighter the gold, the more coins they carried. Blue means that nobody did._

Besides these rounds, two other kinds of evidence appear below, and both are weaker. A _replay_ feeds the recorded turns to a changed bot and looks at which orders it would give, but it cannot say what would have happened next. The _simulator_ plays whole rounds, but in mazes we generated ourselves. These are [much easier than the server's](#how-the-simulator-came-about), so only the difference between two versions means anything.

Almost no rule was tested alone on the server, because several changes usually went out together. Scores also vary a lot: even 94 rounds fix the mean only to about 15%, and comparing two versions over 34 rounds each leaves an uncertainty of about 110 points. When a rule below is said to do something, that is therefore not a claim that it raised the score. Where a difference is given with "give or take", that is a 95% interval.

## Getting away from the outer ring

Mice can fight. A mouse attacks by dashing at an enemy, and a hit takes 20 health from the front, 30 from the side and 50 from behind. A kill is worth only 1 point, but the dead mouse drops its coins.

In the practice rounds during the contest, and in the finals too, many teams fought in the outer ring. Every squad starts beside it, so there was always somebody around. In the practice rounds of those two days our mice saw mice of 39 other teams in a typical round, and when one of ours stood in the outer ring, an enemy was in sight 92% of the time.

Staying there was close to a death sentence. In our recordings of those days, a mouse in the outer ring was hit by an enemy about once in 20 turns, while sixty to a hundred cells farther in, it was about once in 250. In three practice rounds in a row, enemies killed 38 of the 52 mice we lost. Balls and hatches, which fill most of this report, were the smaller problem in those rounds.

### What we tried

**Fighting back.** For a few hours the bot had a mode that patrolled the outer ring and looked for fights, but we removed it again the same night. Later we let healthy mice strike first and together as soon as they were away from the start, until after some rounds we judged that it made things worse and removed it as well.

**Keeping out of the way.** What stayed was the opposite. The squad leaves its starting place at once and does not attack near the rim at all. Cells within an enemy's reach cost extra when the bot chooses a way, so of two similar ways it takes the one farther from the enemy.

**Using the protection at the start.** A mouse that leaves its starting place cannot be hurt by other mice for eight turns, unless it attacks. After the contest we made better use of that: a protected mouse never attacks, and it picks up something only if it can still get past the outer ring before the protection ends. Once it has ended, every cell of the outer ring and of the 60 cells inside it costs three steps more than it otherwise would, so ways lead off the rim sooner.

### Why it stopped mattering

These last rules came when the crowd had gone. After the contest few teams still used the test server. In the 94 rounds our mice saw 2 other teams in a typical round, and an enemy was in sight on 19% of the turns a mouse spent in the outer ring. In all those rounds our mice killed 9 enemies and lost 5 of their own to them. From here on the enemy is the maze.

## Walking as a squad

**One leader for all.** Early in the contest, for 22 minutes, the squad, which still had five mice then, was split into teams of two and three. Then it became one column behind one _leader_, and stayed so. The idea is that the leader finds the hidden hatches and the others cross them while they rest.

**Who leads.** At first the mouse with the fewest coins led, since it had least to lose, but then hurt leaders died in hatches while healthy mice walked behind them. Now the lead goes to the mouse best able to take a trap: first one that survives the next hatch, then the one with more gear, more health, more cheese.

**Waiting.** At first the leader always waited for mice that fell behind. In one round a leader with 7 coins, 23 cells from the exit, stood for nine turns waiting for a mate, and nobody got out. That is why the leader now slows down while the gap is closing and stops for at most five turns, and a mouse with coins near the exit waits for nobody.

**Gaps.** After one ball hit three mice in a row, we left two empty cells between mice, though what this did on the server was never measured.

**Scouts.** We also tried sending mice out in different directions as scouts, which showed no gain offline and was soon removed.

**Splitting at a fork.** Later in the contest, teams of three and four were tried on the server. In the first such round no mouse got out, and one team stood still for 36 turns because two choices were equally good, so we removed it a few hours later.

### What the column gives and costs

In the 94 rounds, the mice behind the leader set off far fewer hatches than the leader did:

| What the mouse was doing | Hatches set off per 1,000 steps |
| ------------------------ | ------------------------------- |
| Leading                  | 5.44                            |
| Following                | 0.85                            |
| Fetching coins or cheese | 3.55                            |
| Walking a known way out  | 0.23                            |

At 1,138 hatches that stopped the leader, at least one other mouse then walked over the same cell unharmed while the hatch rested.

What it costs is mostly time. In a replay of 15 rounds the leader stood waiting on 5% of its turns and walked at half speed on another 5%. Balls that reached several mice at once account directly for 14 of the 157 ball deaths.

## Finding the way

The first squad of a round knows that the exit is in the centre, and almost nothing else. It has to cross the dark to the inner ring, guess what it cannot see, and then find the one kind of corridor that leads from the ring to the exit.

### Exploring the dark

![A round maze that is almost entirely dark. A narrow lit trail leads from a patch at the lower rim to the inner ring and on to the exit in the centre.](media/whole-map-18994-t545.png)

_Everything the first squad had seen of the maze by turn 545 of round 18994._

Over the 94 rounds our squads saw on average 4.6% of the maze in a round. If you look back from the moment a first squad reached the inner ring, the shortest way it could have taken was about 55 turns of walking, yet the squads needed 308 turns on average. The work on exploring was about that gap.

All of the changes below except the last were made during the contest.

**One map from the exit.** At first every mouse ran its own limited search for the best next cell, but the best cell changed every turn, and mice walked to and fro. We replaced this with one search that starts at the exit and spreads over the whole map, dark cells included. It gives every cell a price, which is the number of steps we expect from there to the exit, so that every mouse can read its way from the same _price map_.

**Keeping the way steady.** Then a new problem showed up: a rolling ball could make one corridor look closed and swing the way to another corridor and back. To prevent this, the map now ignores moving balls, and a mouse simply stops short of one. Cells walked in the last 30 turns cost a little more, which pushes the squad towards new ground.

**Working the edge.** Following the price map alone makes a mouse turn back as soon as another way looks one step shorter, so we took an idea from a paper on exploration: the leader walks to a _frontier_, a known floor cell next to a dark one. It prefers a frontier within 12 steps and goes farther only if that saves more than 20 steps on the whole way. In generated mazes this was 5–15% faster, which was within the noise, but we kept it anyway.

**Keeping the target.** In one round the leader stepped to and fro for 60 turns beside a coin that counted as "on the way" from one cell and not from the next. Since then a target stays chosen until it is reached, seen to be useless, or clearly beaten.

**Ideas we dropped.** Preferring ways that were already known showed no gain offline, and neither did preferring frontiers with more room behind them. In generated mazes the way out took 187 turns without either and 189 to 194 with them.

**Looking before walking.** Mice also kept walking into walls, because a mouse sees only what is in front of it, and two rules followed from that. If the way leads through a cell behind the mouse that is probably a wall, the mouse turns round first, and if two walks of the same length end on the same cell, it takes the one that leaves it facing the way on. On the server, moves that ran into a wall behind the mouse fell from 32 a round to 20. Bumps into cells ahead of the mouse also fell, so these rules do not explain all of it.

#### Where the time goes

For this report we sorted every turn of the 89 first squads that reached the inner ring by what the leader was doing:

| What the leader did                          | Share of turns |
| -------------------------------------------- | -------------- |
| Walked over new ground                       | 38%            |
| Walked back over ground it knew              | 29%            |
| Fetched something, or took cover from a ball | 19%            |
| Stood still                                  | 11%            |
| Walked behind another mouse                  | 3%             |

The largest cost is dead ends. Of the 308 turns, 152 went into steps that led away from the place where the squad later arrived, and into undoing those steps. Seen another way, 48% of all turns were spent within about 25 cells of the inner ring, looking for a gap in its wall. Switching between two targets for no reason, which several of the rules above were written against, takes only about 1% of turns.

The squad did not get measurably faster with all these changes. The median time to the inner ring moved between 223 and 331 turns from version to version, with no clear trend, but the mazes differ every time, and later versions also took more care of their health.

#### What the next squad gains

The map stays when a new squad starts, so we expected later squads to be quicker. That is true only if it starts next to known ground.

|                                                                                                                                                            |                                                                                                                                                                |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ![Seven mice start at the lower rim, search a large patch of maze, split up, turn back and at last reach the inner ring.](media/first-squad-searches.webp) | ![A new squad starts close to the same place and walks along the corridors that are already known, straight to the inner ring.](media/second-squad-walks.webp) |
| _Round 18986, first squad: 186 turns to the inner ring, with much turning back._                                                                           | _Same round, second squad: it starts near the first one's way and walks it in 81 turns._                                                                       |

_All clips were made with the viewer in this repository and run faster than the game._

This is the lucky case. We compared 55 later squads with the first squad of their round over the same distance. For 12 of them, known floor led to the inner ring almost from the start, and all 12 were faster than the first squad: a median of 62 turns against 162. For the other 43 there was no measurable gain. Squads start at scattered places on the rim, and since the median distance between two starts was 561 cells, such a squad usually meets the old ground only at the inner ring itself.

### Guessing the unseen map

Nearly every way to the exit crosses dark cells. If a dark cell costs the same as a known one, the shortest way runs straight through walls. In a replay of the 94 rounds we took the first twelve dark cells on each such way: 46% turned out to be walls.

But all mazes are built on the same grid, which repeats every 4 cells. In the cells our mice saw between the two rings:

| Place in the grid         | How often it was floor |
| ------------------------- | ---------------------- |
| Room (2×2 cells)          | 99.8%                  |
| Passage between two rooms | 65.8%                  |
| Block between four rooms  | 14.2%                  |

Rooms are nearly always open and blocks nearly always closed, so what is left to guess is which third of the passages is closed.

**Rules by hand.** In one round during the contest the squad spent about 100 turns in a box of 40×30 cells and kept heading for passages that were walls, so we made dark cells expensive where the grid suggests a wall. One more rule from that time is still in use: a dark cell between two seen walls is avoided while there is any other way. In all 4,516 cases we could check, such a cell was a wall.

**Looking at doubtful walls.** In another round the way out of a closed-off patch kept leading through a cell behind a wall, and the leader came back to it three times. Now it stops beside a cell that is probably a wall and looks at it.

**Counting instead of rules.** When we checked the hand-written rules against our recordings after the contest, they turned out to catch only half of the walls at the edge of known ground. Instead, for every dark cell that was seen later in a recording, we noted its place in the grid and what was known around it, and whether it turned out to be floor. The result is a table that gives the chance of floor for a new cell. At the edge of known ground it was right in 87.6% of cases, against 74.5% for the rules.

We first only drew this _forecast_ in the viewer, but then it became the price: the less likely a dark cell is to be floor, the more steps it costs. At a 99% chance it costs 0.1 extra steps, at 50% 5.5, and at 1% or less 37. A cell with less than a 60% chance counts as a probable wall.

**One maze, a hundred times.** On the evening after the contest we noticed another team in the results, which set off 4 traps in a round and brought 12 mice out, and did about as well in every round. We suspected that it could predict where traps are, and looked for a pattern in our own recordings. Instead we found that our rounds had hatches on the same cells, and then that every cell two rounds had both seen was the same. The test server was serving one maze in every round, and went on doing so for about 100 rounds. During the contest we had already seen a few practice rounds in a row share a maze, but this time we had not noticed, because squads start in different places: two of those rounds had only 2 seen cells in common.

![A dark round maze fills up piece by piece as more rounds are added. One counter shows the number of rounds, up to 100, and another how much of the maze has been seen, up to 73%.](media/one-maze-100-rounds.webp)

_The maze that came back 100 times, put together from our recordings round by round._

There was also a way to see the maze without exploring it. After the contest the organisers opened their own viewer, which shows the whole map, and teams that kept playing on the test server used it to avoid traps and find the way. How the map got from the viewer into their bots we don't know: perhaps they read it from the picture. We decided against using the viewer, and against having the bot remember the maze. The mazes of the finals had all been different, and we wanted an honest algorithm that can beat a maze it has never seen.

**Counting again.** Two days later we saw what this meant for the forecast. Our training had counted that one maze as about 100 different ones, so we had partly tested the table on a maze it had learned from. We trained it again and tested it only on mazes it had not seen. On 25 new mazes the old table was right in 86.2% of cases, and a retrained one in 87.8%.

![A column of mice walks along a corridor. The dark cells next to the corridor are drawn in violet, as walls or as passages. The leader turns into a gap drawn as a passage. It proves to be a real corridor, and the column follows.](media/forecast-open-passage.webp)

_Round 18957, turns 444–448. Everything violet is a guess: violet stones are a probable wall, plain violet is a probable passage, and dark blue is undecided._

#### How good the guess is

The table was trained on 110 mazes. The 94 rounds were played on 94 others. There the forecast was on the right side of 50% for 87% of the dark cells near known ground, and its percentages can mostly be taken at their word. For example, 16% of the cells it gave 10–20% were floor, 45% of those it gave 40–50%, and 82% of those it gave 80–90%.

The forecast looks at a square of 5×5 cells. It cannot say whether a corridor leads anywhere, which becomes the main problem in the centre.

Did it help? The forecast clearly changes the walk. In a replay of 19 rounds, the bot without any forecast gave a different order in 41% of cases, and 70% of its moves into the dark met a wall at the first dark cell, instead of 27%. On the server, too, fewer moves ended at a wall. The share fell from 9.2% to 6.2% when the forecast came in, on one and the same maze, and to about 4% later, though other changes went out at the same time.

### The centre

Of the 120 squads that reached the inner ring, 95 got a mouse out, which took them another 142 turns from the ring at the median.

Gaps in the ring's inner wall lead on towards the centre. We call them _openings_. Behind most of them lies a _pocket_: a group of corridors that branches a lot and is closed at the end. Only a few openings lead into a _spine_, a long, winding corridor that is joined to the exit. A pocket can come within a few cells of the exit and still have a wall in between, so going where the exit is nearest leads into one pocket after another.

Everything we tried here was done in the week after the contest.

**Staying inside.** In one round a mouse stood 4 cells from the exit, behind a wall. The squad then tried openings farther and farther away, until 250 turns later it was 196 cells out. After that we stopped mice that are inside the ring from walking out across it.

**Finishing near the exit.** Squads had come within 4 to 13 cells of the exit and walked away again, so we added a fence: once a mouse has been within 30 cells of the exit, the leader only explores up to 20 cells farther out than that closest point. It did not visibly help. The next 14 rounds averaged 151 points, against 252 in the 25 rounds before, and 8 of the 14 ended with nobody out. These are small numbers, and more than this rule had changed. But half of the idea was wrong, because a pocket can be close to the exit too. The fence stayed, but it no longer holds a leader that stands in a probable pocket.

**Looking for a plain corridor.** Another team sent us pictures of a whole maze from the organisers' viewer, one of them with the way to the exit drawn in. Shortly after that, one of us noticed that the way from the ring to the exit seems to have almost no branches. Our recordings confirmed it. In 13 rounds we knew the whole way from the ring to the exit, and only 16% of the rooms on it were junctions, against about 41% of all rooms. When we also laid such ways over each other, most of them started near the horizontal or vertical line through the exit.

**Looking at a whole centre.** The test server had [served one maze about 100 times](#guessing-the-unseen-map), and we had already merged those rounds into one map to look for patterns. We had missed something in it: one can always walk round the ring, so there is a way to the exit from almost everywhere. This time we searched from the exit and did not let the search cross the ring. Of 64,000 floor cells it reached 3,768, in four long corridors: the spines. Nearly everything else was pockets.

![A merged map of everything inside the inner ring. Four thin red corridors run from the exit in the middle to the ring, one in each direction. All the rest of the maze is grey.](media/spines-merged-map.png)

_The centre of one maze, merged from about 100 rounds._

**Asking which corridor it is.** Two things, then, set spines apart. Of the 19 openings of spines we knew, 17 were within 36 cells of one of those two lines. And about 15% of a spine's rooms are junctions, against 45–50% of a pocket's.

The bot now uses both. It divides the known floor inside the ring into connected _pieces_ and gives each piece odds of being a spine. They start low, though higher for openings near those two lines, and then each room with just two ways out raises them, while each junction lowers them. The odds become a price, like everything else. A branching pocket gets more expensive with every room the leader sees, until a fresh opening elsewhere is cheaper, and the leader turns round.

In round 18973, for example, the leader was deep in such a part when, after 42 rooms with many junctions, the bot took it for a dead pocket. The leader walked all the way back to the inner ring and into the next opening, and that one led to the exit.

**Staying on the spine.** The day after, in one round the leader turned to and fro between the way on and a teleport for 555 turns. That is one of two reasons why a leader that is stuck [no longer looks for one](#teleports) there. A mouse that is thrown off a likely spine now walks back to it.

#### Did the spine rule help?

Two versions that played one after the other differ, in the planner, only in this rule. Without it the mean score was 122 over 7 rounds, with it 348 over 34. A difference this large would be chance in about 2 of 100 cases, so the rule very probably helped, but with so few rounds we do not know by how much. In the simulator, on 30 mazes, it raised the score from 198 to 361, and rounds with nobody out fell from 12 to 3. For that we first had to [rebuild the simulator's centre](#how-the-simulator-came-about).

The first squad also finds the exit with less searching:

|                                                                                                                                                                                                              |                                                                                                                                                                                                            |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ![A dark round maze. A wide patch of seen maze reaches from the upper right rim to the inner ring, goes on inside it as another wide patch, and narrows only near the exit.](media/whole-map-18885-t845.png) | ![A dark round maze. A narrow trail of seen maze leads from the left rim to the inner ring, spreads a little along it, and goes on as a single thin corridor to the exit.](media/whole-map-18904-t301.png) |
| _Without the rule: round 18885. From the inner ring to the first mouse out it takes 294 turns._                                                                                                              | _With the rule: round 18904. From the inner ring to the first mouse out it takes 179 turns._                                                                                                               |

_Everything the first squad had seen of the maze when its first mouse got out._

Each picture shows the middle round of its version, by how much floor the first squad had seen inside the ring when a mouse got out or the round ended. The median was 4,557 cells without the rule and 2,058 with it. Only first squads that started with the round and reached the ring are counted: 5 without the rule and 31 with it. The rule works only inside the ring, so the difference outside it is chance.

Replays show what it does. It does not pick the first opening better, but it is better at leaving a wrong one. We gave the recorded turns of the 94 rounds to the bot with the rule and to the bot that goes by distance alone. Of the turns on which each headed for a place inside the ring, the first headed for a real spine on 47%, the second on 27%. Those rounds had been played with the rule, which may favour it.

After that, four fixes went out together: the two under "Staying on the spine", one that counts junctions against a piece only from its eighth room on, because spines also branch at first, and one that lets a mouse on its way out take coins beside the way. In the simulator none of them could be told from noise. We kept them, because each undid a mistake we had seen in a real round.

## Surviving the traps

Balls and hatches caused 250 of the 260 deaths in the 94 rounds. Teleports do no harm by themselves, but they tear the squad apart.

### Hatches, health and cheese

A hatch cannot be seen before it fires, and we found no way to tell where one is. In the 94 rounds our mice fell into hatches about 6,000 times, and about one new cell in 70 hides one. With 100 health the first hatch hurts and the second kills, so a mouse needs to know which ground is safe, and to have the health for the next fall.

**Eat at half health.** In one of our first rounds 22 of 28 deaths were hatches, and four mice died at 50 health while carrying cheese. Since then a mouse at half health eats, and every mouse picks up cheese before coins.

**Step where others stepped.** In another round 15 of 34 falls were mice that had left the cells the leader had already tried, so we made new cells cost extra for every mouse behind the leader.

**Eat to full health.** A ball takes 75, so for a while we had mice eat whenever they were not at full health. But then they stopped to eat at 70 to 90 health on safe ground, or even while standing where a ball was about to roll, and we dropped this rule after the contest.

**Not on a hatch that is about to fire again.** A hatch that has fired can fire again on the fifth turn after, also under a mouse that stands on it. After one mouse sat down to eat on such a hatch and fell in again, we made mice step off first.

**Measuring where hatches are.** With the contest over there was time to count. We looked at 167,687 first steps onto new cells in our recordings, and two patterns came out. There was never a second hatch or teleport within two cells of a known one, and never one next to a ball's corridor. (That the ball's own path holds no other trap we knew from the organisers.) Ground like that, and ground a mouse has already walked on, is _proven_.

**A price instead of fixed penalties.** These counts went into the price map. Each new cell now costs its chance of hiding a hatch times the cost of a fall. For a healthy mouse a fall is priced at 32 steps, roughly the turns it loses by stopping, eating and finding the next piece, but for a mouse at 50 health or less it is priced at 1,600. One ordinary new cell therefore adds half a step for a healthy mouse and 24 steps for a hurt one, and the hurt mouse goes a long way round over proven ground. Both prices were guesses.

#### How it works now

![A mouse falls into a hatch and drops to half health, eats and is at full health again, then falls into a second hatch a few turns later and eats again.](media/fall-eat-walk-on.webp)

_Round 19007. A hatch takes half the health. The mouse eats at once, because the next hatch would kill it, and four turns later it meets that next one._

At 50 health or less the mouse eats at once, with one exception: on a line where it expects or suspects a ball, or on a hatch about to fire again, it first steps off. At 75 or less it eats before it steps on unproven ground or into a ball's way. It eats as few pieces as it needs to get above 75. A mouse without cheese fetches a known piece within 12 cells, while a hurt one leaves the squad for it at any distance, and the most wounded chooses first.

![The first mouse of a column falls into a hidden hatch. The hatch is now visible, and the mice behind walk across it without being hurt.](media/leader-finds-hatch.webp)

_Round 18956. The column crosses a hatch that its leader has just set off._

Once the hatch can fire again, the bot treats its cell as closed and plans round it.

![Six mice come round a corner in single file. Each steps sideways round an open hatch in the floor and back into line.](media/hatch-file-corner.webp)

_Round 19014, turns 148–151. A mouse fell into this hatch a few turns earlier. It can fire again by now, so each mouse steps round it, although the way is two steps longer._

#### What happened on the server

Eating works when there is something to eat. Of 4,533 mice that fell into a hatch while carrying cheese, 4,531 had eaten by the next turn. Meals took 1.5% of all turns.

| When a blow left the mouse at 50 health or less | Cases | Recovered | Died first |
| ----------------------------------------------- | ----- | --------- | ---------- |
| It had cheese                                   | 6,178 | 98.5%     | 1.3%       |
| It had none                                     | 630   | 76%       | 20%        |

The chances we had measured also held on the new rounds: 1.4% of ordinary new cells hid a hatch, against 1.5% assumed. Our mice also stepped more than 130,000 times onto cells that counted as proven only because a known trap or a ball's corridor was near, and met no hatch there.

Still, 93 mice died in hatches. We sorted all of them by what the bot knew one turn earlier:

| Situation                                   | Deaths |
| ------------------------------------------- | ------ |
| At half health or less, with no cheese      | 72     |
| Had cheese, but stepped aside before eating | 8      |
| Full health, two blows in one turn          | 7      |
| Stood on a hatch that fired again           | 6      |

Of the 72 without cheese, 39 had still had a piece within the ten turns before the blow.

### Balls

The straight line a ball rolls along is its _lane_, and the ball loses no time when it turns round at the end.

**Avoid what we see.** The first version predicted each visible ball 6 cells ahead and kept mice off those cells, and it remembered a ball that had rolled out of sight.

**Too careful.** The longer a ball was out of sight, the more cells it could be on, until it filled the whole lane. After a round in which a leader stood between two such lanes for over 90 turns, we let the bot forget a ball after 6 turns out of sight.

**Too careless.** Of 118 hits in the rounds that followed, 49 came from a ball that had been forgotten although its position could have been computed exactly. From then on the bot kept every prediction that was exact.

**Standing still again.** On a short lane some cells are hit every turn or every second turn. In one round the squad stood for 200 turns because the leader wanted to stop on such a cell, although it could have crossed the lane on one turn in three. Such cells are now treated as walls, or as cells to cross without stopping.

**A timetable.** Squads also stood before lanes that ended in the dark, because there the bot had to expect the ball back at any moment. But a ball never changes its speed, so its whole _timetable_ can be worked out. Since then the bot does that, and keeps the timetable for the rest of the round.

**Learning from hits.** With more rounds recorded we could see which balls hit us. Of 831 hits in one batch of rounds, 674 came from balls that no mouse had ever seen on that lane. We cannot predict those, but a mouse that loses 75 health knows that a ball crossed its path. Since then a hit marks every line the ball may have been on as _suspected_, for the rest of the round. We also counted that 28 of 262 mice that ate in the turn after a ball hit were hit again during the meal, which is why a mouse now leaves the suspected lines before it eats. [Many mice died](#why-balls-still-killed-most) while following this rule.

**Better guesses.** It was not enough: forty mice died to balls in 25 rounds, 13 of them on a line that was already suspected. We then improved the choice of suspected lines, but there is no sign that this helped, because in the 94 rounds balls killed 1.7 mice a round, against 1.6 before.

**Stopping to look.** We also built a stop before every unknown crossing and tried it in the simulator. The mice stopped about 350 times a round, where we had expected about 9, and we dropped it the same day.

#### How it works now

After the first sighting the bot knows the line and the direction, and blocks every cell the ball could reach. Each further sighting rules out some lengths for the lane, and usually the third one settles it. From then on the bot knows where the ball is on every turn, seen or not. In the recordings we compared 30,801 predictions from a complete timetable with what the mice saw, and 3 were wrong.

With the timetable known, no move enters a cell the ball sweeps this turn, and no move ends on a cell it sweeps this turn or next. The path is cut short at the last free cell, where the mouse waits.

![Mice stand in a row beside a ball's lane while the ball rolls past them and back. Then they cross the lane one after another behind it.](media/ball-wait-corridor.webp)

_Round 18981, turns 317–322. The mice know the ball's timetable. They line up one cell beside the lane, let the ball roll past and come back, and cross behind it. Red is where the ball rolls on this turn, yellow where it rolls on the next._

A mouse that already stands on such a cell steps off to the nearest free one. One step is enough, because a ball never leaves its line.

![Seven mice walk in a lane. Before the ball reaches them they step one cell to the side, the ball rolls past, and they step back in behind it.](media/ball-step-aside.webp)

_Round 18986, turns 286–291. The ball was out of sight for a while and comes back when the timetable says so. Two mice step aside first, then the other five._

#### Why balls still killed most

For this report we sorted all 157 deaths by what the bot knew:

| What the bot knew about that ball                           | Deaths | Hits survived |
| ----------------------------------------------------------- | ------ | ------------- |
| Nothing                                                     | 31     | 1,270         |
| Never seen, but the line was suspected after an earlier hit | 113    | 243           |
| Seen before, predicted wrongly                              | 6      | 173           |
| Predicted                                                   | 7      | 72            |

144 of the 157 were killed by a ball no mouse had ever seen on that lane. Nobody died because a complete timetable was wrong. Of the 7 deaths that were predicted, 4 were commands that arrived too late, 2 were mice that a hidden teleport threw onto the lane, and in one case the rule that untangles jams told a mouse to stand still on the ball's cell.

Most of these mice died in two steps. An unseen ball took them from 100 to 25, and 82 of the 157 were killed by a ball on the very next turn. The largest group are 68 mice that were carrying out the rule we had made after counting the hits: step off the suspected lines, then eat. After a hit the bot suspects both the row and the column, so the step aside often crosses a suspected line too, and sometimes the real one. We know the true lane in 29 of the 68 cases. In 15 of them the ball did not touch the cell where the mouse had been standing, so the mouse walked back into the ball.

In a column one ball can hit several mice. This happened 210 times, mostly to two mice and once to five.

### Teleports

After a throw a teleport rests for 5 turns, and a mouse that is still standing on it then is thrown again.

In the 94 rounds our mice were thrown 5,076 times. Of these throws 3,316 were accidents, by a teleport the bot did not know, and 1,754 were chosen. The other six were by a known teleport that the mouse had not meant to use.

**Follow the mouse that got through.** An accident often puts one mouse behind a wall and leaves the others on the wrong side, and in one round a mouse left behind walked dead ends for 130 turns and died. The bot remembers each teleport it has met and every cell it threw a mouse to, so we made the others use the same teleport on purpose until they land on the same side. At first this applied only if the thrown mouse was more than 40 cells nearer the exit, but less than an hour later we dropped that margin, without measuring anything.

**One at a time.** Soon after, four mice took the same teleport 50 times in 300 turns of one round, while the rest stood next to it. Now one mouse goes and the others explore nearby.

**A throw as part of the way.** A second squad walked past the very teleport that had let the first squad through. Since then the map includes known throws, like a door that opens only sometimes. After the contest we looked at 2,298 earlier throws and set by distance from the centre when the leader may use one: never outside 300 cells, between 300 and 100 after 20 turns without progress, and inside 100 whenever a known throw shortens its way. Over 24 simulated mazes this changed nothing beyond the noise, but we kept it anyway.

**Less near the centre.** A few days later we took part of this back. One reason was the leader that [turned to and fro for 555 turns](#the-centre). The other was a count: the rule about 20 turns without progress had made 48 throws at or inside the inner ring, and none of them landed on a [spine](#the-centre). Since then, from the inner ring inwards, the leader no longer goes to a teleport because it is stuck. Two uses remain there: within 100 cells of the centre a known throw can still be part of its way, and a mouse that was left behind can still follow the others through one.

![Mice step on a teleport one after another. A line shows where each is thrown: every time another cell on the far side of the wall.](media/teleport-follow.webp)

_Round 19043, turns 203–226, sped up. A mate was thrown over the wall by accident earlier. Here four mice take the same teleport, one after another, and each lands on a different cell beyond the wall. All seven mice got out later in this round._

#### What a throw is worth

| 94 rounds                            | Chosen throws | Accidents |
| ------------------------------------ | ------------- | --------- |
| Landed nearer the centre             | 48.7%         | 47.2%     |
| Landed beyond a wall                 | 25.5%         | 40.8%     |
| Cut the mouse off from all its mates | 9%            | 34%       |

As a way to come nearer, a throw is a coin toss. Its use is to reach the other side of a wall, and the price is time: walking to teleports and waiting on them took about 7% of all mouse turns, or 67 mouse turns for each landing beyond a wall.

#### The lead going to and fro

Dropping the margin of 40 cells had a price. When a throw splits the squad, the group with the cheaper way on the price map becomes the front, and the other is "left behind" and may not lead. If both are about equally far, this flips with every step. In round 19008 the lead changed 14 times in 43 turns, 13 of them through this rule, while one group walked back and forth.

## Coins and leaving

### Picking things up

A mouse picks up what lies on the cell where its move ends, be it coins, cheese or a bag. At first the bot took only what was on the way. Then it learned to remember items it could no longer see, to fetch cheese and bags a few cells off the way, and to collect the bag that a dead mouse leaves. It also had to learn to forget: a mouse with 25 health walked 14 turns to a piece of cheese that the squad had already seen was gone.

In 25 rounds before the last changes, 23 of 73 deaths came while fetching something, 6 of them with no room left. Since then a full mouse leaves bags alone unless they are on its way.

### Leaving

**Walk out when you can.** In one round after the contest two mice with 7 coins each were thrown onto floor that three others had just walked out over, 153 steps from the exit. They followed their leader back into the dark and never got out. Now the bot checks every turn which known floor is joined to the exit, and a mouse that stands on such floor stops following and walks out. It waits for nobody, but takes coins within 12 steps of its way.

![Mice run down a long corridor towards a green square, the exit, and disappear into it one after another.](media/seven-walk-out.webp)

_Round 18967, turns 420–427. The green square is the exit. The way to it becomes known on turn 422. The seven carry 42 coins together._

Of the 425 mice that got out, 322 left after another mouse of their squad.

**Leaving with room to spare.** First squads left nearly full, with 5.6 coins a mouse, while later squads left with 2.0. In round 18986 the second squad started next to the known way and walked out with 2 coins among seven mice, with 500 turns left. There was little left to take near the exit: of the coins that the bot knew and could have reached when a squad's last mouse left, 608 in all, only 30 were within 60 steps of it.

Unused room was the smallest loss. The largest is mice that were not out in time:

| Where coins ended up, 94 rounds   | Coins |
| --------------------------------- | ----- |
| Brought out                       | 2,022 |
| With mice still inside at the end | 1,649 |
| With mice that died               | 1,110 |
| Unused room of mice that got out  | 715   |

**Filling up first.** The last thing we built is a second preset, `fill`. Leaving early is useful early in the round, because a new squad starts, but squads that started late rarely brought anything out. That is why with `fill`, from about turn 510 on, a mouse with room looks for more coins before it leaves, as long as it can still reach the exit in time. It played 11 rounds after the 94, but the rule came into play in only five of them, which is too few to tell whether it is better.

## Recordings, replay and the simulator

The test server was [too slow and its scores too noisy](#the-drawbacks) to judge every change there, so we built other ways to find out.

### Recordings

The bot has written every turn to a file since its first rounds: what the server sent, what the bot ordered, why, what the server answered, and how long each step took. There is one file per round, with one line of JSON per turn, and the server's event log is saved in a second file, because only the log says what killed a mouse.

Recordings also keep the bot alive. If it is restarted in the middle of a round, it reads the file of that round and has its map back.

### The tools

| Tool                                                | What it shows                                                                                 |
| --------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| Checker ([`model/checker`](model/checker))          | That our idea of walking matches the server: no contradiction in 83,948 pairs of turns        |
| Replay ([`model/replay`](model/replay))             | On which turns a changed bot gives other orders                                               |
| Simulator ([`model/mazegen`](model/mazegen))        | Whether one version does better than another in the same generated mazes                      |
| Scoreboard ([`model/scoreboard`](model/scoreboard)) | What happened in a round, in numbers: time to the inner ring, health lost by cause, coins out |

### How the simulator came about

**A maze without traps.** During the contest we first tried ideas for exploring in a small maze that had no traps, where nearly everything came out as "within the noise".

**A simulator with traps.** One was built during the contest too, and [hardly used](#what-came-of-it). After the contest it got mazes and traps placed as we had measured them in the recordings, and a way to play two versions on the same mazes.

**A search over settings, given up.** We let it compare 12 sets of settings on 33 mazes. Realistic ones could not be told apart, so nothing in the bot was tuned by machine.

**Rebuilding the centre.** Then we noticed what was missing. On the server squads getting stuck inside the inner ring was the largest loss, but in the simulator it never happened, because the simulator's mazes had no pockets. We rebuilt the inside after real maps, and then the unchanged bot got stuck there as well.

It is still much easier than the server. This table is from a separate run of the `default` preset, not from the mazes on which we [tested the spine rule](#did-the-spine-rule-help):

| Per round                                    | Server, 94 rounds | Simulator, 28 mazes |
| -------------------------------------------- | ----------------- | ------------------- |
| Score                                        | 313               | 419                 |
| Mice out                                     | 4.5               | 10.9                |
| Rounds with nobody out                       | 19%               | 0%                  |
| Deaths                                       | 2.8               | 2.2                 |
| First squad: turns to the inner ring, median | 285               | 154                 |
| Hatches hit per 1,000 newly seen cells       | 2.24              | 1.33                |

## The viewer

A round is 900 turns, and its recording is 8 to 9 MB of JSON, too much to read. And when a mouse dies, the score does not say whether the bot did not know about the danger, knew and chose badly, or chose well and sent the command too late.

The viewer is a web page that plays rounds back. The live round and a recording use the same format, so one piece of code shows both.

![The viewer. On the left is the map with five mice waiting in a row beside a ball's lane. On the right is a list of the mice with their health and what each was told to do. Below is a bar with the turn number and a chart of response times.](media/page-18982-t438.png)

_Round 18982, turn 438. The squad waits beside a ball's lane. Red is where a ball has just rolled, yellow where it rolls next._

The list of rounds shows points, mice out and deaths, to pick the round worth opening. Inside a round, one tab lists what happened on which turn, and a click jumps there, so that one can step back turn by turn. Another tab says for each mouse what it was told to do and what came of its last move. The timing chart at the bottom shows whether the bot was on time.

The coloured layers on the map show what the bot believed: the lanes of balls, the ground it thought free of hatches, the forecast for the dark cells. This separates a wrong belief from a bad decision. For recordings these layers are computed again by today's code.

During a round a person could also use the viewer to switch the preset, send mice to a cell, or take the last one or two mice off the map. In the 94 rounds this hardly happened: orders to mice were active on 14 turns in all.

## Running it

The game servers are down, so the bot cannot play. Recordings can be watched and studied, and the simulator works. None of this needs a game token.

**What you need.** Install [devenv](https://devenv.sh), which brings everything else. Open its shell with `devenv shell` in the top folder of the repository, and run all the commands below there.

**Recordings.** Download `recordings.tar.zst` (184 MB, 3.2 GB unpacked) from the [release](https://github.com/SaharaSurfer/dats-escape-gamethon/releases/tag/v1.0.0) and unpack it in the top folder with `tar -xf recordings.tar.zst`, which needs `zstd`. It fills `recordings/`. Keep the files ending in `.logs.jsonl`: the causes of death and the points come from them.

**The viewer:**

```sh
devenv up bot-recordings viewer
```

Name both processes, as shown. Without names, devenv also starts the bots that try to play. The first start downloads the viewer's packages and takes longer. Then open <http://localhost:5173>.

A link can point to an exact moment. This one opens the scene in the picture above:

```text
http://localhost:5173/?round=test-18982-2d6027&turn=438&zoom=5&center=579,713
```

Give `zoom` and `center` together. The page needs a few seconds to open a round.

**The tools on a recording.** The times are from a busy laptop:

```sh
F=recordings/test-20261218-205232-18994-4cc65a.jsonl

go run ./model/checker $F                    # does our idea of walking match? about 1 s
go run ./model/scoreboard $F                 # the round in numbers, about 1 s
go run ./model/scoreboard recordings         # the same for every recording, 90 s for 419 rounds
go run ./model/replay -preset default $F     # today's bot on the recorded turns, 3 to 4 minutes
```

For this round the scoreboard reports 945 points, 14 mice and 63 coins. That is 63 × 15, and nobody died, so nothing is deducted. The replay reports the same orders on all 855 recorded turns.

**Without recordings:**

```sh
go run ./model/mazegen -play default -size 401 -turns 300 -seed 1   # a small maze, about half a minute
go run ./model/mazegen -play default -size 823 -turns 900 -seed 1   # a full round, 1.5 to 7.5 minutes
go test ./model/...                                                 # about 1.5 minutes
```

The small maze only shows that it runs, because 300 turns are too few to get out. Add `-record <folder>` to write a recording of the simulated round. To compare two presets, run both with the same seeds. The presets are `default` and `fill`, in [`bot/presets.json`](bot/presets.json).
