# Taktwin: notes for coding agents

Taktwin is a desktop app for PLC training. It simulates automated stations in 3D: conveyors, magazines, grippers, sensors and their wiring. Students program a PLC against the simulation: an external one over OPC UA, such as CODESYS, or the app's own Structured Text soft PLC. Teachers build stations from modules and write exercises whose runs the app checks line by line.

It is a [Wails v3](https://v3.wails.io/) app: a Go backend with a Vue 3 + TypeScript frontend built by Vite, for Windows and macOS. Releases come from GitHub Releases, and the app updates itself from them.

Read these before larger changes:

| Document | What is in it |
|---|---|
| [docs/development.md](docs/development.md) | Building, tests, how the code fits together, commits and releases |
| [docs/authoring.md](docs/authoring.md) | Making collections, modules, stations and exercises, step by step |
| [catalog/README.md](catalog/README.md) | The file formats in full, next to the JSON Schemas in [schema/](schema) |
| [docs/user-guide.md](docs/user-guide.md) | What the app does, as its users see it |
| [docs/adr/](docs/adr) | Design decisions, such as how signals reach an external PLC |
| [docs/adr/0003-kinematic-rules.md](docs/adr/0003-kinematic-rules.md) | How workpieces, machines and sensors act on each other: the rules every station is built on, and their known limits. Read it before a module that moves, holds or senses workpieces |
| [branding/README.md](branding/README.md) | The brand and look: the name's story, the logo, the mascot and its moods, and what each colour is for. Read it before anything that changes how the app, its icon or a picture looks |
| [st/README.md](st/README.md) | The Structured Text compiler and runtime |

## Commands

```sh
wails3 dev                                       # the app with hot reload
wails3 task build                                # a native binary into bin/
go test ./internal/... ./cmd/... ./catalog/...   # Go tests; the root package also needs frontend/dist
(cd st && go test ./...)                         # the ST compiler, a Go module of its own
(cd frontend && npm run fmt && npm run lint && npx vue-tsc --noEmit && npx vite build)
(cd frontend && npm run check:look)               # colours, contrast, text sizes and the brand's files
(cd frontend && npm run check:lab)                # axe-core and pictures of every control, in a browser
wails3 generate bindings -clean=true -ts -i      # after changing a Go service's methods or types
go run ./cmd/taktwin-licences                    # after changing the Go modules, for the licences in Settings › About
go run ./cmd/taktwin-schema                      # after changing the Go types of a file format
go run ./cmd/taktwin-cli -validate <folder or .taktwin>
```

The frontend's TypeScript bindings in `frontend/bindings/` are generated from the Go services and committed. Regenerate them whenever a service method or one of its types changes. The schemas in `schema/` are generated as well, and a test keeps them in step with the Go types.

## Rules

- **The repository is public and neutral.** It names no particular vendor's training system and holds no course material. `catalog/public_test.go` fails on the words it lists, in every tracked text file, this one included. Stations of a real training system live in a collection of their own, in a private repository with its own tests.
- **No third-party geometry.** Models are built from functional values such as sizes, positions and strokes. Never add, convert or trace meshes, textures or logos of a manufacturer.
- **No station-, module- or exercise-specific code in the app.** Everything is described in JSON and runs on the engine's general primitives: devices, transports, joints, expressions, and Structured Text `program` devices that modules bring. If a new station needs something the primitives cannot do, add or extend a primitive. Never write code for that station.
- **Never hardcode a path.** The user folder comes from Wails (`Documents/Taktwin` by default) or from `TAKTWIN_HOME`. Settings go to `TAKTWIN_CONFIG`, and `TAKTWIN_COLLECTIONS` adds collection folders for development and tests. Tests set all three to temporary folders.
- **New packages must be at least 7 days old** (`frontend/.npmrc`), and are pinned to an exact version. A release only days old is where a compromised package shows up.
- **Use the framework's own features** before writing your own: Wails menus with `CmdOrCtrl` accelerators, file pickers, file drops and file associations. Don't write your own platform detection.
- **No `confirm()`, `alert()` or `prompt()` in the frontend.** Wails' macOS webview never shows them, and `confirm()` answers no at once. Ask through `ask()` or `choose()` in `frontend/src/state/ask.ts`, and say something with `tell()`: they show the app's own modal (`UiAlert`), not a native dialog, so every question can be tested in a browser. The title is the question, the text says what it means, and `danger` marks an answer that loses something.
- **The system's dialogs pick files and folders, and nothing else.** In Go they go through `pick` in `internal/simapp/pick.go`, which asks the page for a path in server mode instead.
- **No links out of the app, and no feedback form.** The repository's issues are not open to the public.
- **File formats carry a version.** Stations are format 7, modules and workpiece sets 4, parts 3, exercises 3 and projects 3 (`StationFormat`, `ModuleFormat`, `WorkpieceFormat`, `FormatVersion`, `ExerciseFormat`, `ProjectFormat`). The app refuses a newer one with a message saying so, and reads stations, modules, parts, workpiece sets and exercises of the formats before (`OldestStationFormat`, `OldestFormat`, `OldestExerciseFormat`), as each newer one only adds to them. A change that an older app would misread raises the format, so the older app refuses the file. A new field that an older app can do without raises nothing: after 0.7.0, the app leaves out what it does not know, keeps it when it saves the file (`internal/fields`), and names it in the Library and in `-validate`. Apps up to 0.7.0 refuse such a file. A type that is read from a file and written back keeps what it was read from (`read`), and drops it where a teacher's project is handed out. That includes new files inside a project file, which older apps refuse. A project is written in format 3 only when it has a solution or a program with the I/O list (`io` in its `project.json`), and in format 2 otherwise (`OldestProjectFormat`), so that what is handed out still opens in older apps. In the same way, an exercise is written in format 3 only when it opens parts of its station (`unlocks`), and in format 2 otherwise (`OpenExerciseFormat`). A module says format 4 only when it has `help` or a `detent`, and a workpiece set only when it has `tight` or `press`, and 3 otherwise. A collection that needs a newer app says so with `app` in its `collection.json`.
- **Projects and collections are data only.** Opening a project file or importing a collection refuses anything but the expected files, paths leading out of the folder, and too much data. Keep it that way: a file someone hands out must never run code on the computer. Structured Text runs only in the app's own sandboxed runtime.

## Style

- **Go:** `gofmt`. Doc comments are full sentences in plain English, saying what something is or does. Test names read as sentences, such as `TestAProjectKeepsItsWork`, with a comment saying what the test shows.
- **Frontend:** formatted with [oxfmt](https://oxc.rs/docs/guide/usage/formatter) and `frontend/.oxfmtrc.json` (single quotes, no semicolons, lines up to 180 characters), linted with [oxlint](https://oxc.rs/docs/guide/usage/linter): `npm run fmt` and `npm run lint` in `frontend/`, which CI checks. Where a lint rule is wrong for a line, disable it for that line only, with the reason (`// oxlint-disable-next-line rule -- why`). Vue single-file components with `<script setup lang="ts">`. Shared state lives in plain modules with refs in `src/state/` (`sim.ts`, `builder.ts`, `update.ts`), not in a store library. Where the app is lives in the address, through vue-router (`router.ts`): navigate with the router, never with a ref of your own.
- **Words in the app and the docs:** short, plain, British spelling, no jargon where a plain word does.
- **Commits and pull request titles** follow Conventional Commits, such as `feat(projects): …`, `fix(ui): …` or `docs: …`. The subject says what the change brings, and the body lists the details. Work on a branch named like the change (`feat/…`, `fix/…`, `docs/…`), never directly on `main`. Pull requests are squash-merged with their title.

## The UI

The app is moving to a new look, page by page. New and reworked UI follows these rules, and [branding/README.md](branding/README.md) says what the look means:

- **Components:** `frontend/src/ui/` has the shared ones (`UiButton`, `UiIconButton`, `UiTooltip`, `UiMessage`, `UiMore`, `UiEmpty`, `UiSearch`, `UiDialog`, `UiSheet`, `UiAlert`, `UiMenu`, `UiContextMenu`, `UiChoiceMenu`, `UiChoiceCards`, `UiPictureChoice`, `UiSelect`, `UiSegmented`, `UiTabs`, `UiSwitch`, `UiCheckbox`, `UiTree`, `UiPanel`, `UiPanelHeader`, `UiProgress`, `UiSlider`, `UiSettings`, `UiSettingsRow`, `UiSortHead`, `UiStateIcon`, `UiTag`) on [UI SDK](https://ui-sdk.dev)'s headless Vue parts. Pages use these, never UI SDK directly, so a part can change library in one place. Add a new shared control there.
- **General or Taktwin's own:** `ui/` has only what a component library would bring, and nothing in it imports from the rest of the app, which `npm run lint` checks. A part that knows what a signal, a station or an exercise is goes into the folder of its area in `components/`, such as `components/io/SignalLamp.vue`.
- **No UI SDK styles:** never import `@ui-sdk/core/web.css`. It is a full default theme whose rules (positions, focus rings, transitions) mix with ours; every style is our own.
- **Immediate states:** hover, focus and selection change at once, with no colour transitions. A control's look never changes its size: no bolder text for the selected item, which would shift its neighbours. A disabled control is greyed and shows the not-allowed cursor, which `theme.css` gives every one, so don't block its pointer with `pointer-events-none`.
- **The focus ring:** `:focus-visible` draws one for every control, an outline 2px wide that stands 2px off it, so it never touches a coloured one. It is teal, and amber around an amber control (`--t-ring-color`), as `t-color-amber` sets it. A button shows it only when reached with the keyboard; a text field shows it whenever it is being typed in. An outline is drawn over neighbouring elements, so only an ancestor that clips or scrolls can cut it: give the controls inside one `--t-ring` (4px) of room, or draw their ring inside them (`focus-visible:outline-offset-[-2px]`).
- **Keyboard:** every control can be reached with Tab. WebKit, the Mac's webview, leaves buttons out of the tab order, so `frontend/src/ui/keyboard.ts` gives each one a tabindex. Each option of a choice is a stop of its own, as in `UiSegmented`, rather than one stop with arrow keys. Leave a second control that does the same as its neighbour out with `tabindex="-1"`, as a card's name does beside its picture.
- **Shortcuts of a page** listen through `onPageKey` in `frontend/src/ui/modal.ts`, never on `window` directly, so that Delete or Esc in a dialog does nothing to the page behind it. A new kind of dialog counts itself with `countsAsModal`. A tool in a `UiSheet`, such as the program editor, listens with `onLayerKey` at the sheet's layer (`injectLayer`), so that its keys work over the page but not under a question.
- **Buttons and tooltips:** `UiButton` and `UiIconButton`, each in two sizes, `md` (28 pixels) and `sm` (24, for rows and panels). Their icons are 16 pixels, and size themselves. An icon button has a `label`, which is its tooltip too. Anything else gets a tooltip with `v-tip`, never `title`. Write it as `Name (Shortcut): what it does`, of which only the name is needed: `UiTooltip` shows the keys as keys and the rest on a second line. It also shows over a disabled control, so let it say why that is disabled. Give one only to what needs explaining: an icon without a word, a shortcut, a reason, or a text that is cut off. Never repeat what the control says or show an id, and leave rows of a list without one, as it covers the rows below.
- **The window's bar:** the page draws it (`TitleBar`, with `t-window-bar`), as `simapp.Window` in Go opens every window without the system's. It moves the window wherever it has no control. `WindowFrame`, once in each window, has Windows' buttons and keeps the bar movable while a dialog is open, over everything (`staysOverModals`). Dialogs and sheets start below the bar. Which system it is comes from Wails (`frame` in `state/window.ts`). In a browser there is no such frame: to see it in server mode, set `window._wails.environment` to `{ OS: 'windows' }` or `{ OS: 'darwin' }` before the page loads.
- **Sections of a page:** each is a `UiPanel`, in a row or column with `gap-1.5` on the ground. One at an edge has a `v-model:size` and an `edge`, and its gap drags. The side bar has `joined="left"`: it goes on from the main menu, and a page without one says `noSideBar` in its route. Its heading is a `UiPanelHeader`: the name of the section, or with `thing` the name of what is selected.
- **Settings:** a group is a `UiSettings`, a card with a `UiSettingsRow` for each: its name with one short hint on the left, its control on the right. The hint can change to say how it went, so that nothing moves. A longer explanation is for the user guide.
- **Tables:** `t-table`, with `-mx-1.5` in a section so that its text lines up. No lines between rows, also in lists that work like one. A column that sorts has a `UiSortHead`.
- **Messages:** what failed or is to be noted is a `UiMessage`: a `box` in a page, a `strip` across the top of a panel, a `line` under a field. Where there is nothing, or nothing was found, stands a `UiEmpty`. Never `text-danger` on a paragraph of your own.
- **Long texts:** a description that can be long is a `UiMore`: two lines, and **More** for the rest. Only the name of what a panel shows stays in place above; everything else scrolls.
- **One look or the other:** of two utilities for the same thing on one element, such as `bg-transparent` and `bg-highlight`, the stylesheet's order wins, not yours. Give a control its quiet classes or its active ones, never both.
- **Styling:** Tailwind utilities with the tokens of `frontend/src/ui/theme.css`: `bg-s0`…`bg-s3` for surfaces, `bg-ground` under the sections of a page or tool, `text-fg`, `text-muted`, `border-line`, `border-control` for the edges of controls, `bg-accent` for the one main action, `text-focus` for focus and marks, `bg-highlight` for selected and pointed-at rows, and the classes `t-input`, `t-item`, and `t-tab` for a tab as VS Code draws them, which `UiTabs` and the program editor's tabs share. Every token has a dark and a light value, and the user chooses the look (`state/look.ts`), so look at every change in both.
- **Colours have a meaning:** grey is the default, teal is where you are, amber is the one main action or something to take note of, green and red are states. A page or dialog has one amber button at most. A selected row has `t-selected`. A control takes a `color` (`ui/color.ts`), neutral unless it means something.
- **Roles only:** no raw colours, steps of the palette, Tailwind colours or text sizes of your own. The sizes are `text-2xs`, `text-xs`, `text-body`, `text-title` and `text-page`. `npm run check:look` fails on anything else.
- **The logo** is `/logo.svg`, `/logo-small.svg` at 32 pixels and below, and `/logo-tiny.svg` at 20 and below. Never edit these files: they are drawn by `node branding/build.mjs`.
- **Contrast:** every token pair people read or press meets WCAG 2.2 AA (text 4.5:1, control edges and focus 3:1). `npm run check:look` measures the pairs, and `npm run check:lab` runs axe-core over the lab. Check a changed page with axe-core in the browser.
- **No Tailwind reset:** buttons, lists and headings keep the browser's defaults, so components set margins, padding and line height themselves. The theme's base layer only sizes the page, inherits fonts into controls and keeps text from being selected outside `select-text`.
- **Icons:** [Fluent UI System Icons](https://github.com/microsoft/fluentui-system-icons) (MIT), imported as `~icons/fluent/<name>-20-regular` and compiled in, never fetched.
- **The lab:** `npm run dev`, then `/lab.html`, shows every shared control in dark and light (`?theme=light`); a new one goes in there too.

## Seeing a UI change in the real app

Tests do not show whether a page works. Build the app in Wails' server mode, which serves the real frontend and Go services over HTTP. Then drive it with a headless Chromium through the DevTools protocol, and look at screenshots:

```sh
go build -tags server -o /tmp/taktwin-server .
TAKTWIN_HOME=$(mktemp -d) TAKTWIN_CONFIG=$(mktemp -d) WAILS_SERVER_PORT=8765 /tmp/taktwin-server
```

Then open `http://127.0.0.1:8765/`. Questions are the app's own there too, and where the app would open the system's file picker, the page asks for a path, so a script can go through all of it. The system's file pickers, the Mac's menu, file drops and file associations do not exist in server mode, so check those in the real app.

## Where things are

- `internal/model`: reads and validates the files, and resolves a station into numbers.
- `internal/fields`: the fields of a file that this version does not know, named and kept.
- `internal/sim` and `internal/engine`: the simulation.
- `internal/simapp`: the Wails services the frontend calls. Projects are in `projects.go`, saving their files in place in `document.go`, their originals in `original.go`, project files and hand-outs in `exercisefile.go`, an exercise's solution and its check in `solution.go`, the clock that notices when someone is stuck in `clock.go`, the builder in `builder.go`.
- `internal/modhelp`: the help of a module, worked out by running it, with what its author wrote in `help`. A mistake there never keeps the module from loading: it is a `Problem`, which the Library shows and `-validate` fails on.
- `internal/lookback`: the last steps of a check that failed, recorded and told for the mentor. It says what was measured, never what the mistake is.
- `internal/lesson`: whether a step of a lesson is done, and what is missing, by general rules for any lesson. The open project's lesson is in `internal/simapp/lesson.go`.
- `internal/review`: what would make a program easier to read, by general rules. The example programs of the app must give it nothing to say.
- `internal/link`: connections to external PLCs.
- `internal/plcprog`, `st/`: the soft PLC and its compiler.
- `frontend/src`: `ui/` has the general controls and the theme, `components/` the app's own parts with a folder for each area (`shell`, `settings`, `project`, `station`, `simulation`, `builder`, `wiring`, `plc`, `io`, `exercise`, `lesson`, `help`, `mentor`, `library` and `editor`, the programming tool on CodeMirror 6), `pages/` a file for each page in the router, `state/` what they share, `utils/` helpers without state, `viewer/` the 3D engine (plain three.js, no Vue) and `lab/` the lab.
- `catalog/base` and `catalog/reference`: the built-in collections.
- `licences`: the licences of the Go modules, generated. The frontend's build adds those of the packages in its bundle (`frontend/licences.ts`).
- `branding`: the logo, the mascot and the style guide. Its scripts draw the files and check the look.

[docs/development.md](docs/development.md) has the full map.
