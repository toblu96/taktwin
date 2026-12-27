# Making collections, modules, stations and exercises

Everything Taktwin simulates is described in JSON files, so a new station or exercise needs no change to the app. This guide goes through the steps. [catalog/README.md](../catalog/README.md) describes every file and field, and the JSON Schemas in [schema/](../schema) give an editor completion and checks. The reference collection in [catalog/reference](../catalog/reference) is a complete, small example of each kind of file.

| What | Made with | Lives in |
|---|---|---|
| Module or accessory: a machine or what goes onto one | an editor, as JSON | a collection's `modules/<id>/` or `accessories/<id>/` |
| Workpieces, parts, materials, connector types | an editor, as JSON | a collection |
| Station: modules placed, cabled and wired | the app's **Simulation** in expert mode, edited, or an editor | a project, or a collection's `stations/<id>/` |
| Exercise: a task on a station and its check | the app's **Exercise** view in expert mode, or an editor, as JSON | a project handed out as a file, or a collection's `exercises/<id>/` |

## A collection to work in

A collection is a folder with a `collection.json` at its root:

```json
{
  "id": "bottling",
  "name": "Bottling line",
  "version": "0.1.0",
  "description": "Stations that fill and cap glass bottles.",
  "station": "filler",
  "workpieces": "bottles"
}
```

`station` is the station the start page offers as an example, and `workpieces` are what a new station and a module tried out on its own work with. Next to it go the folders `modules/`, `accessories/`, `parts/`, `workpieces/`, `stations/`, `exercises/`, `programs/` and `connections/`, as far as the collection has them. A collection may use everything of the built-in base, such as its connector types and materials, and the modules of collections installed beside it.

While you work on it, let the app read the folder as it is:

```sh
TAKTWIN_COLLECTIONS=~/work/bottling wails3 dev
```

The installed app reads a folder in `collections/` of your folder the same way. After changing a module's file, **Reload** on its page in the Library reads it again. **Settings › General › Reload** does so for everything, the open station too, and the Library shows what does not load, with the reason. Give every file its schema for completion in an editor, such as `"$schema": "https://raw.githubusercontent.com/toblu96/taktwin/main/schema/module.schema.json"`.

Check the whole collection before you share it:

```sh
go run ./cmd/taktwin-cli -validate ~/work/bottling
```

To share it, zip the folder's contents into a `.taktwin` file and import that in **Settings › Collections**. A newer version with the same `id` replaces the installed one, so raise `version` with every change you hand out. Within a minor version, never remove or rename a module's pins or parameters, so that stations and exercises made with the older version keep loading. A project whose station was changed keeps its own copy of the station, and its update fails on a parameter the newer version no longer has.

When a version uses what only a newer Taktwin reads, such as a new file format, add `"app"` with that version, such as `"app": "0.5.0"`, and tell everyone to update the app together with the collection. An older app then refuses the collection instead of replacing the version that works. The app also loads everything in a collection before installing it, and keeps the installed version if something does not load.

## Modules

A module is something you could unscrew from where it stands: a conveyor, a magazine, a sensor. Start from the one in the reference collection closest to what you need:

| Example | Shows |
|---|---|
| [accessories/pallet-stop](../catalog/reference/accessories/pallet-stop/module.json) | A small actuator: a setting, a mount, a model, a cylinder-like device and its pins |
| [accessories/photo-sensor](../catalog/reference/accessories/photo-sensor/module.json) | A sensor that sees workpieces, with a threshold |
| [modules/pallet-conveyor](../catalog/reference/modules/pallet-conveyor/module.json) | A transport that carries workpieces, with sites to screw others onto. Its `open` setting leaves the bumper off, so that it hands loads on at its end, and `takeAway` adds a `sink` there |
| [modules/xyz-gantry](../catalog/reference/modules/xyz-gantry/module.json) | Axes that move to positions and ramp up to speed, and a site on a moving node: the flange under its mast |
| [accessories/suction-frame](../catalog/reference/accessories/suction-frame/module.json) | A gripper as a module of its own, screwed onto that flange, where it rides along |
| [modules/belt-conveyor](../catalog/reference/modules/belt-conveyor/module.json) | A transport with a width, which carries a workpiece wherever it is across it, and a site for an insert. Settings with `when` choose whether it runs by itself or by the PLC through a `motorController`, and add an `encoder` and its pins. A section of narrow belts, for a pop-up transfer's rollers to rise between, is drawn by nodes with `when` |
| [modules/pop-up-transfer](../catalog/reference/modules/pop-up-transfer/module.json) | A module set into another, which works by its own light barrier through a `logic` device, with no PLC, or is switched by the PLC instead: its light barrier and `logic` have a `when`, and so do the pins that take their place |
| [modules/scanner-gate](../catalog/reference/modules/scanner-gate/module.json) | A code reader whose value `logic` devices turn into bits for the PLC, and a light barrier that says a parcel is under it, so that a label it cannot read shows |
| [modules/swing-arm](../catalog/reference/modules/swing-arm/module.json) | A `solid` on a revolute joint that steers workpieces off a belt as it swings across it, and a setting worked out from others (`length`) |
| [modules/check-gate](../catalog/reference/modules/check-gate/module.json) | Sensors that give values: a light grid that measures how high a workpiece is, and a code reader, with lamps that show what they see |
| [modules/carton-feeder](../catalog/reference/modules/carton-feeder/module.json) | A `source` that puts workpieces at random, on a clock made of a `logic` device, while its key switch is on. A setting with `options` chooses which kinds, by sources with `when`, and their `gap` leaves room between pallets for a stop further on to part them; the belt conveyor's `takeAway` setting adds a `sink` at its end |
| [accessories/track-loop](../catalog/reference/accessories/track-loop/module.json) | A floor with tracks of lines and arcs that lead on to each other, and a branch to a second, outer straight, by arcs that turn both ways |
| [modules/shuttle-cart](../catalog/reference/modules/shuttle-cart/module.json) | A `vehicle` with a roller deck, a driven transport that rides along and hands loads over to and from conveyors at its sides. It keeps its distance by its own distance sensor, and its PLC reads the markers on the floor through two sensors underneath. Its I/O goes over a radio connector, `switched` so that an emergency stop cuts it |
| [accessories/floor-marker](../catalog/reference/accessories/floor-marker/module.json) | Reflective plates on a track, in the middle or at one side, chosen by a setting, that a cart's sensors underneath see as it passes |
| [accessories/radio-gateway](../catalog/reference/accessories/radio-gateway/module.json) | A module that only passes signals on: `bridges` join each radio connector to a cable connector for the cabinet |
| [modules/index-table](../catalog/reference/modules/index-table/module.json) | A dial on a revolute joint with eight nests (`capture`) that ride along, an `axis` that slows to creep speed through its motor controller's `factor`, an `encoder`, inductive sensors that see steel flags, and sites on the dial's rim and its fixed column for the stations around it |
| [modules/pick-place](../catalog/reference/modules/pick-place/module.json) | A suction cup with a lip (`cup`) and a vacuum that takes a moment (`buildUp`), on a `limited` cylinder that stops on what it meets, and declared `point`s, chosen by a setting with `when`, where it picks and sets down. With `turn`, nodes, joints, devices and pins with `when` swap the cup for jaws whose pads turn a part over between them, on a revolute joint through its middle |
| [modules/housing-magazine](../catalog/reference/modules/housing-magazine/module.json) | A stack with a `pusher` that pushes the lowest workpiece out, and an ultrasonic sensor with a `cone` whose distance reaches the PLC as 0 to 10 V on an analogue pin. A diffuse sensor under the middle of the place sees a housing's closed bottom, or looks into its bore when it lies upside down |
| [modules/bushing-feeder](../catalog/reference/modules/bushing-feeder/module.json) | A `source` that hands on a bushing whenever there is room on the track, and an inductive sensor (`metal`) in the side rail, whose range brass scales down by its kind's `inductive` |
| [modules/marking-laser](../catalog/reference/modules/marking-laser/module.json) | A `process` that turns a workpiece into another kind (`becomes`), with its `busy` and `done` states on pins |
| [modules/press](../catalog/reference/modules/press/module.json) | A cylinder on a 5/3-way valve with a closed centre and a force limit, a `logic` device that drives a `process` from the ram's `pressing`, which pushes home and `fixes` the bushing that stood proud, and the ram's travel as an analogue signal |
| [modules/inspection](../catalog/reference/modules/inspection/module.json) | A laser distance sensor and a code reader, with a `logic` device that compares the code with a setting |
| [accessories/hub-ejector](../catalog/reference/accessories/hub-ejector/module.json) | A pusher without a stack, which pushes out whatever stands at the start of its path, here a nest of the dial, and a `handOn` point where it hands it on to a chute |
| [modules/carrier-conveyor](../catalog/reference/modules/carrier-conveyor/module.json) | An `rfid` head behind a controller of its own, a Structured Text `program` device that gives the PLC a parallel interface to read and write a tag |
| [modules/cup-conveyor](../catalog/reference/modules/cup-conveyor/module.json) | A narrow belt with a `width` and sites along both profiles for stops and sensors, whose end is open or, chosen with `when`, a bumper and a `sink` that counts what is taken off |
| [accessories/cup-separator](../catalog/reference/accessories/cup-separator/module.json) | Two fingers that are `solid`s on cylinders, one let go by a `logic` only once the other is in, so that cups queued against the first go one at a time |
| [modules/cup-filler](../catalog/reference/modules/cup-filler/module.json) | A weighing belt with a `scale`, a stop, and two `process`es with a `rate` that pour a mark with a `volume` into a cup for as long as their valves are open |
| [accessories/tablet-doser](../catalog/reference/accessories/tablet-doser/module.json) | A tube magazine whose slider is a `pusher` onto an `open` plate, so that the tablet it pushes off drops into the cup below, through a `lightGrid` whose pulse a `logic` with an `offDelay` stretches for the PLC |
| [accessories/level-sensor](../catalog/reference/accessories/level-sensor/module.json) | A `capacitive` sensor that sees the juice through the wall of a cup by its `dielectric`, but not the plastic |
| [modules/lid-placer](../catalog/reference/modules/lid-placer/module.json) | A suction cup on an arm that a cylinder turns through 180° on a `revolute` joint inside a lifting one, and a lid magazine whose slider is a `pusher`; lids join cups with `onto` |
| [accessories/colour-sensor](../catalog/reference/accessories/colour-sensor/module.json) | A `colour` sensor taught three colours, one output each |
| [accessories/reject-gate](../catalog/reference/accessories/reject-gate/module.json) | A blade on a `revolute` joint, a `solid` that steers cups across a belt with a width, and a declared `handOn` point where they leave it |
| [accessories/reject-lane](../catalog/reference/accessories/reject-lane/module.json) | A transport with a width that gravity moves, beside a belt, which takes the cups that leave the belt's side; with its end open, chosen with `when`, it drops them onto a chute below, and with a curve, a level `arc` joined to it by a `continue` link, it hands them on to a slide at the same height |
| [modules/roller-chute](../catalog/reference/modules/roller-chute/module.json) | Two `mounts`, one onto the floor and one onto a machine table, the first that fits being used; on the table, turned by 180°, it brings rejects back along a line |
| [modules/cup-tipper](../catalog/reference/modules/cup-tipper/module.json) | A positioning `axis` with three `targets`, a `limited` lift, jaws whose pads turn a cup over on `revolute` joints, and a bin whose `sink` takes what falls out and, as a drain, what pours out of the cup |

