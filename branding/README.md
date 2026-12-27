# Taktwin's brand and look

What Taktwin's logo means, how to use it, and what the app's colours are for. Read it before you change how something looks: the logo, an icon, a colour, a picture or a page.

Each thing has one home, and this guide points to it:

| What | Where it is decided |
|---|---|
| The colours' values, in dark and light | [frontend/src/ui/theme.css](../frontend/src/ui/theme.css) |
| How controls and pages are built and behave | "The UI" in [AGENTS.md](../AGENTS.md) |
| The logo, the mascot and its moods | [mascot/mascot.js](mascot/mascot.js), which every file here is drawn from |
| What they mean and when to use them | This guide |

## The name

![Takt plus Twin makes Taktwin](name.svg)

**Takt** is German for the beat of a machine or a production line. **Twin** is its digital twin, the simulation in 3D. The two words share a t, so in the wordmark that letter is half amber and half teal.

> Takt sets the beat. Twin repeats it, one beat later.

- **Takt** is the amber block, the real machine. It is solid. Its body is one clock pulse: low, high, low.
- **Twin** is the teal ghost, its digital copy. It has the same shape, as a see-through wireframe.
- **Together** they draw two signals, one a beat behind the other.

## The logo

| File | Use it for |
|---|---|
| [logos/taktwin.svg](logos/taktwin.svg) | The logo on its dark plate, from 33 pixels up |
| [logos/taktwin-small.svg](logos/taktwin-small.svg) | The same from 21 to 32 pixels: bolder lines, closer together |
| [logos/taktwin-tiny.svg](logos/taktwin-tiny.svg) | The same at 20 pixels and below, as in the status bar: without eyes, which only blur there |
| [logos/taktwin-mark.svg](logos/taktwin-mark.svg) | The two without the plate, on a dark ground or on the stage |
| [logos/wordmark.svg](logos/wordmark.svg) | The name on a dark ground |
| [logos/wordmark-on-light.svg](logos/wordmark-on-light.svg) | The name on a light ground |

In the app they are `/logo.svg`, `/logo-small.svg`, `/logo-tiny.svg` and `/wordmark-on-light.svg`.

- Takt stands in front on the left, Twin behind it on the right. Never swap or mirror them.
- Takt is always solid and amber. Twin is always a ghost, never filled in as a solid block.
- Keep a quarter of the logo's width free around it.
- Takt's faces meet exactly at the edges they share, and only its outer corners are round. Never give its faces outlines of their own, which would overlap.
- Don't stretch, tilt, fade or recolour it, and add no shadow or glow.
- **The stage** is where the two stand large and without their plate, as in **Settings › About** and on the Projects page while it is empty (`TaktwinStage.vue`): the floor of a station, `/stage.svg`, on the 3D view's ground, `--t-view`. It is the same in dark and light.
- **The name's sum**, Takt plus Twin, opens from About (`NameDialog.vue`), from `/name-takt.svg`, `/name-twin.svg` and `/name-taktwin.svg`. It is still, as the two already move on the stage behind it: one moving thing on a page is enough.
- In running text the name is Taktwin, with one capital and in the text's own colour.

## The mascot

Takt and Twin have moods. Each has one meaning, so the same mood always says the same thing:

| | Mood | What it means | What they do |
|---|---|---|---|
| <img src="moods/idle.svg" width="72" alt=""> | `idle` | Waiting for you | Breathe, blink, and Takt looks over at Twin |
| <img src="moods/running.svg" width="72" alt=""> | `running` | The PLC is running, and nothing is in the way | Go up and down as a square wave |
| <img src="moods/asleep.svg" width="72" alt=""> | `asleep` | The station is paused, or the program is stopped | Sleep, and Twin fades |
| <img src="moods/plugging.svg" width="72" alt=""> | `plugging` | Nothing is connected yet | Hold a plug before its socket |
| <img src="moods/startled.svg" width="72" alt=""> | `startled` | Something fell or was hit | Jump back, under an exclamation mark |
| <img src="moods/watching.svg" width="72" alt=""> | `watching` | A check is running | Follow a checklist, whose last line stays open |
| <img src="moods/apart.svg" width="72" alt=""> | `apart` | The check failed: the program and the machine are out of step | One is up while the other is down |
| <img src="moods/looking.svg" width="72" alt=""> | `looking` | Goes through the last steps again | Look along the steps, back and forth |
| <img src="moods/thinking.svg" width="72" alt=""> | `thinking` | A question is open, and it is your turn | Look up at three blocks that come one by one |
| <img src="moods/idea.svg" width="72" alt=""> | `idea` | There is a hint | A bulb lights up |
| <img src="moods/confused.svg" width="72" alt=""> | `confused` | Something contradicts itself, such as a second check without a change | Shake their heads, under question marks |
| <img src="moods/calling.svg" width="72" alt=""> | `calling` | It is time to ask someone | Switch on the signal tower |
| <img src="moods/happy.svg" width="72" alt=""> | `happy` | A step is done, or the check passed | Jump, one after the other |
| <img src="moods/party.svg" width="72" alt=""> | `party` | The check passed after it had failed | Wear hats, until the last confetti is down |
| <img src="moods/showing.svg" width="72" alt=""> | `showing` | Points at a place in the app | Hold up an arrow |
| <img src="moods/tempted.svg" width="72" alt=""> | `tempted` | Asks before it shows the solution | Look at a box that is not quite closed |
| <img src="moods/search.svg" width="72" alt=""> | `search` | Takes a close look, or found nothing | Takt looks through a magnifier |
| <img src="moods/building.svg" width="72" alt=""> | `building` | A station is about to be built | Put on their last block |
| <img src="moods/playful.svg" width="72" alt=""> | `playful` | Loading, or an empty page | Twin hides and surprises Takt |
| <img src="moods/angry.svg" width="72" alt=""> | `angry` | Clicked too often in About, and nothing else | Tremble, stamp, and hold up a sign |

`building`, `playful` and `angry` are for pages of the app, and `search` for them and for the mentor as it looks a program over. The others are for the mentor (`components/mentor/`), which helps students with their program.

- **No mood without something to say.** It shows a state the app knows, such as a check that failed. It is never there only to look nice.
- **The words are enough.** Say the state in words too: the mascot is hidden from screen readers.
- **They move once, then stand still.** That takes less than five seconds, and seven for the party. Only loading loops. Those who ask for less motion see a still picture.
- **Twin does what Takt does, one beat later.** A new mood keeps to this. `playful`, where Twin hides, and `apart`, which is about being out of step, are the exceptions.
- **Never angry or sad at someone, and never laughing at them.** A failed check is `apart`: nobody is to blame, and it can be put right. `angry` is only for the joke in About.
- **Nothing that fits one station only.** A mood shows no carton, belt or gripper, as the next station has none.
- **Keep it for moments with room:** an empty page, loading, the result of a check, the website. Never put it over the simulation or beside code someone is working on. The mentor has a place of its own at the edge.

In the app, `TaktwinMascot` in `components/shell/` shows it. `mascot.js` itself has no dependencies:

```js
import { mount } from './mascot.js'

const mascot = mount(element, { mood: 'idle' })
mascot.set('happy') // changes over smoothly, moves once and rests
mascot.stop() // when the element goes away
```

To see all moods move, serve this folder with `npx vite branding/mascot` and open `/preview.html`.

## The colours

Grey carries the app. Two colours, taken from the logo, say something, and stand out because the rest is quiet:

- **Teal is Twin: where you are.** The focus ring, the mark of the selected row or page, the line of the tab in front, the edge of a pressed button.
- **Amber is Takt: the main action, or something to take note of.** One amber button on a page or in a dialog, never two. Besides it, amber marks what is not saved, a warning, the I/O test and an exercise's solution.
- **Green and red are states:** right and running, or wrong and lost. Teal never means that something is right.
- **Grey is everything else,** also a switch that is on, a tick, a menu's item under the pointer and a tag.

### Palette and roles

`frontend/src/ui/theme.css` has both, and nothing else has a colour's value:

1. **The palette** is a fixed set of steps, as Tailwind's is: `grey`, `amber`, `teal`, `red` and `green`, from pale (50) to dark (950). The brand's amber and teal are at 400. Grey has more dark steps, as the dark look needs five surfaces close together.
2. **The roles** each name a step for dark and one for light. Pages and components use only these, as Tailwind utilities: `bg-s1`, `text-muted`, `bg-accent`.

The app is dark, light or as the computer is, as chosen in **Settings › General** (`state/look.ts`). `data-theme` on the page says which, and on a part of a page it gives that part its own look, as in the pictures to choose from there (`LookPicture.vue`). They are drawn with the roles, so they change with the colours. The window's own ground, seen while the app starts, is in `internal/simapp/window.go`, and `npm run check:look` compares it.

