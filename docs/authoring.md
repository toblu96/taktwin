# Making collections, modules, stations and exercises

Everything Taktwin simulates is described in JSON files, so a new station or exercise needs no change to the app. This guide goes through the steps. [catalog/README.md](../catalog/README.md) describes every file and field, and the JSON Schemas in [schema/](../schema) give an editor completion and checks. The reference collection in [catalog/reference](../catalog/reference) is a complete, small example of each kind of file.

| What | Made with | Lives in |
|---|---|---|
| Module or accessory: a machine or what goes onto one | an editor, as JSON | a collection's `modules/<id>/` or `accessories/<id>/` |
| Workpieces, parts, materials, connector types | an editor, as JSON | a collection |
| Station: modules placed, cabled and wired | the app's **Simulation** in expert mode, edited, or an editor | a project, or a collection's `stations/<id>/` |
| Exercise: a task on a station and its check | an editor, as JSON | a collection's `exercises/<id>/`, or a project handed out as a file |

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

The installed app reads a folder in `collections/` of your folder the same way. After changing a file, **Settings › General › Reload** reads everything again, and the Library shows what does not load, with the reason. Give every file its schema for completion in an editor, such as `"$schema": "https://raw.githubusercontent.com/toblu96/taktwin/main/schema/module.schema.json"`.

Check the whole collection before you share it:

```sh
go run ./cmd/taktwin-cli -validate ~/work/bottling
```

To share it, zip the folder's contents into a `.taktwin` file and import that in **Settings › Collections**. A newer version with the same `id` replaces the installed one, so raise `version` with every change you hand out. Within a minor version, never remove or rename a module's pins or parameters, so that stations and exercises made with the older version keep loading.

## Modules

A module is something you could unscrew from where it stands: a conveyor, a magazine, a sensor. Start from the one in the reference collection closest to what you need:

