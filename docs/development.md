# Development

You need Go 1.27+, a current Node LTS and the [Wails v3 CLI](https://v3.wails.io/).

```sh
wails3 dev          # run the app with hot reload
wails3 task build   # build a native binary into bin/
```

## Checks

```sh
go test ./internal/... ./cmd/... ./catalog/...   # engine, builder, the reference station and the file formats
(cd st && go test ./...)                         # the Structured Text compiler, a module of its own
go run ./cmd/taktwin-cli -validate my.taktwin    # or a folder: its stations, its modules and their help
go run ./cmd/taktwin-schema                      # writes schema/ from the Go types
go run ./cmd/taktwin-licences                    # writes licences/, after the Go modules changed
```

The app's own package embeds the built frontend, so `go test ./...` from the root needs `frontend/dist` first; the packages above do not.

```sh
cd frontend
npx vue-tsc --noEmit                              # types
npx vite build                                    # frontend/dist
npm run fmt:check                                 # formatting with oxfmt, as .oxfmtrc.json says (npm run fmt fixes it)
npm run lint                                      # oxlint; warnings fail it
```

After changing the methods or types of a Go service, regenerate the frontend's bindings with `wails3 generate bindings -clean=true -ts -i` and commit them with the change. After changing the Go types of a file format, run `go run ./cmd/taktwin-schema` and commit `schema/`. After changing the Go modules, a test says when `go run ./cmd/taktwin-licences` has to write `licences/` again; the frontend's build finds the licences of the packages in its bundle by itself.

A collection of stations of a particular training system lives in a private repository with its own tests. Those tests use the app's internal packages, so its script copies them into a checkout of this repository and runs them there. When a service changes, run them as well, and update them in that repository on a branch of the same name.

### Seeing it work

Tests do not show whether a page works. `go build -tags server` builds the app in Wails' server mode, which serves the real frontend and services over HTTP at `WAILS_SERVER_PORT`. Run it with `TAKTWIN_HOME` and `TAKTWIN_CONFIG` set to temporary folders, and drive it with a headless Chromium through the DevTools protocol, looking at screenshots. Where the app would open the system's file picker, the page asks for a path instead, so a script can go through everything. Server mode has no menus, file drops or file associations, so check those, and the file pickers themselves, in the real app.

## How it fits together

| Path | What it does |
|---|---|
| `catalog/` | The app's own models, built in. `base/` holds what every collection can use and is always there; `reference/` is the app's own collection. See [catalog/README.md](../catalog/README.md) |
| `schema/` | JSON Schemas of the files of a collection, generated from the Go types |
| `internal/model` | Loads and validates model files, and resolves them into numbers |
| `internal/fields` | Finds the fields of a JSON file that this version does not know, and keeps them when the file is written again |
| `internal/sim` | Runs any resolved station by the kinematic rules of [ADR 0003](adr/0003-kinematic-rules.md), from a small set of device and transport primitives, and the controllers modules bring. `plant.go` has the plant, its step and what the app calls; `actuators.go` cylinders, motors, axes and logic; `transport.go` workpieces on transports, handing on and falling; `contact.go` what stops a move and collisions; `grippers.go` jaws, suction cups and magnets; `workpiece.go` where a workpiece is, its shape and joining; `sensors.go`, `process.go`, `program.go`; `shape.go` footprints and profiles; `marks.go` and `check.go` what the builder shows and checks |
| `internal/modhelp` | The help of a module: runs it on its own, tries its signals together and records what it does. `parts.go` sorts the signals to what they move or watch, `moves.go` tells of cylinders, belts and turntables, `positions.go` of axes with fixed positions, `sensors.go` of what a sensor sees. `written.go` checks what a module's author wrote in its `help`, runs the examples and writes their programs. Its texts name a signal by its pin, as `{W.down}`, and the page puts the name in |
| `internal/lookback` | The last steps of a check that failed, for the mentor. `recorder.go` records the station ten times a second while it is checked, the changes of its signals, and the steps of the program (`engine.Recorder`, `plcprog.Watcher`); `chart.go` finds the step chains in the program's text, each a `CASE` over a variable its own steps set, which `chains.go` gives to the lessons and the review; `tell.go` says what was measured of each step, and `part.go` goes back from a part to its outputs. It never says what the mistake is, but for two cases that are certain |
| `internal/plcio` | The PLC image, its addresses, and the `Controller` interface |
| `internal/softplc` | The PLC used while none is connected, which keeps every output off |
| `internal/engine` | Fixed 2 ms simulation clock that couples station and PLC, with no UI dependency. The soft PLCs are scanned in step with the station (`plcio.Follower`), so a slow computer slows both down together; a PLC outside the app stays on the wall clock. The speed makes both faster. During a check (`BeginCheck`) the check moves the station itself. `Snapshot.Reaches` says how fast the station runs when the computer cannot keep up |
| `internal/exercise` | Checks a station against an exercise file line by line, in the app or in tests |
| `internal/lesson` | Whether a step of a lesson is done, and what is missing: `source.go` reads what a program declares, calls and sets, `lesson.go` runs it on a station of its own and measures what it does. Nothing in it knows a particular lesson, block or signal |
| `internal/review` | What would make a program easier to read and to change, by rules that hold for any program, the most useful first. It says nothing of whether the program works. The app's own example programs give it nothing to say, which a test in `internal/simapp` checks |
| `internal/link` | Couples a PLC of a station to a controller through a connection and a driver, implementing the `Controller` interface; no protocol of its own. See [ADR 0001](adr/0001-signals-mapping-and-connection-drivers.md) |
| `internal/link/opcua` | The OPC UA driver: a client of any server |
| `internal/opcsim` | An OPC UA server around any controller, the soft PLC's |
| `st/` | Structured Text compiler and runtime, a Go module of its own with no dependencies. See [st/README.md](../st/README.md) |
| `internal/plcprog` | A PLC's ST project in your folder, and the soft PLC that runs it behind an OPC UA server |
| `internal/simapp` | The Wails services the frontend calls: the simulation and its projects (`service.go`, `projects.go`), saving a project file in place (`document.go`), the list of files opened (`recent.go`), a project's original and handing it out (`original.go`), project files and exercise checks (`exercisefile.go`, `exercises.go`), the look of the app's windows (`window.go`), updates (`update.go`) and where they come from (`releases.go`), the builder (`builder.go`, `wiring.go`), the library and collections (`library.go`, `collections.go`), connections (`connections.go`, `editor.go`), the programming tool (`programs.go`), settings and updates |
| `internal/version` | The app's version; `scripts/set-version.sh` changes it with the build files |
| `frontend/src` | The Vue app. `router.ts` says where the app is (projects, the open project simulated or built, library, settings) and guards those pages |
| `frontend/src/state` | What pages and components share, as plain modules with refs: `sim.ts` holds the open project, `builder.ts` the station being built, `update.ts` the updates; `ask.ts` asks in the app's own modal, `window.ts` says how the window is framed |
| `frontend/src/ui` | The general controls on UI SDK and the design tokens (`theme.css`). They know nothing of Taktwin, and the linter keeps it so; `lab.html` shows them. See [AGENTS.md](../AGENTS.md#the-ui) |
| `frontend/src/pages`, `frontend/src/components` | The pages, and the app's own parts in a folder for each area (`shell`, `settings`, `project`, `station`, `simulation`, `builder`, `wiring`, `plc`, `io`, `exercise`, `lesson`, `help`, `mentor`, `library`): `ProjectsPage`; an open project's views, `ProjectWindow` for the simulation (`SimulationSide`, `ContextPanel` with a PLC's `PlcConnection`, and `ConnectionEditor` for its bindings in a large `UiDialog`), `WiringPage` (`WiringSide`, `WiringDiagram`, `WiringDetails`), `ExercisePage`, and `BuilderPage` for building; `PagePanel` below a page's middle; `TopBar`, `StatusBar`, `ActivityBar`; `LibraryPage`, `SettingsPage` |
| `frontend/src/viewer` | Renders any station in plain three.js, and the builder's handles and ghosts; `components/station/StationViewer` puts it on a page |
| `frontend/src/components/editor` | The programming tool for the soft PLC, loaded when first opened: `ProgramIde`, which shows every PLC of the station that `ProgramService.Station` lists, in a sheet over the page (`ProgramSheet`) or a window of its own (`IdeWindow`), the I/O list as a table (`IoList`), a new POU (`NewPou`), a file of the start and the solution side by side as a tab (`ProgramDiff`), the code editor `StEditor` on CodeMirror 6 with Structured Text as a language of its own (`stLanguage.ts`), completion (`complete.ts`), the help (`HelpPanel`, with its timing diagrams in `HelpDiagram`) and the watch list. The help, completion and hover describe the standard function blocks and functions from `ProgramService.Library`, which is `st.Library` (`library.ts`); F1 finds its topic with `topicAt`. Mistakes come from `ProgramService.Check`, which compiles the open files unsaved; Format Document from `st.Format`; the files left open from `ProgramService.EditorState`, kept in the settings folder by project. Run is `ProgramService.RunLatest`, which loads the program again only when `Changed` says the saved files differ from what the soft PLC was loaded from. Renaming a POU is `ProgramService.RenameFile`: `plcprog.Project.Rename` renames it in its own declaration, skipping comments and strings, and in the task, but not where other files use it |
| `frontend/bindings` | TypeScript bindings of the Go services, generated by Wails |

### Pages

The app starts on **Projects**, with **Library** beside it, which browses the collections and previews any entry on its own engine, without a PLC. An open project has three views, **Simulation**, **Wiring** and **Exercise**, each run or, in expert mode, edited: the simulation's edit is the builder, the wiring's rewiring (`router.ts` has their addresses). The gear opens **Settings**. The status bar along the bottom shows the version, whether the station is being built, and how the project's file is saved.

### Collections, projects and where a station comes from

The library is a stack of layers, front first: the user folder's own files, imported collections (`collections/` of the user folder), those named by `TAKTWIN_COLLECTIONS`, the built-in reference collection, and the base. Hidden collections are left out. A file is taken from the first layer that has it (`simapp.Library`).

Everything in the simulation belongs to a project: a `.taktwin-project` file, a zip of data only, wherever it is ([ADR 0002](adr/0002-projects-as-documents.md)). New ones are made in `projects/` of the user folder; the settings keep a list of those opened from elsewhere. A project file holds:

| File | What it is |
|---|---|
| `project.json` | Format 2: its id, what it is based on (a station, or an exercise and its station), the collections it carries with their versions, how its PLCs are connected with each one's external connection, its settings, its last check and when one was stopped since, when its original was set, and for an exercise `exerciseHash` |
| `station.json` | The project's copy of its station, made with the project and built on in it |
| `exercise.json`, `instructions.md` | For a project on an exercise, its copy of the exercise and its instructions |
| `programs/<plc>/` | The soft PLCs' Structured Text |
| `collections/<id>.taktwin` | Every collection the station, the exercise and their example programs come from, the base and the app's own among them, in the version the project was made with or last updated to |
| `original/` | The project's original: `project.json` without the last check, the station, the exercise, the instructions and the programs as they were when it was set, and in `original/collections/` the older versions of collections the project has since been updated from |
| `thumbnail.jpg` | A picture of the station at rest, drawn again when the station changes |

The app works in a working copy of the open project, in `projects/<id>/` of the settings folder, so the rest of the app reads and writes a project as a folder (`simapp.document`). Every second it looks for changes, and writes a change once it has stayed for a look: into a temporary file beside the project file, renamed over it. Before writing, it compares the file's size and time with when it last read or wrote it, and leaves a file changed from elsewhere alone (`SaveConflict`). A file it cannot write opens read only (`SaveReadOnly`). `projects/<id>.json` beside the working copy says which file it belongs to and what was last saved, so that changes a crash left behind are offered back when the file is opened again. Closing a project writes the file and removes its working copy. The state goes to the frontend as `project:save` events.

`projectLibrary` puts the project's own `station.json` and `exercise.json` in front, then the collections it carries, then those installed for anything else, leaving out an installed collection whose id the project carries, also a hidden one. So the rest of the app loads a project's station like any other, and the same on every computer. Opening a project copies in what it lacks (`carry`): its station, its exercise, and the collections they come from, as installed here, for a new project and for a file made without them. `updatesOf` compares the carried versions with those installed, and `UpdateCollections` replaces them, letting the station and the exercise follow where the project's copies are those of the old version. A collection is only offered newer when its `version` is raised.

The original (`original.go`) is made when a project without one is opened, by `KeepAsOriginal`, and by `HandOut` for the copy it writes, with a new id. `Original` compares the project with it, part by part, and `PutBack` puts a part back: a PLC's connection or programs, the station, the settings, or everything, the collections' versions too. Before `UpdateCollections` replaces a collection the original uses, `keepOlder` keeps its package under `original/collections/`.

An exercise's project keeps `exerciseHash`, a sum of its `exercise.json` and `station.json` as the original has them; `ProjectInfo.ExerciseChanged` says when they differ. In expert mode, `StartCheck` first calls `teacherCheck`: when the installed collections have the exercise and the project's copies differ, their exercise and station go in front of the project's library as `project.teacher`, in memory only, and the station loads again with its PLCs connected (`reload(true)`).

## Commits, branches and releases

- **Commits and pull request titles** follow [Conventional Commits](https://www.conventionalcommits.org/): `feat(builder): …`, `fix: …`, `docs: …`, `refactor: …`, `test: …`, `ci: …`, `build: …`, `chore: …`. Pull requests are squash-merged with their title, which a check enforces, and the changelog of each release is made from them by [git-cliff](https://git-cliff.org) (`cliff.toml`).
- **Branches** are named like the change: `feat/…`, `fix/…`, `docs/…`, `ci/…`, `chore/…`.
- **Versions** follow [semantic versioning](https://semver.org); while it is 0.x, a minor version may change the file format or behaviour. `internal/version` holds the version, and a test keeps the build files in step with it.
- **To release**, run **Actions → prepare-release**. It opens the pull request `chore(release): v0.3.0` with the version worked out from the commits and the release notes; merging it tags the release, and the release workflow tests, builds the Windows installer and the macOS app, and publishes them with `SHA256SUMS` and the notes. A version such as `0.3.0-beta.1` makes a pre-release. See [.github/releases/README.md](../.github/releases/README.md).
- **Release notes** start with highlights written by hand, with screenshots, in `.github/releases/<tag>.md`, followed by the changelog and how to install. Preview them with `scripts/release-notes.sh v0.2.0`; see [.github/releases/README.md](../.github/releases/README.md).

## Rules

- **No third-party models or course material.** Geometry is built from functional values such as positions and strokes. Never add, convert or trace meshes, textures or logos of a manufacturer. Stations of a particular training system live in a collection of their own, outside this repository.
- **Keep `context/` out of git.**