Build a module in this order, and look at it in the Library after each step. The Library shows it on its own, with its settings, and lets you switch its inputs by hand.

1. **Settings** (`parameters`): sizes and speeds as named numbers. A setting with a `label` is one people can change: give it a `kind` (`build` or `physics`), a `description` of what it does, and its limits (`min` and `max`, or `options`). A test holds the app's own collection to this; do the same in yours.
2. **Model** (`model`): the 3D shape as a tree of named nodes, from boxes, cylinders and extrusions with sizes taken from the settings. Build it from functional values only, never from a manufacturer's meshes or drawings traced. Let every part touch what holds it, a sensor its bracket and a motor its gearbox, and make a piston rod long enough to stay in its cylinder when it is out. A test holds the app's own stations to this: nothing in them may hang in the air, at rest or with everything that slides at the end of its way.
3. **Movement** (`joints`) and **working parts** (`devices`): cylinders, axes, grippers, sensors and lamps, each with the states the station's PLC reads and the inputs it drives.
4. **Workpieces** (`transport`): the paths that carry them, and where they are handed over.
5. **Terminal** (`terminal`): the connectors and pins, and which device each pin belongs to.
6. **Mounting** (`mounts`, `sites`, `role`): where it is screwed down and what can be screwed onto it, so that the builder can place it.

The module's help comes by itself: the app runs the module, tries its signals and workpieces, and makes tables, timing diagrams and examples from what it saw (see [The help of a module](user-guide.md#the-help-of-a-module)). Three things in the file make it read well:

- a `label` on each device that moves something, such as `"label": "Ram"`, which names its page. Without one it is called after the contained module it is in, or by what it is, such as Cylinder;
- a `function` on each pin that says what the signal is for, such as "Ram up at the top". A pin without one is not in the help;
- wires of the module's own (a connector of type `wires`) with short pin names, such as `down` and `top`, which the tables and diagrams show in the Library.

Look at the help in the Library as you go: a table that says something else than you meant shows a mistake in the devices or the wiring.

### Writing help of your own

The app sees what a module does, but not what it is for. It cannot know that three bits are the level of a rack, or that an axis is homed before its first order. Write that in the module's `help`:

```json
"format": 4,
"help": {
  "tables": [
    {
      "title": "Level to take from",
      "signals": ["code1", "code0"],
      "rows": { "00": "level 1", "01": "level 2", "1-": "level 3" }
    }
  ],
  "notes": ["Home it first, or it takes no order. {homed} says when it is."],
  "examples": [
    {
      "name": "Take a box out of level 2",
      "steps": [
        { "place": { "on": "level2", "kind": "box" } },
        { "say": "Home it first", "set": { "home": true }, "until": { "homed": true } },
        { "say": "Choose level 2", "set": { "home": false, "code0": true }, "for": 0.5 },
        { "say": "Start, and wait until it is done", "set": { "start": true }, "until": { "done": true } }
      ]
    }
  ]
}
```

- A **table** says what signals mean together: a digit for each, `0`, `1`, or `-` where it makes no difference.
- A **note** is a sentence that is good to know. A signal in braces shows by the name it has in the student's program.
- An **example** is what a student should be able to do with the module. You write the steps; the app runs them, and makes the timing diagram, **Show me** and the program from what happened. Each step may put a workpiece on, switches signals, and waits: `until` a signal is as it should be, and then `for` some seconds. What it `say`s shows while the example plays, and is the comment in the program. Where the module has nothing for a workpiece to stand on, as a gripper that takes parts from its neighbour, put it `at` a place: `{ "place": { "at": ["stroke", 0, 160], "kind": "bushing" } }`. An `at` without a `kind` is a free place to set one down. A module that works in several ways has an example for each, with the settings it is for: `"when": "!unload"`.

Each lands on the page of the part whose signals it names, in the place of the app's own table or diagram there. What is about several parts at once gets a page called **Together**, which is the first to open. All the fields are in [help](../catalog/README.md#help).

Work with the module open in the Library: change the file, press **Reload**, press **Show me**. A mistake leaves out only the table or example it is in, and the module still works. The Library says what is wrong above the help, such as *Step 3 waits for processing, which never came on. error came on instead.* Students do not see these messages in a station. After someone changes a setting in the Library, an example that does not run with it is only said to be not for these settings. An example is therefore a test of the module too: when a later change breaks it, `-validate` fails.

The module's `description` stands above its help. Start it with one short sentence that says what the module does, such as *Presses a bushing into the housing in a nest of an index table.* How it is built comes after it: the Library shows two lines, and the rest behind **More**.

Write only what the app cannot find out. Two or three notes and one good example help more than a page of text.