| Example | Shows |
|---|---|
| [accessories/pallet-stop](../catalog/reference/accessories/pallet-stop/module.json) | A small actuator: a setting, a mount, a model, a cylinder-like device and its pins |
| [accessories/photo-sensor](../catalog/reference/accessories/photo-sensor/module.json) | A sensor that sees workpieces, with a threshold |
| [modules/pallet-conveyor](../catalog/reference/modules/pallet-conveyor/module.json) | A transport that carries workpieces, with sites to screw others onto |
| [modules/xyz-gantry](../catalog/reference/modules/xyz-gantry/module.json) | Axes that move to positions and ramp up to speed, and a site on a moving node: the flange under its mast |
| [accessories/suction-frame](../catalog/reference/accessories/suction-frame/module.json) | A gripper as a module of its own, screwed onto that flange, where it rides along |
| [modules/belt-conveyor](../catalog/reference/modules/belt-conveyor/module.json) | A transport with a width, which carries a workpiece wherever it is across it, and a site for an insert |
| [modules/pop-up-transfer](../catalog/reference/modules/pop-up-transfer/module.json) | A module set into another, which works by its own light barrier through a `logic` device, with no PLC |
| [modules/check-gate](../catalog/reference/modules/check-gate/module.json) | Sensors that give values: a light grid that measures how high a workpiece is, and a code reader, with lamps that show what they see |
| [modules/carton-feeder](../catalog/reference/modules/carton-feeder/module.json) | A `source` that puts workpieces of two kinds at random, on a clock made of a `logic` device, while its key switch is on; the belt conveyor's `takeAway` setting adds a `sink` at its end |
| [accessories/track-loop](../catalog/reference/accessories/track-loop/module.json) | A floor with tracks of lines and arcs that lead on to each other, and a branch to a siding |
| [modules/shuttle-cart](../catalog/reference/modules/shuttle-cart/module.json) | A `vehicle` that drives along the tracks by its own `logic`: it keeps its distance by a distance sensor, and waits where its sensor underneath sees a marker |
| [modules/shuttle-stop](../catalog/reference/modules/shuttle-stop/module.json) | A stop beside a track, with the marker the carts wait at, that loads a carton onto a cart through a `source` or takes it off through a `sink` |
| [modules/index-table](../catalog/reference/modules/index-table/module.json) | A dial on a revolute joint with eight nests (`capture`) that ride along, an `axis` that slows to creep speed through its motor controller's `factor`, an `encoder`, inductive sensors that see steel flags, and sites on the dial's rim and its fixed column for the stations around it |
| [modules/pick-place](../catalog/reference/modules/pick-place/module.json) | A suction cup with a lip (`cup`) and a vacuum that takes a moment (`buildUp`), on a `limited` cylinder that stops on what it meets, and declared `point`s, chosen by a setting with `when`, where it picks and sets down |
| [modules/housing-magazine](../catalog/reference/modules/housing-magazine/module.json) | A stack with a `pusher` that pushes the lowest workpiece out, and an ultrasonic sensor with a `cone` whose distance reaches the PLC as 0 to 10 V on an analogue pin |
| [modules/marking-laser](../catalog/reference/modules/marking-laser/module.json) | A `process` that turns a workpiece into another kind (`becomes`), with its `busy` and `done` states on pins |
| [modules/press](../catalog/reference/modules/press/module.json) | A cylinder on a 5/3-way valve with a closed centre and a force limit, a `logic` device that drives a `process` which `fixes` what only rested, and the ram's travel as an analogue signal |
| [modules/inspection](../catalog/reference/modules/inspection/module.json) | A laser distance sensor and a code reader, with a `logic` device that compares the code with a setting |
| [accessories/hub-ejector](../catalog/reference/accessories/hub-ejector/module.json) | A pusher without a stack, which pushes out whatever stands at the start of its path, here a nest of the dial, and a `handOn` point where it hands it on to a chute |
| [modules/carrier-conveyor](../catalog/reference/modules/carrier-conveyor/module.json) | An `rfid` head behind a controller of its own, a Structured Text `program` device that gives the PLC a parallel interface to read and write a tag |
| [modules/cup-conveyor](../catalog/reference/modules/cup-conveyor/module.json) | A narrow belt with a `width` and sites along both profiles for stops and sensors, whose end is open or, chosen with `when`, a bumper and a `sink` that counts what is taken off |
| [accessories/cup-separator](../catalog/reference/accessories/cup-separator/module.json) | Two fingers that are `solid`s on cylinders, one let go by a `logic` only once the other is in, so that cups queued against the first go one at a time |
| [modules/cup-filler](../catalog/reference/modules/cup-filler/module.json) | A weighing belt with a `scale`, a stop, and two `process`es with a `rate` that pour a mark with a `volume` into a cup for as long as their valves are open |
| [accessories/level-sensor](../catalog/reference/accessories/level-sensor/module.json) | A `capacitive` sensor that sees the juice through the wall of a cup by its `dielectric`, but not the plastic |
| [modules/lid-placer](../catalog/reference/modules/lid-placer/module.json) | A suction cup on an arm that a cylinder turns through 180° on a `revolute` joint inside a lifting one, and a lid magazine whose slider is a `pusher`; lids join cups with `onto` |
| [accessories/colour-sensor](../catalog/reference/accessories/colour-sensor/module.json) | A `colour` sensor taught three colours, one output each |
| [modules/lid-press](../catalog/reference/modules/lid-press/module.json) | A `limited` cylinder that stops on the lid and a `process` with `fixes` that snaps it on |
| [accessories/reject-gate](../catalog/reference/accessories/reject-gate/module.json) | A blade on a `revolute` joint, a `solid` that steers cups across a belt with a width, and a declared `handOn` point where they leave it |
| [accessories/reject-lane](../catalog/reference/accessories/reject-lane/module.json) | A transport with a width that gravity moves, beside a belt, which takes the cups that leave the belt's side |

Build a module in this order, and look at it in the Library after each step. The Library shows it on its own, with its settings, and lets you switch its inputs by hand.