Need a colour? Take a role. If none fits, add a role that names a step. Add a step only when no other is close, and never a value beside the palette. Tailwind's own colours are switched off.

| Role | Dark | Light | For |
|---|---|---|---|
| `--t-s0` | grey 950 | grey 0 | Content |
| `--t-s1` | grey 900 | grey 50 | The bars around it |
| `--t-s2` | grey 850 | grey 0 | Raised: menus, dialogs, cards |
| `--t-s3` | grey 800 | grey 100 | A raised control under the pointer |
| `--t-ground` | grey 1000 | grey 50 | Under the sections of a page or tool |
| `--t-highlight` | grey 800 | grey 100 | The selected row, the chosen one in a row of options, a menu's item under the pointer |
| `--t-line` | grey 800 | grey 200 | Hairlines between surfaces |
| `--t-control` | grey 600 | grey 500 | Edges of controls |
| `--t-fg` | grey 200 | grey 900 | Text |
| `--t-muted` | grey 400 | grey 700 | Text that matters less |
| `--t-faint` | grey 500 | grey 600 | Placeholders |
| `--t-neutral` | grey 500 | grey 600 | A neutral control that is on |
| `--t-neutral-mark` | grey 1000 | grey 1000 | The icon on its white thumb |
| `--t-focus` | teal 400 | teal 700 | Where you are |
| `--t-focus-ink` | teal 400 | teal 800 | Teal text on a teal tint |
| `--t-accent` | amber 400 | amber 400 | The main action, as a fill |
| `--t-on-accent` | amber 950 | amber 950 | Text on that fill |
| `--t-accent-ink` | amber 400 | amber 700 | Amber text and icons |
| `--t-accent-ring` | amber 400 | amber 600 | The edges and focus ring of amber controls |
| `--t-ok` | green 400 | green 700 | Running, passed |
| `--t-danger` | red 400 | red 600 | A fault, failed, or an action that loses something |
| `--t-danger-ink` | red 400 | red 700 | Red text on a red tint |

- A state never relies on its colour alone. Add a word, an icon or a shape.
- The colours of code, live values and lamps are in the theme as well, and are for those things only.
- **The 3D view has a palette of its own,** the same in both looks, in `frontend/src/viewer/`: its ground is light, and its marks must stand out from machines of any colour. There, orange marks what is selected.

### The colour of a control

`UiSwitch`, `UiCheckbox`, `UiProgress`, `UiChoiceMenu` and `UiTag` have a `color`: `neutral`, `teal`, `amber` or `red`. Neutral is the default, so a colour is always a decision:

| Colour | Use it for | Not for |
|---|---|---|
| `neutral` | Settings, choices, ticks, progress, tags | |
| `teal` | Rarely: a control that itself says where you are | Anything that is merely on |
| `amber` | A mode that changes how everything runs, the solution | Making something look important |
| `red` | What loses something, or has failed | A warning, which is amber |

`UiButton` takes the same colours, and fills itself with them: `amber` for the one main action, `red` for one that loses something. Neutral, it has an outline, and with `variant` a red one can have one too, or a quiet one be `ghost`, only text until it is pointed at. `UiIconButton` has no colour. A selected row, page or section has `t-selected`.

A new component draws itself with `bg-tone`, `text-on-tone`, `border-tone-edge`, `text-tone-ink` and `bg-tone-soft`, and takes its class from `colorClass` in `frontend/src/ui/color.ts`. It then has every colour in both looks.

### Outside the app

Pictures, the banner, slides and the website have no roles. Use the palette's values for dark there: grey 950 as the ground, grey 200 for text, amber 400 and teal 400. As text on white both are too pale, so take amber 700 and teal 700.

The drawing of Takt and Twin has lighter and darker shades of its own, in `COLOURS` in `mascot.js`. They are for the drawing only.

## Type, shape and motion