If the engine has no primitive for what the module does, a module can bring a controller of its own as a `program` device in Structured Text (see [Programs](../catalog/README.md#programs)). A mechanism that even that cannot describe needs a new primitive in the engine. That is a change to the app, made for every station, never code for one module.

## Stations

The easiest way is the app itself:

1. Switch on **Settings › General › Experimental › Expert mode**. **Projects › New project › Empty** then opens an empty station of a collection, edited. Or start a project on a station that is close to what you want, and switch on **Edit** in the top bar, which makes a copy that the project keeps.
2. Pick modules on the left and put them down on the lines that light up. Move them with the arrows, and set their settings on the right. **Problems**, in the panel below, lists what does not fit together.
3. **Workpieces** on the left says which workpieces each place offers while the station runs, the right way up or upside down, under which name, and whether a button empties it. A module put in offers all it takes, the right way up.
4. **Wiring** shows the cables from the PLC to the I/O terminals, and the name the PLC knows each signal by.
5. Switching **Edit** off runs it. **I/O test** in the top bar switches outputs by hand.

The project keeps the station as `station.json` in its file, a zip (**Show in folder** in the project's card menu). To make it part of a collection, copy that file out of it to the collection's `stations/<id>/station.json` and give it that `id`. A station can come with:

- **an example program** for its PLC, in `programs/<station>/<plc>/` of the collection, which the programming tool offers to load in place of the PLC's program. It holds all its files, such as `PLC_PRG.st`, and may add others, as the assembly cell's function block for its pick and place units, with `project.json` for its task: `{"programs": ["PLC_PRG"], "cycle": "T#20ms", "step": "PLC_PRG.currentStep"}`. Without `io` in it, its I/O list has the names the station suggests for its signals (`variable` in `plc.signals`); with `io`, the names it gives by address, as `{"%IX0.0": "palletIn"}`. An example without `project.json` was written for the template before the I/O list, with `StepChain.st`, and gets that template around it: `Bits.st`, `GVL.st`, `IO_Mapping.st`, `StepHandler.st` and `PLC_PRG.st`, so that collections made for Taktwin 0.5 still work. A collection whose example programs have `project.json` needs Taktwin 0.6 (`app` in its `collection.json`);
- **about.md**, how the station works, beside its `station.json`.

How a PLC is connected to a particular controller, such as the OPC UA variables of one CODESYS project, a FluidSIM circuit, or a PLC program written for another wiring, is set up in a project and shared with it. Switch on **Connect when the project opens** in the PLC's panel before **Hand out…**, and the students' copies connect as they open. A collection's `connections/` holds kinds of connection that fit any station, which name no station.

## Exercises

An exercise is a task on a station and the check of a run of it, line by line, as a grading sheet does. The quickest way to write one is in the app: switch on expert mode, open a project on the station, choose **New exercise…** in the menu beside its name, and write the task, instructions, rules, conditions and steps in **Exercise**, edited, with the station running beside it ([the user guide](user-guide.md#writing-an-exercise) goes through it). The project file is then the exercise, ready to hand out; its `exercise.json` and `instructions.md` are the same files a collection holds.

[exercises/load-a-pallet](../catalog/reference/exercises/load-a-pallet/exercise.json) is a complete example. To put an exercise into a collection, write `exercises/<id>/exercise.json` with:

- `station`, the station it is for;
- `rules`, saying where each kind of workpiece belongs at the end. A rule has no name: a workpiece follows the first rule it fits, and steps read the rules as a whole, through `rules()` in a line, `take` and `{place}` in a repeat. [exercises/sort-parcels-by-rules](../catalog/reference/exercises/sort-parcels-by-rules/exercise.json) uses all three;
- `steps`, which place workpieces, press buttons, wait, and check expressions over the PLC's signals and the station's states, each check a line of the result;
- `changes`, when the exercise sets the station up its own way, such as signals on other pins of a terminal, or `placing` with only the workpieces the task needs, as housings with their opening up and no caps. The app does not write them: an exercise written in the app changes its own copy of the station instead;
- `unlocks`, the parts of the station students may change: pins of I/O terminals, cables, names of signals and settings of modules. The app writes them from the locks in **Wiring** and **Simulation** ([the user guide](user-guide.md#opening-parts-to-students) says how), and folds `changes` into the station first;
- `noMentor`, for a test: students get no help from the mentor while the exercise is open;
- an `instructions.md` beside it: the task in Markdown, which the app shows under the exercise.

With a `lesson`, the file is a lesson instead: steps that tick themselves off, each with a program beside it. The app shows it under **New project › Lesson**, and it has no check. Lessons are written by hand for now: [exercises/flashing-light](../catalog/reference/exercises/flashing-light/exercise.json) is a complete example, and [the format](../catalog/README.md#lessons) lists the fields. Give each step one new thing, say why before what, start with a program that runs, and leave the last step to be done alone.

Try it from the app: **New project › Exercise**, connect a PLC that solves it, such as the soft PLC with a program you trust, and press **Check**. With the soft PLC, set the speed to 5× for a long cycle: the PLC runs as fast as the station, so the result is the same at every speed. With a PLC outside the app a check runs at 1× and takes as long as the cycle. Its times, `wait`, `within` and `for`, are the station's: they stand still while the station is paused. Make sure it passes with a good program and fails with a wrong one before you hand it out. Where the exercise opens parts of the station, the check runs on what students made of them: a line that names `in.B3` finds B3 at whatever input it is wired to, and a signal named by students is found by their name, so name the ones a line counts on yourself, or keep their names locked. An exercise written in the app keeps the good program as its [solution](user-guide.md#the-start-and-the-solution), which is checked again whenever the exercise is handed out, beside the start that students get: an empty program, or one with a fault to find. **Compare** in the programming tool shows the two side by side.

To hand it out:

- **as one file:** **Hand out…** on the project on the exercise writes a `.taktwin-project` with the station and the exercise, the instructions, how the PLCs are connected and the collections the project carries, so students need nothing installed. Your programs go along only if you choose so. Students open it by double-clicking it, and can put it back as it was handed out.
- **with a collection:** exercises in a collection show under **New project › Exercise** wherever the collection is installed.

## Before sharing

- `taktwin-cli -validate` passes, and **Problems** is empty while the station is edited. It loads every station and module, runs the examples in the modules' help, and names every field that Taktwin does not know, such as a misspelt one.
- A collection with `help` in a module has `app` in its `collection.json`, as Taktwin 0.6.0 and older do not read module format 4.
- Every check passes with a good program.
- `version` in `collection.json` is raised.
- Files for this repository name no particular vendor's training system: `catalog/public_test.go` refuses them. Such stations belong in a collection of their own.
