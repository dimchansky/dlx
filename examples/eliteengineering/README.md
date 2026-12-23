# Elite Dangerous engineering for one ship or a fleet

**17 pins cover 83 of 116 requests across 15 ships.** One frame shift drive (FSD) pin serves eleven ships.
The harder choice is The Dweller's only slot. Should he pin Charge Enhanced for six ships or Engine Focused for three, including the Anaconda *Quaternion*?

These are results from the [bundled fleet](testdata/fleet.jsonl) recorded through **26 May 2024**.
The commander had access to 19 of the 25 ship engineers. Each engineer can pin one blueprint for use at a Remote Workshop.

**Building the [Caspian Explorer](#a-caspian-explorer-bound-for-colonia)?** With those 17 fleet pins already in place,
you can finish the design at **three workshops**. Starting without pins takes **four**. Even with all eight Caspian
blueprints pinned, four experimental effects still take **two** workshops.

## Four questions, two builds

| Question | [15 recorded ships](#a-fleet-of-15-ships) | [Caspian on its own](#a-caspian-explorer-bound-for-colonia) |
|---|---|---|
| Which pins fit? | **17 of 38** blueprints cover **83 of 116** ship and blueprint pairs. After unlocks and training, **21** cover **93**. | **6 of 8** at recorded ranks, **8 of 8** after unlocks and training. |
| How many distinct workshops for a rebuild? | **14** at recorded ranks, **12** with the 17 pins in place. Allow new unlocks and **5** suffice either way. | **4** for the full design, **3** with fleet pins, **2** with Caspian pins. |
| Who must I unlock for the target grades? | **Nobody.** Four Colonia unlocks improve remote coverage and reduce the number of distinct workshops. | **Etienne Dorn** for life support and **Marsha Hicks** for the fuel scoop. Both need G5 access. |
| How far can I get at recorded ranks? | **38 of 38** blueprints reach the requested grades across **155 modules**. | **6 of 8** reach target. Lori Jameson can do **both** remaining modules at **G4** in person. |

The journal tells us engineer ranks and installed modules. Supply any pins you already have in the plan.
The baseline assumes **no declared pins**. A rebuild starts with fresh modules and includes every recorded
experimental effect. The ships in the journal keep their equipment and need **zero** work to retain their existing fits.

![Fleet pins versus individual plans at recorded ranks. Quaternion gets 8 or 12 of 14, ROCINANTE gets 11 or 12 of 18, and AXI TUZIK gets 8 or 9 of 10. Training four Colonia engineers raises fleet coverage from 83 to 93 of 116.](fleet-coverage.svg)

[All 15 ships](#a-fleet-of-15-ships) · [Workshop counts](#how-many-workshops-for-the-fleet) · [One ship](#optimize-one-ship) · [Caspian](#a-caspian-explorer-bound-for-colonia) · [Your journals](#use-your-own-journals) · [Distances](#how-far-are-the-engineers) · [Why DLX?](#why-enumerate-assignments-with-dlx)

## A fleet of 15 ships

**Reproduce the results offline.** Run the commands in this README from the folder containing it
(`examples/eliteengineering` in the dlx repository) with Go 1.19 or later.
All sample inputs are included. The workshop directory and blueprint rules are embedded in the binary.

```sh
go run . -journal testdata/fleet.jsonl
go run . -view visits -journal testdata/fleet.jsonl
go run . -view unlocks -journal testdata/fleet.jsonl
go run . -view grades -journal testdata/fleet.jsonl
```

The fleet has **155** eligible engineered modules. Several copies of the same blueprint on one ship count once,
leaving **116** ship and blueprint pairs. The 17 pins below cover 83 of those pairs.
The planner assumes every pin can be changed unless you [protect it](#protect-a-pin-or-change-a-grade).

**One pin serves two launcher types.** Ram Tah's [Heat Sink Ammo Capacity pin also works on Caustic Sinks](https://www.reddit.com/r/EliteDangerous/comments/1bga8aj/).
The fleet uses four heat sinks on *Quaternion* and *AXI TUZIK*, plus five caustic sinks on *AXI DIZZY*
and *AXI RICO*. That is **one pin, four ships and nine modules**. With the fleet pins ready, *AXI TUZIK*
can skip Ram Tah and finish at Hera Tani, Professor Palin and Selene Jean.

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
| 8 | Quaternion | Anaconda | 8/14 | 9/14 |
| 15 | Tutsan | Fer-de-Lance | 8/12 | 9/12 |
| 18 | — | Sidewinder | — | — |
| 21 | — | Imperial Cutter | 8/11 | 9/11 |
| 22 | — | Diamondback Explorer | 4/4 | 4/4 |
| 25 | — | Python | 2/2 | 2/2 |
| 26 | AXI DIZZY | Krait Mk II | 8/10 | 9/10 |
| 30 | AXI TUZIK | Alliance Chieftain | 8/10 | 9/10 |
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
| Heat sink and caustic sink launchers · Ammo Capacity | G1 | 4 | Ram Tah | Ram Tah |
| Shield booster · Heavy Duty | G5 | 4 | Didi Vatermann | Didi Vatermann |
| Beam laser · Long Range | G5 | 4 | Broo Tarquin | Broo Tarquin |
| Sensors · Lightweight | G5 | 4 | Tiana Fortune | Tiana Fortune |
| Shield generator · Reinforced | G5 | 4 | Lei Cheung | Lei Cheung |
| Detailed surface scanner · Expanded Probe Scanning Radius | G5 | 4 | Bill Turner | Bill Turner |
| Hull reinforcement · Heavy Duty | G5 | 3 | — | **Petra Olmanova** |
| Shield booster · Resistance Augmented | G5 | 3 | — | **Mel Brandon** |
| Power distributor · Engine Focused | G5 | 3 | — | **Etienne Dorn** |
| Collector limpet controller · Lightweight | G5 | 2 | The Sarge | The Sarge |
| Multi-cannon · Overcharged | G5 | 2 | Tod 'The Blaster' McQuinn | **Marsha Hicks** |
| Fragment cannon · Double Shot | G5 | 1 | Zacariah Nemo | Zacariah Nemo |
| Advanced missile rack · Lightweight | G4 | 1 | Liz Ryder | Liz Ryder |
| Rail gun · Long Range | G5 | 1 | — | **Tod 'The Blaster' McQuinn** |

The four additional pins cover ten more pairs. The fleet goes from 83 to 93 of 116.
DLX compared eight assignments at the recorded ranks and 128 with all workshops available.

</details>

### How many workshops for the fleet?

The 19 accessible engineers can reproduce **all 155** eligible modules. The 38 blueprints compete for pin slots,
but a visit lets you use several blueprints. The sample also preserves **95 experimental effects** on ten ships.
Each effect is a separate job on a particular module, including repeated weapons and shield boosters.

| Scenario | Remote modules | Pin setup | Rebuild workshops | Combined workshops | Sum of individual ship minima |
|---|---:|---:|---:|---:|---:|
| Recorded ranks, no pins | 0 | 0 | **14** | 14 | 86 |
| Recorded ranks, 17 recommended pins | 103 | 17 | **12** | 17 | 49 |
| Allow unlocks, no pins | 0 | 0 | **5** | 5 | 37 |
| Allow unlocks, 21 recommended pins | 125 | 21 | **5** | 21 | 32 |

**Why does 103 exceed 83?** One ship can have several modules using the same pin. Of the 103 modules
covered by pins, 57 still need an effect in person. The 52 modules without a suitable pin need a workshop for their blueprint.

**How to read the counts**

- **Pin setup** counts the distinct workshops needed to install the chosen pins, including outstanding unlocks and training.
- **Rebuild** counts the fewest workshops for the engineering jobs once those pins are ready.
- **Combined** solves both tasks together, allowing a setup workshop to do other jobs. Adding the first two counts can double-count a stop.
- **Individual minima** solve each ship separately from the same starting ranks and pins, then sum the counts.
  The fleet total of 14 distinct workshops does not imply 14 landings for 15 ships. For example, *Quaternion* needs
  9 workshops on its own, or 7 with the 17 fleet pins. *ROCINANTE* needs 11 or 7 respectively.

**The five-workshop solution** uses Liz Ryder in Eurybia and four engineers near Colonia.
Train [Etienne Dorn](https://inara.cz/elite/engineer/23/), [Marsha Hicks](https://inara.cz/elite/engineer/21/),
[Mel Brandon](https://inara.cz/elite/engineer/22/) and [Petra Olmanova](https://inara.cz/elite/engineer/24/) to G5.
The first two also unlock the complete Caspian design. If your only aim is to reproduce the fleet,
the 14-workshop option avoids this trip altogether. The [distance table](#how-far-are-the-engineers) explains the trade-off.

**Why keep Liz Ryder in the five?** *MAVERICK SCO* carries three Advanced Missile Racks with Lightweight G4
and Oversized. The [Advanced Missile Rack listing](https://edblackbox.com/guides/engineering/engineering-manuals/blueprints.html)
gives G4 to Liz alone. Even with her pin installed, the effects need a compatible workshop.
The catalog lists Petra Olmanova for the [standard Missile Rack](https://inara.cz/elite/blueprint/173/).
Whether her workshop also handles the advanced variant needs in-game confirmation. Allowing Petra to handle
that variant would reduce this fleet's minimum from five to four with or without the recommended pins.

<details>
<summary>All 14 workshops at the recorded ranks and which two the fleet pins save</summary>

Broo Tarquin, Didi Vatermann, **Felicity Farseer**, Hera Tani, Lei Cheung, Liz Ryder, Lori Jameson,
Professor Palin, Ram Tah, Selene Jean, The Dweller, Tiana Fortune, Tod 'The Blaster' McQuinn and **Zacariah Nemo**.
The 17 recommended pins let the rebuild skip the two highlighted workshops.

</details>

## Optimize one ship

**Already own it?** Pick its numeric `ShipID` from the roster printed by `-journal`.
Run these separately to give each ship first choice of all the slots.

```sh
go run . -journal testdata/fleet.jsonl -ship 8
go run . -journal testdata/fleet.jsonl -ship 32
go run . -journal testdata/fleet.jsonl -ship 30
```

| Ship | Fleet pins now | Own plan now | Fleet pins after training | Own plan after training |
|---|---:|---:|---:|---:|
| Quaternion · Anaconda | 8/14 | **12/14** | 9/14 | **13/14** |
| ROCINANTE · Federal Corvette | 11/18 | **12/18** | 13/18 | **16/18** |
| AXI TUZIK · Alliance Chieftain | 8/10 | **9/10** | 9/10 | **10/10** |

For Quaternion alone, The Dweller can pin Engine Focused. Across the fleet, six ships want Charge Enhanced
and three want Engine Focused, so Charge Enhanced wins his slot.
Individual plans compete for the same engineers. You can apply only one set of pins at a time.

## A Caspian Explorer bound for Colonia

**Still designing a ship?** Export an engineered build as [SLEF](https://inara.cz/elite/inara-impexp-slef/) JSON from
[Coriolis](https://coriolis.io/) or [EDSY](https://edsy.org/). Try this [planned Caspian Explorer](testdata/caspian.slef.json)
against the same commander's ranks. This trimmed SLEF sample keeps the eight engineered slots, grades,
quality values and effects. The planner targets grades and assumes the materials for each upgrade are available.

```sh
go run . -target testdata/caspian.slef.json -journal testdata/fleet.jsonl
go run . -view all -target testdata/caspian.slef.json -journal testdata/fleet.jsonl
```

**Six of eight pins fit now.** Here is one maximum assignment. The third column shows the best attainable
grade up to the design target. For example, Clean Drive Tuning is available up to G5, but the design calls for G1.

| Module and blueprint | Target | Best now | Recommended pin for this design | Experimental effect |
|---|:---:|:---:|---|---|
| Armour · Heavy Duty | G5 | G5 | Selene Jean | — |
| Power plant · Overcharged | G5 | G5 | Hera Tani | Stripped Down |
| Thrusters · Clean Drive Tuning | G1 | G1 | Felicity Farseer | Stripped Down |
| FSD · Increased Range | G5 | G5 | Elvira Martuuk | [Mass Manager](https://edfieldmanual.com/wiki/Module%3AData/ExperimentalEffects/fsd_mass_manager) |
| Life support · Lightweight | G5 | **G4** | **Etienne Dorn** after training | — |
| Power distributor · Engine Focused | G5 | G5 | The Dweller | Stripped Down |
| Sensors · Lightweight | G5 | G5 | Bill Turner | — |
| Fuel scoop · Scoop Rate Enhanced | G5 | **G4** | **Marsha Hicks** after training | — |

**Both invitations are already recorded.** Bring 25 Occupied Escape Pods to [Etienne Dorn](https://inara.cz/elite/engineer/23/)
in Los (22,001.1 ly from Sol) and 10 t of Osmium you mined to [Marsha Hicks](https://inara.cz/elite/engineer/21/)
in Tir (21,994.0 ly). Unlock and build reputation to G5 at each. Neither depends on the other in this snapshot.

### Four, three or two workshops for the same Caspian

![Full Caspian build. With no pins four workshops apply all eight blueprints. With fleet pins four blueprints are remote and three workshops remain. With all eight design pins ready only two workshops remain for the four effects.](caspian-visits.svg)

**Starting from scratch?** One minimum set of four workshops covers every job.

| Workshop | Blueprints to apply | Effects to add on site |
|---|---|---|
| Selene Jean · Kuk | Heavy Duty armour G5 | — |
| Felicity Farseer · Deciat | Clean thrusters G1 and Increased Range FSD G5 | Stripped Down on thrusters and Mass Manager on the FSD |
| Etienne Dorn · Los | Overcharged plant, Lightweight life support, Engine Focused distributor and Lightweight sensors, all G5 | Stripped Down on both plant and distributor |
| Marsha Hicks · Tir | Scoop Rate Enhanced G5 | — |

**Why four?** The G5 life support and scoop force Dorn and Hicks. Neither can do the armour or the thrusters.
No remaining workshop does both. Farseer and Jean complete the set. With current ranks alone the best partial
build takes **five** workshops. Farseer, Hera Tani, Lori Jameson, Selene Jean and The Dweller cover all eight
modules, with Lori handling both G4 fallbacks and G5 sensors.

**Keeping the fleet pins?** Three workshops suffice. This [input](testdata/caspian-fleet-pins.json) declares the exact 17 recommendations
from the fleet run as installed. It simulates a choice the commander could make.

```sh
go run . -view visits testdata/caspian-fleet-pins.json
```

Look at **Declared pins · allow unlocks**. Apply armour, plant, FSD and sensors remotely.
At [Professor Palin](https://inara.cz/elite/engineer/3/) in Arque, tune thrusters to G1, strip them down
and add Mass Manager to the FSD. Dorn handles the distributor and life support plus Stripped Down on both
the distributor and the remote plant. Hicks finishes the scoop. **All fleet pins can stay in place.**

**Already set up for Caspian?** Two workshops suffice. After applying all eight blueprints remotely,
take the plant and distributor to Marco Qwent in Sirius and the thrusters and FSD to Professor Palin in Arque.
An engineer who handles a module can add an effect even when their blueprint ceiling is lower than the installed grade.
Palin can therefore add Mass Manager to the G5 drive. See the [NEWP engineering guide](https://newp.io/engineeringguide)
and [remote workshop rules](https://edfieldmanual.com/wiki/Remote_Engineering).

**What if you still need to set the pins?** Starting from zero, these are the two proposed pin scenarios.

| Access | Pin setup | Rebuild after setup | Combined minimum |
|---|---:|---:|---:|
| Recorded ranks, six pins at requested grades | 6 | 3 | **7** |
| Allow unlocks, eight pins | 8 | 2 | **8** |

For the full set, add the thruster and FSD effects at Elvira Martuuk and the other two at Dorn during setup.
This keeps the combined count at **eight**. For a single build, the four-workshop solution is cheaper.
These sets describe which engineers to use. Check power, mass and jump range before flying an intermediate fit.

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

These alternatives change the requested grades for both pins and workshop work. The original build still needs G5.
Run `go run .` to see the [two-request demo](testdata/conflict.json) in isolation.

### What if the Caspian gets first choice?

```sh
go run . -fleet -journal testdata/fleet.jsonl -target testdata/caspian.slef.json
```

| Priority | Fleet pairs covered now | After training | ROCINANTE now |
|---|---:|---:|---:|
| The 15 recorded ships | **83 / 116** | **93 / 116** | **11 / 18** |
| Caspian first, then the 15 ships | 76 / 116 | 88 / 116 | 9 / 18 |

The Caspian is a proposed build, so it adds no votes to the 116 existing pairs.
At the recorded ranks, the fleet loses six Charge Enhanced requests when The Dweller switches to Engine Focused.
The joint life support request rises from G4 to G5, so its pin drops out for six ships.
Their installed grades remain attainable in person. ROCINANTE loses both pins.
Three ships gain Engine Focused and two gain Long Range wake scanning.
That gives **83 − 6 − 6 + 3 + 2 = 76**.

**Existing pins can change the result.** The joint pin assignment asks for the highest grade of each
blueprint. Fleet coverage checks every copy on each ship at its own requested grade, including pins left
in place. A lower fallback grade does not count as success. Try just *MAVERICK SCO* and Caspian with the
17 fleet pins already installed.

```sh
go run . -view pins -ship 37 testdata/caspian-fleet-pins.json
```

The proposed plan covers **11 of 13** joint pin goals at the recorded ranks. Lori's existing G4 pin
still covers the Courier's life support, so *MAVERICK SCO* gets **10 of 10**. Caspian still needs Dorn for G5.

For all 15 ships plus Caspian, the rebuild spans **163 modules and 99 effects**. At the recorded ranks, **38 of 40** blueprint
targets are available and **18** can be pinned. With those 18 pins in place, **12** distinct workshops
handle the available work. Dorn and Hicks unlock the final two grades. Adding Brandon and Olmanova
brings the joint pin count to **22** and the full rebuild down to **five** workshops.

- Omit `-journal` to assume full access, subject to each engineer's grade limits. With `-target`, the journal supplies only ranks by default.
- Add `-fleet` to include ship loadouts. Target blueprints come first. Each shared pin request takes the **highest requested grade**. A fleet G4 can displace a design's G3 and leave another request without a slot. The report flags such increases.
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

The planner cannot infer your existing pins. Use [`currentPins`](testdata/caspian-fleet-pins.json) for pins you
can replace. Put the ones you want to keep in `keepPins`. Both maps contribute to the **Declared pins**
scenarios. A pin only covers grades that both the workshop and your rank support. You can still visit a
workshop for other blueprints while keeping its pin.

This [Caspian plan](testdata/plan.json) keeps Felicity's FSD pin and changes two grade targets.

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
For Ammo Capacity on either sink launcher use `hs:Misc_HeatSinkCapacity`. Older plans using
`csl:Misc_HeatSinkCapacity` still work. Both keys refer to the same pin.

| [Plan field](plan.schema.json) | What it controls |
|---|---|
| `journal` | Read engineer access. Add `"fleet": true` or `"shipID": 8` to include ship loadouts. |
| `goals` | Give explicit requests first priority. Each entry describes one module, e.g. `[{"key":"fsd:FSD_LongRange","grade":5,"effect":"Mass Manager"}]`. |
| `targets` | Read one or more files in order, e.g. `["caspian.slef.json"]`. |
| `currentPins` | Declare existing pins by engineer. The proposed assignment may replace them. |
| `keepPins` | Declare existing pins that must remain in place, even for blueprints outside the plan. |
| `grades` | Override the final requested grade for a blueprint across all ships. |
| `assumeRanks` | Simulate access by engineer from 0 (locked) to 5. Overrides journal ranks. Without journals, unlisted engineers are locked when this map is nonempty. |

### Choose the report

| Option | What to look for | Fields in the full JSON report |
|---|---|---|
| `-view pins` | Recommended assignments, missing pins and alternatives | `Current`, `Potential` |
| `-view visits` | Workshop sets, effects, remote work and individual ship minima | `Build.Now`, `Build.Full`, `Build.PreparedNow`, `Build.PreparedFull` |
| `-view unlocks` | Unlocks for the grade targets and for the recommended pins, with training and referral requirements | `Build.Access`, `Potential.Unlock`, `Steps` |
| `-view grades` | Requested grade, highest available grade, best grade up to the target, and who can do it | `Build.Grades` |
| `-view all` | All four reports together | `-json` always returns the complete report |

Use the default summary for the roster and recommended pins. With `-view visits`, select one ship or design
to see each slot. For multiple ships, `-json` includes the full `Remote`, `OnSite` and `Blocked` lists.
`Now` and `Full` start from declared pins. The former uses the highest attainable grade up to each request
and flags any slot without access. The latter allows unlocks and training to reach every target.
`PreparedNow` and `PreparedFull` repeat the calculations with the corresponding proposed pins in place.
If setup is needed, `SetupTrain` lists ranks needed for the planned pins and remote work, including any
retained pins. `Train` lists further training during the rebuild. `Combined` gives a separate solution for
setup and work together, with its own training requirements.

## How far are the engineers?

```sh
go run . -engineers
```

The planner shows each workshop system's **straight-line distance from Sol** in light-years beside its pins.
Twenty workshops are within 264 ly. Chloe Sedesi is 876.9 ly away in Shenve. The four Colonia workshops
are about 22,000 ly away. Distance breaks ties between workshop sets. Pin assignments ignore distance.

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

## How pinning becomes exact cover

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
3. **Rank assignments for the selected requests.** Prefer fewer new engineers including shared prerequisites, then fewer assigned engineers needing training beyond G1, then fewer changes from the current recommendation. Break remaining ties by reusing declared pins. The planner keeps an existing assignment as a candidate whenever it still covers all selected requests.

Enumeration can grow exponentially. The program scores up to **10,000 covers per scenario** and reports when more exist.
This limit can affect the ranking. The number of selected requests is already fixed by matching.
The unlock list gives a referral order. Travel, material gathering and the time needed to meet each condition are outside the cost model.

### Why visits need a different solver

With one pin slot, Lori cannot cover both G4 requests in the matrix above. **One visit to Lori covers both.**
The [workshop solver](cover.go) solves a minimum hitting set. Each job lists the workshops that can do it.
Pick the fewest workshops that hit every list at least once. A workshop can handle many jobs and two workshops
can overlap. The branch-and-bound search has no pin enumeration cap.

- **Grades** compare each workshop's blueprint ceiling with the commander's rank. Repeated modules keep their own grades for visits, even when the pin request uses the highest one.
- **Unlocks** count previously locked engineers, including shared prerequisites once. An open workshop can be trained without another unlock. Recorded `Known` and `Invited` states skip the referral. For missing referrals the planner conservatively counts a reputation stop at a parent below rank 4, since the [referral threshold](https://edfieldmanual.com/wiki/Engineer_Reputation) can fall between integer ranks.
- **Visits** drop remotely covered blueprint jobs and keep every effect as an in-person job. The solver includes required referral stops. Equal-size sets favor fewer new unlocks, then a smaller sum of distances from Sol, then alphabetical order. The minimum-unlock and minimum-workshop solutions can differ.
- **Combined trips** require every setup workshop for the chosen assignment, then solve the remaining jobs again. This gives a minimum for that specific set of pins. Other assignments can have different setup costs.

The model assumes materials, suitable modules and a way to deliver them. Workshop counts describe distinct engineers.
They do not estimate travel time, repeated dockings, module transfers, intermediate power or mass limits.
The program trusts the effect labels in the supplied loadout or goals. It checks access to the module family,
leaving effect compatibility to the build designer.

Run `go test .` to check the examples. [Solver tests](solver_test.go) include a case
where the first assignment costs more than the second and a case where enumeration stops before reaching the current plan.
[Cover tests](cover_test.go) compare the search with exhaustive enumeration. [Rebuild tests](visits_test.go)
check the fleet, Caspian and the case where the fleet pins are already in place.

## Data and scope

The offline snapshot covers **25 ship engineers** and **180 distinct pin keys**.
[Workshop notes](data/engineers.json) link to [INARA](https://inara.cz/elite/engineers/) for individual requirements.
[Grade limits](data/blueprints.json) start with [Coriolis Data 4.1.13](https://github.com/Brighter-Applications/coriolis-data/tree/0b667af7ec9126344ec767cf639ca8ed7f52e8f3).
The bundled rules include corrections for [Manifest Scanners](https://inara.cz/elite/blueprint/126/)
and [Hatch Breaker Limpet Controllers](https://inara.cz/elite/blueprint/114/).
For example, Lori Jameson offers Lightweight Manifest Scanners up to G3 and Ram Tah offers Lightweight Hatch Breakers up to G3.
Elite Dangerous game data belongs to Frontier Developments plc. See the [upstream data notice](https://github.com/Brighter-Applications/coriolis-data/blob/0b667af7ec9126344ec767cf639ca8ed7f52e8f3/LICENSE.md)
and [Player Journal manual](https://hosting.zaonce.net/community/journal/v23/Journal_Manual_v23.pdf).

Game updates may change these rules. A plan can point `engineers` and `catalog` at updated local files in the bundled formats.
The catalog also accepts a Coriolis Data `dist/index.json` file via `-catalog`.