1. **Settings** (`parameters`): sizes and speeds as named numbers. A setting with a `label` is one people can change: give it a `kind` (`build` or `physics`), a `description` of what it does, and its limits (`min` and `max`, or `options`). A test holds the app's own collection to this; do the same in yours.
2. **Model** (`model`): the 3D shape as a tree of named nodes, from boxes, cylinders and extrusions with sizes taken from the settings. Build it from functional values only, never from a manufacturer's meshes or drawings traced.
3. **Movement** (`joints`) and **working parts** (`devices`): cylinders, axes, grippers, sensors and lamps, each with the states the station's PLC reads and the inputs it drives.
4. **Workpieces** (`transport`): the paths that carry them, and where they are handed over.
5. **Terminal** (`terminal`): the connectors and pins, and which device each pin belongs to.
6. **Mounting** (`mounts`, `sites`, `role`): where it is screwed down and what can be screwed onto it, so that the builder can place it.

If the engine has no primitive for what the module does, a module can bring a controller of its own as a `program` device in Structured Text (see [Programs](../catalog/README.md#programs)). A mechanism that even that cannot describe needs a new primitive in the engine. That is a change to the app, made for every station, never code for one module.

## Stations

The easiest way is the app itself:

1. Switch on **Settings › General › Experimental › Expert mode**. **Projects › New project › Empty** then opens an empty station of a collection, edited. Or start a project on a station that is close to what you want, and switch the top bar to editing, which makes a copy that the project keeps.
2. Pick modules on the left and put them down on the lines that light up. Move them with the arrows, and set their settings on the right. **Problems**, in the panel below, lists what does not fit together.
3. **Wiring** shows the cables from the PLC to the I/O terminals, and the name the PLC knows each signal by.
4. Switching editing off runs it. **I/O test** in the top bar switches outputs by hand.

The project keeps the station as `station.json` in its file, a zip (**Show in folder** in the project's card menu). To make it part of a collection, copy that file out of it to the collection's `stations/<id>/station.json` and give it that `id`. A station can come with:

- **an example program** for its PLC, in `programs/<station>/<plc>/` of the collection, which the programming tool offers to load. It holds the files that differ from the tool's new project, such as `StepChain.st`, and may add files of its own, as the assembly cell's function block for its pick and place units;
- **about.md**, how the station works, beside its `station.json`.

How a PLC is connected to a particular controller, such as the OPC UA variables of one CODESYS project, a FluidSIM circuit, or a PLC program written for another wiring, is set up in a project and shared with it. Switch on **Connect when the project opens** in the PLC's panel before **Hand out…**, and the students' copies connect as they open. A collection's `connections/` holds kinds of connection that fit any station, which name no station.

## Exercises

An exercise is a task on a station and the check of a run of it, line by line, as a grading sheet does. [exercises/load-a-pallet](../catalog/reference/exercises/load-a-pallet/exercise.json) is a complete example. Put an exercise into `exercises/<id>/exercise.json` of a collection, with:

- `station`, the station it is for;
- `rules`, saying where each kind of workpiece belongs at the end;
- `steps`, which place workpieces, press buttons, wait, and check expressions over the PLC's signals and the station's states, each check a line of the result;
- `changes`, when the exercise sets the station up its own way, such as signals on other pins of a terminal;
- an `instructions.md` beside it: the task in Markdown, which the app shows under the exercise.

Try it from the app: **New project › Exercise**, connect a PLC that solves it, such as the soft PLC with a program you trust, and press **Check**. A check runs on the wall clock, so a check of a long cycle takes as long as the cycle. Make sure it passes with a good program and fails with a wrong one before you hand it out.

To hand it out:

- **as one file:** **Hand out…** on the project on the exercise writes a `.taktwin-project` with the station and the exercise, the instructions, how the PLCs are connected and the collections the project carries, so students need nothing installed. Your programs go along only if you choose so. Students open it by double-clicking it, and can put it back as it was handed out.
- **with a collection:** exercises in a collection show under **New project › Exercise** wherever the collection is installed.

## Before sharing

- `taktwin-cli -validate` passes, and **Problems** is empty while the station is edited.
- Every check passes with a good program.
- `version` in `collection.json` is raised.
- Files for this repository name no particular vendor's training system: `catalog/public_test.go` refuses them. Such stations belong in a collection of their own.