- **Type:** the system's own font, and its monospaced one for code and signal names. The wordmark is set in Inter, as outlines. The banner uses Inter too.
- **Sizes:** five, and no others. `text-2xs` (11 pixels) for tags and small headings, `text-xs` (12) for what stands beside, `text-body` (13) for text and controls, `text-title` (15) for titles, `text-page` (20) for the name of a page.
- **Corners:** 6 pixels for controls, 8 for cards, 10 for dialogs, and 4 for what sits inside one of them, such as a tag or a menu's row (`rounded-control`, `rounded-card`, `rounded-dialog`, `rounded-sm`).
- **Sizes of controls:** 28 pixels, or 24 in the rows of a table and in panels (`md` and `sm`, `t-input-sm` for a field). An icon in a control is 16 pixels, and in the main menu 20.
- **Sections:** a page is made of sections, rounded and on `s0`, that stand on the `ground` with 6 pixels between them; the gap drags. The main menu and the side bar beside it are one section, with a hairline between them. Nothing else lies on the ground but the window's bar and the status bar.
- **The window:** it has no title bar of the system. Its own bar is 40 pixels high and shows what is open and what runs it. A dialog dims all of it with the page, and only the window's buttons stay lit. A tool in a sheet stands below the bar with the page visible round it, so that it never passes for a window.
- **A row of options:** a field like a text field's, with the chosen one in the grey of a selected row (`UiSegmented`). A count is a plain number after its label.
- **Lamps and push buttons:** a lamp only shows a signal. Where it can be switched by hand, it is a push button, raised and edged, that lights up while on (`SignalSwitch`).
- **Headings of sections:** 36 pixels high in every one, as a row of tabs is, so that neighbours line up. It names the section in small capitals, or the thing selected in it by its own name.
- **Tables:** no lines between the rows, a lighter row under the pointer, columns as wide as what is in them.
- **Icons:** outlined, and filled only for what is on or in front: the page you are on, a switch, the sign of a message.
- **Depth:** surfaces step from the `ground` over `s0` to `s3`, with hairlines round them. Only what floats has a shadow (`shadow-pop`).
- **Motion:** colours change at once. Only what changes its place may move there, in 150 milliseconds at most: a switch's thumb, the choice in a row of options. A dialog may fade in. Beyond that, only the simulation and the mascot move.
- **Decoration:** no gradients or glass in the app. The logo's plate has the only gradient.

## Words

- **Buttons** say what they do, with a verb: *Save a copy*, not *OK*. One that asks for more first ends in an ellipsis: *Delete…*
- **A message** says what happened, then what it means or what to do about it, in a sentence each: *The project could not be opened. Its file was moved or deleted.* No codes, no *Oops*, no exclamation marks. Red is for what failed, amber for what to take note of, grey for a hint.
- **An empty place** says what goes there, and offers the next step where there is one.
- **A tooltip** adds something: a shortcut, what will happen, or why a control is off.

## Checking it

| Command, in `frontend/` | What it checks |
|---|---|
| `npm run check:look` | The contrast of every pair in both looks, raw colours and text sizes in the code, this guide's table, and that the drawings are up to date. CI runs it |
| `npm run check:lab` | Opens the lab in a browser, runs axe-core over every control in both looks, and saves a picture of each. Needs Chrome, Edge, Brave or Chromium |

A new pair of roles that people read goes into `pairs` in [check.mjs](check.mjs).

## The app icon

Wails makes the icons of both systems from two sources in `build/`:

| Source | Becomes | Used by |
|---|---|---|
| `build/appicon.png`, 1024 pixels | `build/windows/icon.ico`, 16 to 256 pixels | Windows: the app and its installer |
| `build/appicon.icon`, made for Icon Composer | `build/darwin/Assets.car` and `icons.icns` | macOS 26 and later, and older macOS |

`wails3 task common:generate:icons` makes them, and a build runs it when the sources have changed. Only a Mac with macOS 26 and Xcode 26 or later can make `Assets.car`. Anywhere else Wails draws `icons.icns` from the PNG and **leaves the old `Assets.car` as it is**, so macOS would go on showing the old icon. After changing the icon, run the task on such a Mac and commit what it writes.

macOS cuts the corners and adds the light itself, so `appicon.icon` holds the two without the plate, on a black ground, the one macOS itself gives an icon in its dark style. It is darker than a dark Dock, and the light rim that macOS adds keeps its edge. The logo's own plate is lighter, as nothing draws a rim around it.

## Changing something here

1. Change the shape, a colour or a mood in [mascot/mascot.js](mascot/mascot.js), never in an SVG file.
2. Run `node branding/build.mjs`. It writes every SVG here, the app's `logo.svg`, `logo-small.svg` and `logo-tiny.svg`, and the mark in `appicon.icon`.
3. If the logo changed, draw the PNG and make the icons:
   ```sh
   rsvg-convert -w 1024 branding/logos/taktwin.svg -o build/appicon.png
   wails3 task common:generate:icons
   ```
4. If the logo or the look of the app changed, take a new picture of [banner.html](banner.html), as it says at its top.

To change a colour of the app, change `theme.css` first, then its row here, and run `npm run check:look`.
