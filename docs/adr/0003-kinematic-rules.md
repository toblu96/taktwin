# ADR 0003: Kinematic rules

- **Status:** Accepted on 2026-12-06. Every rule is built; [Known limits](#known-limits) says where one works in a narrower form
- **Date:** proposed 2026-12-05
- **Scope:** how workpieces, machines and sensors act on each other in the simulation (`internal/sim`), and what the engine offers to modules described in JSON
- **Read this** before adding a module or station that moves, holds, joins, fills or senses workpieces, and before changing `internal/sim`

## Context

The simulation runs any station from a few primitives: devices, transports, joints and expressions (see [catalog/README.md](../../catalog/README.md)). A workpiece is an upright cylinder of the set's diameter, or a box, at a distance along a path. It carries a flat list of what was joined onto it, and numbers for what processes left on it.

That was enough for the first stations. Each new one has since needed a rule of its own. A station that joins caps onto housings showed this. It tells a housing lying with its opening up from one turned over by measuring down into it, and it picks caps with a suction cup that has to land flat on them. Neither worked with a workpiece that is only a cylinder. The fix (a distance sensor and a suction cup that follow the workpiece's shape) is right, but it was the next rule bolted on.

What stations and shop floors still to come will need is known well enough: belts that hand over at right angles, depalletising, filling, colour and weight sensors, parts that are flipped, sources and sinks of a production line, and vehicles on the floor. This ADR sets out one set of rules that covers them, so that a new station is data and not code.

## Requirements

| # | Requirement |
|---|---|
| R1 | **General.** Every station, module and exercise is JSON on the engine's primitives. Nothing in the engine knows a particular station, module or vendor. |
| R2 | **Repeatable.** The same inputs give the same run, step by step, because exercises are checked line by line. |
| R3 | **True to the machine.** Sensors and tools react to the real shape and material of what is in front of them, as on the real machine, so that a PLC program that works here works there. |
| R4 | **Explainable.** Every outcome has a cause the app can name: what hit what, why a part did not join, why a sensor saw it. |
| R5 | **Fast.** On the 2 ms clock, with hundreds of workpieces on several stations. |

Out of scope: liquids, deforming parts, forces and friction beyond a cylinder's pressure regulator, and the dynamics of tipping bodies (a tip goes straight to its resting pose).

## Decision

### Rules, not a physics solver

The simulation is kinematic: things move because a rule says how, never because forces are integrated. A rigid-body solver would make runs differ with timing (R2), make stacks jitter and parts drift on belts, hide why something happened (R4), and need tuning of friction and mass for every module. It would also bring in a native library, while the app builds without cgo. Comparable virtual commissioning tools make the same choice for conveyors and handling: parts move along paths, and a tool holds a part by making it a child of itself. Physics there is an option for special cases, which we leave out.

Each step runs in a fixed order: PLC outputs, programs, actuators (cylinders, motors, axes, with contact), tools, pushers, transports, falling, sensors, processes, logic and nets. Where something moves into something else, the move is halved until it touches (contact by bisection), so a step of any length gives the same end.

### What the rules work on

- **Frames.** Every node, site, transport, sensor and tool tip sits in one tree of frames. Joints move frames, and whatever is attached to a frame moves with it.
- **Bodies.** A workpiece kind has a shape: a profile turned about its axis (diameter and height from its points), a box, or a compound of these. It also has an orientation, and material properties for sensors: metal, reflectivity, transparency, colour, dielectric, mass. Each workpiece has an id, marks, contents and data of its own.
- **Support.** Each workpiece is supported by exactly one thing: a transport (where along it, how far across, heading), a tool, a fixture, another workpiece, or nothing while it falls. On another workpiece, the bond says how: resting, seated in a nest, fixed (pressed, screwed), or inside as contents. Supports form a tree, and moving a support moves what it supports.

### The rules

Status: **built** works today, and what follows it says how far.

#### Machines

| # | Rule | Status |
|---|---|---|
| K1 | A joint maps a state from 0 to 1 onto a move of a node: prismatic, revolute, or along a path of lines and arcs (a carriage, a vehicle's route). Joints driven by the same state move together, as coupled mechanics do. | built, also `path` joints |
| K2 | A cylinder moves at constant speed to the end its valve drives it to: monostable or bistable. A 5/3-way valve holds it where it is, or lets it go free, in its middle position. Extending and retracting can have speeds of their own, as throttles set them. It needs compressed air: without supply it does not move. | built: `closedCentre` and `exhaustCentre` 5/3-way valves, `retractSpeed`, and `air`; a cylinder without air or let go free has no force, so jaws it drives let go |
| K3 | An axis or motor moves at its speed while driven, or drives to a target or setpoint. It may ramp up and down. An encoder gives pulses or a count for how far a transport or axis has moved. | built: `ramp` on axes and transports, an axis driving to a target brakes in time, and a `detent` settles a stopped axis at the nearest of its positions within its `catch`; `encoder` with `count` and tracks `a` and `b`, and a PLC's fast counter (`plc.counters`) that counts the tracks in every step, however seldom the program scans |
| K4 | A moving part stops where it touches something. Jaws that stall on a workpiece grip it. A cylinder with a pressure regulator (`limited`) stops gently. Anything else that is hit is a collision, named in the top bar. An axis with a force limit stops like a limited cylinder. | built, also `limited` axes |
| K5 | A module screwed onto a site of a moving node moves with it, also several levels deep (a gripper on a rotary unit on an axis). | built: a module rides with all it has, on the node of the module around it (`mountedOn`) or on a site with a `node`, also several levels deep |

#### Workpieces on transports

| # | Rule | Status |
|---|---|---|
| K6 | A transport carries what it supports at its speed: driven, reversed, scaled, or always by gravity. | built |
| K7 | A workpiece is carried by the highest surface under its centre. A lift table, a pop-up transfer or a turntable that rises under a workpiece takes it over, and gives it back as it lowers. | built: on transports with a `width`, one that rises under a workpiece by its node takes it over and hands it back, as the pop-up transfer of the reference collection does, and an arc with a width on a node is the ring or round top of a turntable, which carries round what stands on it |
| K8 | **Handover by support.** A workpiece whose centre leaves its surface goes onto the surface right under it, within a short drop, whatever way that one runs. With nothing there, it falls. This one rule covers end to start, a gap between two belts, a belt ending beside another at right angles, and a pusher pushing off the side. A link in a station file stays possible where modules do not meet by themselves. | built for transports with a `width`: under its middle at the ends and sides, down to 8 mm lower, and over a gap its footprint bridges, at an end or a side, or one of less than 25 mm straight ahead, as transports without a width cross it, either way. Off a side it tips onto a lower surface its footprint reaches, as a slide beyond a belt's edge, and a belt beyond that runs away from that side takes it over at once, as at the corner of two conveyors. Transports without one keep the three link rules (within 8 mm, a gap of up to 25 mm straight ahead, the end beside another's side) |
| K9 | **Position across.** A workpiece keeps where it is across its transport. A guide at an angle, a sorting gate, an aligner or a pusher moves it across while the belt carries it on, and off the edge K8 takes it. | built for transports with a `width`: fixed and turning solids at up to 60° steer, or up to their own `steers`, and a workpiece pressed against two faces slides along them; solids that `shove` push straight out of their face or outline, across and off a side, and slide a workpiece along a rail rather than into it. Sorting gates and end guides are such solids, with no paths of their own |
| K10 | A workpiece stops at what is in front of it, a workpiece or a solid, by its shape. The belt slides on under it. | built: a round kind is as wide as its outline at the heights where the two meet, each load by its own; against another workpiece, one on a slope or tumbling counts as the cylinder around it, as its outline only holds upright. A round one meets a box, such as the rail of a slide or the head of a gripper, by its true shape: upright, tilted on the slide itself, or turned by the gripper, measured in its own frame, with its round loads tilted along with it |
| K11 | A workpiece running off an open end or edge falls with the speed it had. It lands on a surface below or on a workpiece it fits (K16), or it is lost at the floor, which the top bar shows. | built; on a transport with a width it lands clear of solids, moved across it as little as it takes |
| K12 | **Settling.** A workpiece set down or landed rests only where its centre is over its support. Otherwise it tips over the edge into its nearest stable pose (upright, upside down, on its side) and lands there. | built: one set down with its middle beyond the edge of a transport with a width tips over that edge and falls, and lands in the pose it turned nearest to as it fell; a gripper that sets a round one down turned between 45° and 135° lays it on its side. Only round kinds at least as long as their radius lie on their side; boxes land upright |

#### Tools

| # | Rule | Status |
|---|---|---|
| K13 | Jaws hold a workpiece they stall on between them. | built: what they hold touches them without hitting them, also as it is turned between them |
| K14 | A suction cup has a lip. Coming down, it stops on the first surface under its lip. It holds what its whole lip lies flat on, within 1 mm. Vacuum takes a moment to build, and the vacuum switch says when it holds. A magnet holds metal within reach. | built, with a gripper's `buildUp` time before its vacuum holds. Under its middle there only has to be the workpiece, as a cup also seals round a bore. Without `cup`, the older rule: whatever is within reach of the tip |
| K15 | A tool takes the topmost resting body under it, with whatever is fixed to it, never the carrier it rests on. | built: jaws take the body between them, a cup the body under its middle, if its whole lip lies on what it then lifts |
| K16 | **Setting down**, in this order: into a nest or fixture under it, onto a workpiece it fits, onto a transport or surface under it, or else it falls. | built, also for what falls or lands, and for what an action puts over a point. A transport without a speed, such as a nest, carries nothing on by itself |
| K17 | A held workpiece follows the tool in all three dimensions. A tool turned over turns it upside down, and it stays so when set down. | built; a workpiece with fixed loads keeps its way up, as they would then be below it |
| K18 | A pusher pushes the lowest workpiece of a stack along a transport, or what stands at a transport's start. | built |
| K19 | A fixture holds what is in its zone while its input is on, whatever the transport under it does. A nest centres a workpiece that lands within its capture distance. | built: a fixture holds a workpiece once its middle is in its box; a nest is a transport without length and with a `capture` |

#### Joining and contents

| # | Rule | Status |
|---|---|---|
| K20 | A kind with `onto` joins a workpiece of that family when set down or dropped on it, and sinks `depth` into it: onto the middle (a lid), or anywhere on top with `free` (boxes on a pallet). It goes on only the right way round. | built: onto a body that lies upside down or on its side, or itself upside down, it lies flat on top, which is reported; a process does not fix it, and it keeps which way up it is when lifted off |
| K21 | Joining is recursive: a stack of any height, each part with its own id. A part off its place by more than its tolerance jams. The jam is reported, and the part stays where it is, tilted. It does not just fail to join. | built: within `tolerance` of the middle, or the middle by default; a jammed part leans 12° away from the middle, on the rim |
| K22 | A bond is resting (lifted off again by a tool), seated in a nest, fixed (by a process such as pressing or screwing), or contents. | built: resting, fixed (by `bond` or a process with `fixes`), jammed, inside, and lying the wrong way round (K20); a workpiece in a nest stands on the nest's transport |
| K23 | **Discrete contents.** Parts put into a cavity, such as coins, stack on its floor inside the profile and are seen there by sensors. | built: a part goes in where it fits through the narrowest of the inside, onto the floor or onto what is already in it |
| K24 | **Bulk contents.** An amount of a material, such as granulate, fills the cavity up from its floor. The level follows from the profile, and what is beyond the rim overflows. | built: a mark with a `volume` per unit fills the inside to the level that holds it, and what is beyond the rim is lost; a mark without one rises as before |
| K25 | **Emptying.** A workpiece tipped past the angle at which it spills pours its contents onto what is below, or they are lost. | built: a workpiece that tumbles or is turned by a tool past 90° pours its filling into a cup-shaped workpiece under its rim, or into a sink there, as the drain of a bin, or loses it, and what is in it or only rests on it falls off, lost unless into a sink |

#### Sensing

Every sensor is one or more rays from its origin. A ray meets the first surface of a workpiece or of a machine part (a solid), by its real shape. What the sensor gives depends on its kind:

| # | Kind | Gives | Status |
|---|---|---|---|
| K26 | Through-beam, fork | On while less light than its threshold gets through all that the beam crosses | built: workpieces and their loads by their outlines, the light each lets through multiplied, and machine parts (solids), which block it |
| K27 | Diffuse | On where the first surface hit sends back at least its threshold, the reflectivity of the body hit (a cap's, not its housing's) | built, also onto machine parts, with the solid's `reflectivity` |
| K28 | Retro-reflective | On while the beam to its reflector is unbroken | built, with `mirror` |
| K29 | Inductive | On while metal is within its range, the range scaled by the metal (steel 1, aluminium less) | built: the kind's `inductive` factor scales the range, and a solid can be `metal` |
| K30 | Capacitive | On while any material is within its range, also through a thin wall | built: by the outline of a body, as if its inside were full, and the `dielectric` of its kind or of what was filled in (`detect: capacitive`) |
| K31 | Colour | The colour of the first surface hit, matched against taught colours within a tolerance, as bits or a number | built: a `sensor` with `detect: colour`, its `colours` and `tolerance` |
| K32 | Distance | The distance to the first surface hit, as a value and a switching point. A cone of rays for an ultrasonic sensor | built: in any direction, onto workpieces, their loads, the level of their contents and machine parts; `cone` for an ultrasonic sensor |
| K33 | Light grid | One bit per beam, or how many are broken | built: `lightGrid`, with `beam1`…, `count` and `highest` |
| K34 | Weight | The mass of everything a transport or surface supports, contents included | built: a `scale` weighs what a transport carries, by the `mass` of kinds and marks |
| K35 | Identification | A code for the kind, or the workpiece's id, as a vision sensor or a barcode reader gives it | built: `codeReader`, the kind's `code`, else the id |
| K36 | RFID | Reads and writes the data a workpiece carries. The protocol of a real reader is a `program` device in Structured Text | built: `rfid` reads the words of a kind with a `tag` and writes `store` at `address` as `write` comes on; the words stay with the workpiece |
| K37 | Vacuum, pressure, end switches | From the tool or cylinder they sit on | built |

K38: a sensor sees everything that passes it, also what passes within one step. Sensor outputs can be values (distance, weight, code), not only bits. Status: built. A sensor sweeps the path each workpiece took within the step, and gives values for distance, weight, code, tag and the light grid.

#### Material flow

| # | Rule | Status |
|---|---|---|
| K39 | A source puts a new workpiece on a transport when there is room, by its input, by a time, or by hand, of a kind it is given or picks. | built: a `source` puts its `kinds` in turn or at random, by its input `put` or `every` few seconds, onto the transport at its origin or dropped from there, as a feeder drops a part into a cup; by hand still with `placeWorkpiece` |
| K40 | A sink takes away what reaches it and counts it by kind. | built: a `sink` takes away what comes into its box, resting or falling, and counts it, by kind for the app; by hand still with `clearTransport` |
| K41 | A process works on the workpiece under it after its time. It sets or adds a mark, adds contents, changes the kind (a blank becomes a cap), fixes a bond, or writes data. | built: marks, contents (as a mark, or parts a source drops), fixing bonds, pushing home over its time a load that stands proud until pressed (`press` of `onto`), never past the `tight` of the kind it is pressed into, with a limited cylinder that follows it down and says it is `pressing`, `becomes`, also by the kind it works on (`{kind}-marked`), and writing a `word` of the tag; with a `rate`, a process fills for as long as it is on, as a valve, so that a PLC can fill by weight |
| K42 | A vehicle is a module on a path joint (K1), which chooses its route at junctions by an input and keeps its distance through its own sensors. Its transports and sites carry what is put on it. | built: a site with a `path` is a track that leads on to its `next`, or its `branch`; a module with a `vehicle` placed on it drives along the tracks, forward and back, and all it has rides along, as part of it. The builder places modules on tracks. Choosing routes by a destination, rather than an input at each branch, is not built |

#### For the builder

| # | Rule | Status |
|---|---|---|
| K43 | Every transport shows which way it runs, and arrows show where it hands its workpieces on, also round a corner and with the condition of a branch. | built, with the edges of a transport with a width, and where a module that declares a point to hand workpieces on, as a guide or a gate, steers them off a side |
| K44 | Interaction points are derived from the devices, and a module can declare its own: where a workpiece is stopped, picked, set down, sensed, worked on and handed over. The builder shows them, so that modules can be lined up, and the station checks use them (a gripper that comes down where no workpiece can be). | built: derived for stops, end stops, grippers, pushers, branches, handovers, nests, fixtures, sensor beams, distance sensors and processes, and declared by a module with a `point` device of a kind. A point where workpieces are handed on, as where a steering gate or guide turns them off a belt, is checked to lie over another module's transport, and the builder's Fit puts that transport's middle under it. The other declared kinds are only shown; checks of the derived points: grippers and pushers. A gripper may come down onto a workpiece that stands on a transport, as a lid onto a cup, so it passes the check as high above a transport as the tallest kind and 40 mm more |

## Consequences

- **One geometry.** Shapes, rays, top surfaces, overlaps and cavities live in one place in `internal/sim`, and collisions, sensors, tools and joining all use it. `plant.go` was split by subject before the rules grow: actuators, transports, contact, grippers, workpieces, sensors, processes ([development.md](../development.md) has the map).
- **One format raise.** The new fields of these rules (such as `cup`, `width`, `steers` and `point`) came with one raise of the formats, once the rules had been tried on new stations: stations to 6, and modules, parts and workpiece sets to 3, which are now checked too. The app still reads the formats before, which the new ones only add to, so that projects keep opening, and an older app refuses the new files rather than misread them. A solid without a `label` is named after its module.
- **Tests per rule.** Each rule has a test of its own with neutral workpieces (shells and lids, boxes and pallets), as in `internal/sim/contact_test.go`. The reference collection's stations show the rules, as the lab does for the controls: the parcel sorting station those of step 4, as its pop-up transfer lifts parcels off the sorting belt, its pusher shoves them off one side and its swing arm steers them off the other, onto chutes just beside it (K7, K8, K9), the pallet loading station some of step 5, as its clamp holds the pallet while it is loaded and its gantry unloads it again, carton by carton off the stack (K15, K19), and the parcel sorting station's scanner gate those of step 6, as its code reader reads the label of each parcel (K35), and the pallet loading station's gantry those of step 7, as its suction frame is a module of its own that rides on the flange of the mast, and its axes ramp up to speed and brake in time (K3, K5), as does the parcel sorting station's encoder, by which its PLC tracks each parcel (K3), and the parcel sorting station those of step 8, as its feeder puts parcels onto the infeed belt at random while it is switched on, and the parcels are taken away and counted at the ends of the branch belt and the chutes (K39, K40), and the shuttle logistics station those of step 9, as three carts drive round a loop of tracks and keep their distance, take pallets and boxes off the infeed onto their roller decks and hand them on to the docks, where they are taken away, and the PLC sends each down the branch to its dock (K8, K39, K40, K42), and the dosing line those of filling and checking, as its filler pours juice into each cup for as long as its valves are open while a load cell weighs it (K24, K34, K41), its doser pushes tablets off a plate into the cup through a light grid that counts each (K23, K33), a capacitive sensor sees the juice through the wall of the cup and a colour sensor the lid on it (K30, K31), and its tipper turns rejects over a bin, which takes their lids and tablets and, down its drain, their juice (K25). A new rule comes with its own test in the same way.
- **Scale.** Contact and sensing look up candidates in a grid of the station instead of every pair of workpieces. Built: the workpieces are filed in cells over the floor each step, and a step of ten belts with about 570 workpieces and 60 light barriers takes about 2 ms instead of 31 ms (`BenchmarkAStep`).

## Known limits

- **Sideways only with a width.** A workpiece has a position across a transport, is steered by solids at an angle and goes over a side or a short gap only on a transport with a `width` (K8, K9). A transport where workpieces move or are steered across has one, as every belt of the built-in collections does. Fixed places, nests and stacks, where a tool sets a workpiece down at one spot, need none, and a workpiece on them sits on their middle line.
- **Checks of points.** A declared point where a module hands workpieces on is checked to lie over another module's transport. Points of the other kinds, declared or derived, are only shown, except that a gripper must come down and a pusher push out over a transport (K44). A check for another kind comes with the first module that needs it, so that it is shaped by a real case rather than raising false alarms.

## Building a new station or module

1. **Describe it with the primitives.** Give a module the physical dimensions it is built from as parameters (heights, offsets, where its feet are clamped), so a station can set it up the way the real one is screwed together.
2. **Where nothing fits, find the general rule.** Ask what makes the real machine behave so: a shape, a material, a support, a bond. Add that rule here as a new one, or widen one past a known limit, and build it in the engine with a test of its own that uses no station's parts. Never add a flag or a branch in the code for one station or module.
3. **Check it in the builder and in a run.** The marks and arrows show where workpieces go and where tools come down. A run with the soft PLC shows whether the sequence of the real station works. Collisions, jams and lost workpieces are named in the top bar.

## How it was built

The rules were built in this order, each step tried on the reference collection's stations and on a private collection of a real training system:

1. Merge the shape-aware distance sensor and suction cup (K14, K32), with a cup that will not seal on a loose load, and split `plant.go`.
2. Directions and interaction points in the builder (K43, K44).
3. Shapes per kind: diameter from the profile, collisions and beams by shape (K10, K26, K27), and the level of contents in a distance reading.
4. Transports in two dimensions: position across, highest support, handover by support (K7, K8, K9). With them, the reference collection's carton sorting station, which shows the rules, its modules built once on these.
5. The support tree: removable loads, bonds, nests, fixtures, jams, contents (K15, K16, K19, K21–K25).
6. Sensing by rays against workpieces and machine parts, and the new kinds (K26–K38).
7. Kinematics: sites on moving nodes, held workpieces in three dimensions, settling, valves, air, ramps, encoders, force limits (K1–K5, K12, K17).
8. Material flow: sources, sinks, processes that change kinds, data, vehicles, and the grid for scale (K39–K42).
9. Closing the gaps: turntables, lying on the side, vacuum that takes time to build (K7, K12, K14), vehicles that go back onto the track before, modules on a vehicle that are part of it, and tracks in the builder (K42).
10. Handing over by width: belts with a width cross short gaps either way, and round workpieces meet tilted boxes by their shapes (K8, K10).
11. Steering: solids steer up to their own angle (`steers`), workpieces slide along faces, step down onto lower surfaces and are taken over by a belt that runs away beyond a side (K8, K9), so that sorting gates and guides are solids rather than branches.
12. The format raise, with points that modules declare (K44), the builder's arrows where gates and guides steer workpieces off (K43), and widths for the reference conveyors.
