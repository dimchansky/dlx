# Which Elite Dangerous blueprints should you pin?

**17 pins cover 81 of 116 requests across 15 ships.** One frame shift drive (FSD) pin serves eleven ships.
The harder choice is The Dweller's only slot. Should he pin Charge Enhanced for six ships or Engine Focused for three, including the Anaconda *Quaternion*?

These are results from the [bundled fleet](testdata/fleet.jsonl) recorded through **26 May 2024**.
The commander had access to 19 of the 25 ship engineers. Each engineer can pin one blueprint for use at a Remote Workshop.

![Quaternion gets 7 of 14 blueprints under the fleet plan and 12 under its own plan. ROCINANTE gets 11 of 18 or 12 of 18. Four Colonia unlocks and training bring fleet coverage to 91 of 116.](fleet-coverage.svg)

| What the planner covers | Recorded ranks | After the necessary unlocks and training |
|---|---:|---:|
| Different blueprints across the fleet | **17 / 39** | **21 / 39** |
| Ship and blueprint pairs across the fleet | **81 / 116** | **91 / 116** |
| [Caspian Explorer](#a-caspian-explorer-bound-for-colonia) planned separately | **6 / 8** | **8 / 8** |

[All 15 ships](#a-fleet-of-15-ships) · [One ship](#optimize-one-ship) · [Caspian trade-offs](#a-caspian-explorer-bound-for-colonia) · [Your journals](#use-your-own-journals) · [Distances](#how-far-are-the-engineers) · [Why DLX?](#why-enumerate-assignments-with-dlx)

## A fleet of 15 ships

**Reproduce the results offline.** Run the commands in this README from the folder containing it
(`examples/eliteengineering` in the dlx repository) with Go 1.19 or later.
All sample inputs are included. The workshop directory and blueprint rules are embedded in the binary.

```sh
go run . -journal testdata/fleet.jsonl
```

The fleet has **155** eligible engineered modules. Several copies of the same blueprint on one ship count once,
leaving **116** ship and blueprint pairs. The 17 pins below cover 81 of those pairs.
The planner assumes every pin can be changed unless you [protect it](#protect-a-pin-or-change-a-grade).

Here are six of the fleet's requests. The two **Ship** columns show installed grades on two named ships.
A dash means that ship does not use the blueprint. The last two columns show the recommended engineer for the whole fleet.

| Blueprint | Ship #8 · Quaternion | Ship #32 · ROCINANTE | Ships using it | Engineer now | After training |
|---|:---:|:---:|---:|---|---|
| FSD · Increased Range | G5 | G5 | 11 | Elvira Martuuk | Elvira Martuuk |
| Thrusters · Dirty Drive Tuning | G5 | G5 | 11 | Professor Palin | Professor Palin |
| Life support · Lightweight | G4 | G4 | 6 | Lori Jameson | Lori Jameson |
| Power distributor · Charge Enhanced | — | G5 | 6 | The Dweller | The Dweller |
| Power distributor · Engine Focused | G5 | — | 3 | No free slot | **Etienne Dorn** |
| Rail gun · Long Range | — | G5 | 1 | No free slot | **Tod 'The Blaster' McQuinn** |

**Why does the rail gun benefit from Colonia?** Marsha Hicks takes over the G5 Overcharged multi-cannon
pin from Tod McQuinn. That frees Tod's slot for the Corvette's rail guns. The other gains are Heavy Duty
hull reinforcement with Petra Olmanova, Resistance Augmented shield boosters with Mel Brandon and
Engine Focused power distributors with Etienne Dorn.

### Coverage by ship

Both columns use one shared set of pins for the whole fleet. “After training” includes four new Colonia engineers.

| ShipID | Ship name | Model | Recorded ranks | After training |
|---:|---|---|---:|---:|
| 2 | Gadiuka | Cobra Mk III | — | — |
| 3 | Brodiaga | Asp Explorer | 1/1 | 1/1 |
| 8 | Quaternion | Anaconda | 7/14 | 8/14 |
| 15 | Tutsan | Fer-de-Lance | 8/12 | 9/12 |
| 18 | — | Sidewinder | — | — |
| 21 | — | Imperial Cutter | 8/11 | 9/11 |
| 22 | — | Diamondback Explorer | 4/4 | 4/4 |
| 25 | — | Python | 2/2 | 2/2 |
| 26 | AXI DIZZY | Krait Mk II | 8/10 | 9/10 |
| 30 | AXI TUZIK | Alliance Chieftain | 7/10 | 8/10 |
| 32 | ROCINANTE | Federal Corvette | 11/18 | 13/18 |
| 33 | AXI RICO | Krait Mk II | 8/10 | 9/10 |
| 34 | MATS FARMER | Krait Phantom | 7/12 | 8/12 |
| 36 | FC CARGO TRANSPORTER | Imperial Cutter | 2/2 | 2/2 |
| 37 | MAVERICK SCO | Imperial Courier | 8/10 | 9/10 |

A dash in a coverage column means there is no eligible blueprint on record for that ship.
The sample keeps ship names, local ship IDs, fit dates, engineer progress and the module data needed to reproduce the result.
It omits account identifiers, locations, times of day and seven special modules that cannot contribute pins.
The two ships without eligible upgrades each retain one stock module to mark a recorded loadout.

<details>
<summary>Every recommended fleet pin, the grade it covers and how many ships use it</summary>

| Blueprint | Grade | Ships | Engineer now | After training |
|---|:---:|---:|---|---|
| FSD · Increased Range | G5 | 11 | Elvira Martuuk | Elvira Martuuk |
| Thrusters · Dirty Drive Tuning | G5 | 11 | Professor Palin | Professor Palin |
| Armour · Heavy Duty | G5 | 7 | Selene Jean | Selene Jean |
| Power plant · Overcharged | G5 | 7 | Hera Tani | Hera Tani |
| Life support · Lightweight | G4 | 6 | Lori Jameson | Lori Jameson |
| Power distributor · Charge Enhanced | G5 | 6 | The Dweller | The Dweller |
| Sensors · Long Range | G5 | 5 | Juri Ishmaak | Juri Ishmaak |
| Shield booster · Heavy Duty | G5 | 4 | Didi Vatermann | Didi Vatermann |
| Beam laser · Long Range | G5 | 4 | Broo Tarquin | Broo Tarquin |
| Sensors · Lightweight | G5 | 4 | Tiana Fortune | Tiana Fortune |
| Shield generator · Reinforced | G5 | 4 | Lei Cheung | Lei Cheung |
| Detailed surface scanner · Expanded Probe Scanning Radius | G5 | 4 | Bill Turner | Bill Turner |
| Hull reinforcement · Heavy Duty | G5 | 3 | — | **Petra Olmanova** |
| Shield booster · Resistance Augmented | G5 | 3 | — | **Mel Brandon** |
| Power distributor · Engine Focused | G5 | 3 | — | **Etienne Dorn** |
| Caustic sink launcher · Ammo Capacity | G1 | 2 | Ram Tah | Ram Tah |
| Collector limpet controller · Lightweight | G5 | 2 | The Sarge | The Sarge |
| Multi-cannon · Overcharged | G5 | 2 | Tod 'The Blaster' McQuinn | **Marsha Hicks** |
| Fragment cannon · Double Shot | G5 | 1 | Zacariah Nemo | Zacariah Nemo |
| Advanced missile rack · Lightweight | G4 | 1 | Liz Ryder | Liz Ryder |
| Rail gun · Long Range | G5 | 1 | — | **Tod 'The Blaster' McQuinn** |

The four additional pins cover ten more pairs. The fleet goes from 81 to 91 of 116.
DLX compared eight assignments at the recorded ranks and 128 with all workshops available.

</details>

## Optimize one ship

**Already own it?** Pick its numeric `ShipID` from the roster printed by `-journal`.
Run these separately to give each ship first choice of all the slots.

```sh
go run . -journal testdata/fleet.jsonl -ship 8
go run . -journal testdata/fleet.jsonl -ship 32
```

| Ship | Fleet pins now | Own plan now | Fleet pins after training | Own plan after training |
|---|---:|---:|---:|---:|
| Quaternion · Anaconda | 7/14 | **12/14** | 8/14 | **13/14** |
| ROCINANTE · Federal Corvette | 11/18 | **12/18** | 13/18 | **16/18** |

For Quaternion alone, The Dweller can pin Engine Focused. Across the fleet, six ships want Charge Enhanced
and three want Engine Focused, so Charge Enhanced wins his slot.
The two individual plans compete for the same engineers. You can apply only one set of pins at a time.

## A Caspian Explorer bound for Colonia

**Still designing a ship?** Export an engineered build as [SLEF](https://inara.cz/elite/inara-impexp-slef/) JSON from
[Coriolis](https://coriolis.io/) or [EDSY](https://edsy.org/). Try this [planned Caspian Explorer](testdata/caspian.slef.json)
against the same commander's ranks.

```sh
go run . -target testdata/caspian.slef.json -journal testdata/fleet.jsonl
```

**Six of eight pins fit now.** G5 Lightweight life support needs Etienne Dorn in Los (22,001.1 ly from Sol).
G5 Scoop Rate Enhanced needs Marsha Hicks in Tir (21,994.0 ly). The report also lists four experimental effects
for in-person work.

### How much can you pin before the trip?

Lori Jameson can upgrade both modules in person, but she can hold only one pin.
Lowering both goals to G4 still leaves a conflict. Let Bill Turner handle G3 life support and all eight revised goals fit.

![Two G4 requests compete for Lori Jameson's only pin. At G3, Bill Turner can take Lightweight Life Support, leaving Lori free for the G4 fuel scoop.](pins.svg)

| Life support | Fuel scoop | Pins available | What changes |
|:---:|:---:|---:|---|
| G5 | G5 | **6 / 8** | Both requested grades need Colonia. |
| G4 | G4 | **7 / 8** | Lori takes life support, leaving the scoop without a slot. |
| G3 | G4 | **8 / 8** | Bill takes life support and Lori takes the scoop. |

```sh
go run . testdata/caspian-g4-g4.json
go run . testdata/plan.json
```

These alternatives change the remote grade targets. The original build still needs G5.
Run `go run .` to see the [two-request demo](testdata/conflict.json) in isolation.

### What if the Caspian gets first choice?

```sh
go run . -fleet -journal testdata/fleet.jsonl -target testdata/caspian.slef.json
```

| Priority | Fleet pairs covered now | After training | ROCINANTE now |
|---|---:|---:|---:|
| The 15 recorded ships | **81 / 116** | **91 / 116** | **11 / 18** |
| Caspian first, then the 15 ships | 74 / 116 | 86 / 116 | 9 / 18 |

The Caspian is a proposed build, so it adds no votes to the 116 existing pairs.
At the recorded ranks, the fleet loses six Charge Enhanced requests when The Dweller switches to Engine Focused.
The life support grade rises from G4 to G5, out of reach for six ships. ROCINANTE loses both of these blueprints.
Three ships gain Engine Focused and two gain Long Range wake scanning.
That gives **81 − 6 − 6 + 3 + 2 = 74**.

- Omit `-journal` to assume full access, subject to each engineer's grade limits. With `-target`, the journal supplies only ranks by default.
- Add `-fleet` to include ship loadouts. Target blueprints come first, but each shared blueprint takes the **highest requested grade**. A fleet G4 can displace a design's G3 and leave another request without a slot. The report flags such increases.
- Repeat `-target` to combine designs. Run separately to compare them. You can also supply a single journal `Loadout` object or use `-target -` for standard input.

## Use your own journals

On Windows, press **Win+R**, open `shell:SavedGames`, then find `Frontier Developments\Elite Dangerous`.
In PowerShell, adjust the path if you moved Saved Games. Run the first two lines for the roster, then replace `8` with your ship's ID.

```powershell
$journals = Join-Path $HOME 'Saved Games\Frontier Developments\Elite Dangerous'
go run . -journal "$journals"
go run . -journal "$journals" -ship 8
go run . -journal "$journals" -target testdata/caspian.slef.json
```

The program reads local files only. It never uploads journals or changes your ships or pins.
To run elsewhere on the same platform, build once with `go build .` and copy the executable.

- Use one commander's folder of `Journal.*.log` files or a single file. Include a login with a complete `EngineerProgress` snapshot. Later rank updates count too.
- The roster combines the active ship, parked ships from `StoredShips` and subsequent purchases, swaps and sales. Check the timestamps and warnings. Older files may hold the last `Loadout` for a parked ship.
- The planner uses recorded engineering as a guide to what you might want to repeat. A stock module contributes no request. Supply a target or explicit goals for future upgrades.
- Unsupported or special modules generate warnings in the fleet report. An unsupported engineered module in an explicit target stops the calculation so you can review it.

## Protect a pin or change a grade

The planner cannot infer your existing pins. It treats every slot as available for reassignment unless you reserve it.
This [Caspian plan](testdata/plan.json) keeps Felicity's FSD pin and changes two remote grade targets.

```json
{
  "version": 1,
  "journal": "fleet.jsonl",
  "targets": [
    "caspian.slef.json"
  ],
  "keepPins": {
    "Felicity Farseer": "fsd:FSD_LongRange"
  },
  "grades": {
    "ls:LifeSupport_LightWeight": 3,
    "fs:FuelScoop_ScoopRateEnhanced": 4
  }
}
```

```sh
go run . testdata/plan.json
```

**All eight revised requests fit.** Bill takes life support at G3, freeing Lori for the G4 scoop.
The original design still calls for G5 on both. Changing the plan affects neither the export nor any installed module.

Copy the [plan](testdata/plan.json) and edit it without recompiling. Relative paths start at the plan's directory.
Use `-list` to find blueprint keys and `-json` for machine-readable results. Put flags before the plan filename.

| [Plan field](plan.schema.json) | What it controls |
|---|---|
| `journal` | Read engineer access. Add `"fleet": true` or `"shipID": 8` to include ship loadouts. |
| `goals` | Give specific requests first priority, e.g. `[{"key":"fsd:FSD_LongRange","grade":5}]`. |
| `targets` | Read one or more files in order, e.g. `["caspian.slef.json"]`. |
| `keepPins` | Reserve slots by engineer, even for blueprints outside the plan. |
| `grades` | Override the final requested grade for a blueprint across all ships. |
| `assumeRanks` | Simulate access by engineer from 0 (locked) to 5. Overrides journal ranks. Without journals, unlisted engineers are locked when this map is nonempty. |

## How far are the engineers?

```sh
go run . -engineers
```

The planner shows each workshop system's **straight-line distance from Sol** in light-years beside its pins.
Twenty workshops are within 264 ly. Chloe Sedesi is 876.9 ly away in Shenve. The four Colonia workshops
are about 22,000 ly away. Use these distances for orientation. They do not affect the ranking or predict your route.

<details>
<summary>All 25 workshops, nearest first</summary>

| Engineer | Workshop system | From Sol (ly) |
|---|---|---:|
| [Colonel Bris Dekker](https://inara.cz/elite/engineer/14/) | [Sol](https://inara.cz/elite/starsystem/367/) | 0.0 |
| [Marco Qwent](https://inara.cz/elite/engineer/7/) | [Sirius](https://inara.cz/elite/starsystem/11810/) | 8.6 |
| [The Dweller](https://inara.cz/elite/engineer/4/) | [Wyrd](https://inara.cz/elite/starsystem/236/) | 33.8 |
| [Lori Jameson](https://inara.cz/elite/engineer/20/) | [Shinrarta Dezhra](https://inara.cz/elite/starsystem/1261/) | 64.4 |
| [The Sarge](https://inara.cz/elite/engineer/17/) | [Beta-3 Tucani](https://inara.cz/elite/starsystem/17994/) | 68.2 |
| [Selene Jean](https://inara.cz/elite/engineer/8/) | [Kuk](https://inara.cz/elite/starsystem/2464/) | 74.1 |
| [Liz Ryder](https://inara.cz/elite/engineer/5/) | [Eurybia](https://inara.cz/elite/starsystem/17904/) | 80.8 |
| [Bill Turner](https://inara.cz/elite/engineer/19/) | [Alioth](https://inara.cz/elite/starsystem/2407/) | 82.5 |
| [Tod 'The Blaster' McQuinn](https://inara.cz/elite/engineer/6/) | [Wolf 397](https://inara.cz/elite/starsystem/2196/) | 89.4 |
| [Professor Palin](https://inara.cz/elite/engineer/3/) | [Arque](https://inara.cz/elite/starsystem/4533/) | 98.0 |
| [Didi Vatermann](https://inara.cz/elite/engineer/11/) | [Leesti](https://inara.cz/elite/starsystem/1342/) | 111.0 |
| [Juri Ishmaak](https://inara.cz/elite/engineer/13/) | [Giryak](https://inara.cz/elite/starsystem/4452/) | 113.1 |
| [Lei Cheung](https://inara.cz/elite/engineer/10/) | [Laksak](https://inara.cz/elite/starsystem/4169/) | 118.2 |
| [Felicity Farseer](https://inara.cz/elite/engineer/1/) | [Deciat](https://inara.cz/elite/starsystem/2821/) | 131.4 |
| [Tiana Fortune](https://inara.cz/elite/engineer/16/) | [Achenar](https://inara.cz/elite/starsystem/983/) | 139.4 |
| [Zacariah Nemo](https://inara.cz/elite/engineer/9/) | [Yoru](https://inara.cz/elite/starsystem/6737/) | 145.8 |
| [Ram Tah](https://inara.cz/elite/engineer/18/) | [Meene](https://inara.cz/elite/starsystem/19583/) | 163.5 |
| [Broo Tarquin](https://inara.cz/elite/engineer/15/) | [Muang](https://inara.cz/elite/starsystem/16530/) | 173.7 |
| [Elvira Martuuk](https://inara.cz/elite/engineer/2/) | [Khun](https://inara.cz/elite/starsystem/9142/) | 181.9 |
| [Hera Tani](https://inara.cz/elite/engineer/12/) | [Kuwemaki](https://inara.cz/elite/starsystem/15367/) | 264.0 |
| [Chloe Sedesi](https://inara.cz/elite/engineer/25/) | [Shenve](https://inara.cz/elite/starsystem/47972/) | 876.9 |
| [Marsha Hicks](https://inara.cz/elite/engineer/21/) | [Tir](https://inara.cz/elite/starsystem/126956/) | 21,994.0 |
| [Etienne Dorn](https://inara.cz/elite/engineer/23/) | [Los](https://inara.cz/elite/starsystem/126935/) | 22,001.1 |
| [Mel Brandon](https://inara.cz/elite/engineer/22/) | [Luchtaine](https://inara.cz/elite/starsystem/126948/) | 22,013.5 |
| [Petra Olmanova](https://inara.cz/elite/engineer/24/) | [Asura](https://inara.cz/elite/starsystem/126941/) | 22,016.6 |

Engineer names link to INARA's unlock requirements. System links show INARA's coordinates.
Distances use the length of the system's XYZ coordinate vector with Sol at the origin.
For a higher precision example, see [Los on EDSM](https://www.edsm.net/en/system/id/13728538/name/Los).
The catalog stores the distance to the system to one decimal place in `solLy`.
Use `-engineers -json` to export the directory.

</details>

## How this becomes exact cover

Imagine a column for each request and another for each engineer. A row is one possible pin.
Each **request** needs exactly one engineer. Each **engineer** can take at most one request.
A **slack row** containing just the engineer leaves the slot unused.
This lets every column be covered exactly once.

Here is the G3/G4 case with just the two relevant engineers. Pick the **bold rows** and every column has exactly one 1.

| Choice | Life support G3 | Fuel scoop G4 | Bill | Lori |
|---|:---:|:---:|:---:|:---:|
| **Bill → life support** | **1** | · | **1** | · |
| Lori → life support | 1 | · | · | 1 |
| **Lori → fuel scoop** | · | **1** | · | **1** |
| Leave Bill free | · | · | 1 | · |
| Leave Lori free | · | · | · | 1 |

Raise life support back to G4 and the first row disappears. Both remaining pin choices need the Lori column.
There is no exact cover for the two requests together.

**Reading a solution.** Number the four columns in this small table from 0 to 3, left to right.
DLX returns the chosen rows as column indices. `[0, 2]` pairs life support with Bill and `[1, 3]` pairs the scoop with Lori.
In the full matrix, `covers` subtracts the number of requests from the second index to look up the engineer's name.
It skips rows with just one index.

## Why enumerate assignments with DLX?

For **one feasible assignment**, a bipartite matching algorithm is enough. In [solver.go](solver.go),
`admit` already finds one. To **compare assignments**, `covers` uses DLX to enumerate the exact covers
of the selected requests. The Go callback scores each complete assignment.

For the 15 ships above, there are **eight** ways to assign the 17 selected blueprints at the recorded ranks.
After relaxing access restrictions, there are **128** ways to assign the 21 selected blueprints.
These counts refer to the requests that passed matching. They exclude other subsets of requests.

**Why score a whole assignment?** Two engineers can share a prerequisite. Try the [G5 scoop and shield plan](testdata/referrals.json)
with all workshops locked.

```sh
go run . testdata/referrals.json
```

| G5 scoop | G5 reinforced shield generator | Distinct unlocks |
|---|---|---:|
| The Dweller → Marsha Hicks | The Dweller → Lei Cheung | **3** |
| The Dweller → Marsha Hicks | Elvira Martuuk → Mel Brandon | 4 |

Both rows have two chains of length two. Adding their lengths misses the saving in the first row, where The Dweller counts once.
The command selects the first pair.

```text
After unlocks and training · 2/2 · assignments for selected goals: 2
 + fs:FuelScoop_ScoopRateEnhanced G5 → Marsha Hicks · Tir · 21994.0 ly from Sol
 + sg:ShieldGenerator_Reinforced G5 → Lei Cheung · Laksak · 118.2 ly from Sol
```

### What the solver optimizes

1. **Order the requests.** Explicit goals come first, followed by targets, then fleet demand. Each ship votes once per blueprint. More ships win, then more installed copies, then alphabetical key order. Duplicate requests keep their earliest priority and highest grade unless overridden.
2. **Choose a feasible set.** Filter candidates by grade, access and protected pins. For each request, try to find a free slot, moving earlier assignments if necessary. This matching step retains a maximum number of compatible requests in priority order. The report explains each omission.
3. **Rank assignments for the selected requests.** Prefer fewer new engineers including shared prerequisites, then fewer assigned engineers needing training, then fewer changes from the current recommendation. The planner keeps the current assignment as a candidate whenever it still covers all selected requests.

Enumeration can grow exponentially. The program scores up to **10,000 covers per scenario** and reports when more exist.
This limit can affect the ranking. The number of selected requests is already fixed by matching.
The unlock list gives a referral order. Travel, material gathering and the time needed to meet each condition are outside the cost model.

Run `go test .` to check the examples. [Solver tests](solver_test.go) include a case
where the first assignment costs more than the second and a case where enumeration stops before reaching the current plan.

## Data and scope

The offline snapshot covers **25 ship engineers** and **181 module and blueprint combinations**.
[Workshop notes](data/engineers.json) link to [INARA](https://inara.cz/elite/engineers/) for individual requirements.
[Grade limits](data/blueprints.json) use [Coriolis Data 4.1.13](https://github.com/Brighter-Applications/coriolis-data/tree/0b667af7ec9126344ec767cf639ca8ed7f52e8f3).
Elite Dangerous game data belongs to Frontier Developments plc. See the [upstream data notice](https://github.com/Brighter-Applications/coriolis-data/blob/0b667af7ec9126344ec767cf639ca8ed7f52e8f3/LICENSE.md)
and [Player Journal manual](https://hosting.zaonce.net/community/journal/v23/Journal_Manual_v23.pdf).

Game updates may change these rules. A plan can point `engineers` and `catalog` at updated local files in the bundled formats.
The catalog also accepts a Coriolis Data `dist/index.json` file via `-catalog`.
