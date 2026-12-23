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
| [logos/taktwin-small.svg](logos/taktwin-small.svg) | The same at 32 pixels and below: bolder lines, closer together |
| [logos/taktwin-mark.svg](logos/taktwin-mark.svg) | The two without the plate, on a dark ground |
| [logos/wordmark.svg](logos/wordmark.svg) | The name on a dark ground |
| [logos/wordmark-on-light.svg](logos/wordmark-on-light.svg) | The name on a light ground |

In the app they are `/logo.svg` and `/logo-small.svg`.

- Takt stands in front on the left, Twin behind it on the right. Never swap or mirror them.
- Takt is always solid and amber. Twin is always a ghost, never filled in as a solid block.
- Keep a quarter of the logo's width free around it.
- Don't stretch, tilt or recolour it, and add no shadow or glow.
- In running text the name is Taktwin, with one capital and in the text's own colour.

## The mascot

Takt and Twin have moods. Each stands for a state of the app, so the same mood always means the same thing:

| | Mood | What it means | What they do |
|---|---|---|---|
| <img src="moods/idle.svg" width="72" alt=""> | `idle` | Waiting for a program | Breathe, blink, and Takt looks over at Twin |
| <img src="moods/running.svg" width="72" alt=""> | `running` | The PLC is running | Go up and down as a square wave |
| <img src="moods/happy.svg" width="72" alt=""> | `happy` | The check passed | Jump, one after the other |
| <img src="moods/angry.svg" width="72" alt=""> | `angry` | A fault, or the check failed | Tremble, then stamp |
| <img src="moods/playful.svg" width="72" alt=""> | `playful` | Loading, or an empty page | Twin hides and surprises Takt |
| <img src="moods/asleep.svg" width="72" alt=""> | `asleep` | Stopped or disconnected | Sleep, and Twin fades |

- **Twin does what Takt does, one beat later.** A new mood keeps to this. `playful` is the one exception.
- **Keep it for moments with room:** an empty page, loading, the result of a check, the website. Never put it over the simulation or beside code someone is working on.
- **Never let it carry a message alone.** Say the state in words too.
- **Never laugh at the user.** `angry` is about the machine's fault, not about the person.
- **Respect reduced motion.** `mount` does, and shows a still picture.

`mascot.js` has no dependencies:

```js
import { mount } from './mascot.js'

const mascot = mount(element, { mood: 'idle' })
mascot.set('happy') // changes over smoothly
mascot.stop() // when the element goes away
```

To see all moods move, serve this folder with `npx vite branding/mascot` and open `/preview.html`.

## The colours

Two colours have a meaning, taken from the logo. Everything else is a neutral grey, so that they stand out.

- **Amber is Takt: the thing to do, and what is active.** One amber main action on a page or in a dialog, never two.
- **Teal is Twin: where you are.** Focus, selection and the tab in front.
- **Grey is everything else:** surfaces, text, lines and ordinary controls. The greys are neutral. The old dark green ground is gone, so don't bring it back.

Use the tokens, never the values. `bg-accent` in a component gives the right colour in dark and in light, and a raw `#f5b83d` does not. The tables show the values so that you can recognise them, and `node branding/build.mjs --check` tells you when they no longer match the theme.

### Brand

| Token | Dark | Light | For |
|---|---|---|---|
| `--t-accent` | `#f5b83d` | `#ffc847` | The main action, as a fill |
| `--t-on-accent` | `#1d1503` | `#2a1d00` | Text on that fill |
| `--t-accent-ink` | `#f5b83d` | `#7a5200` | Amber text and icons |
| `--t-accent-ring` | `#f5b83d` | `#a87400` | The focus ring and edges of amber controls |
| `--t-focus` | `#4ec5b2` | `#0b7f6f` | Focus, teal text and icons, the line of the tab in front |
| `--t-highlight` | `#1f4a44` | `#cdeee8` | The selected row or menu item |

### Neutral

| Token | Dark | Light | For |
|---|---|---|---|
| `--t-ground` | `#0b0c0d` | `#eceef1` | Under a tool's sections that stand apart |
| `--t-s0` | `#121416` | `#ffffff` | Content |
| `--t-s1` | `#1a1d20` | `#f4f5f7` | The bars around it |
| `--t-s2` | `#22262a` | `#ffffff` | Raised: menus, dialogs, cards |
| `--t-s3` | `#2e3338` | `#e8ebee` | A raised control under the pointer |
| `--t-line` | `#2c3136` | `#e1e4e8` | Hairlines between surfaces |
| `--t-control` | `#6b737a` | `#868f97` | Edges of controls |
| `--t-fg` | `#e2e5e7` | `#1b1f23` | Text |
| `--t-muted` | `#a0a8ae` | `#565f67` | Text that matters less |
| `--t-faint` | `#858d94` | `#636c74` | Placeholders |

### State

| Token | Dark | Light | For |
|---|---|---|---|
| `--t-ok` | `#5cd29a` | `#1a7f50` | Running, passed |
| `--t-danger` | `#f2766b` | `#c0352b` | A fault, failed, or an action that loses something |

- Green says that something is right. Teal never does: it only says where you are.
- A state never relies on its colour alone. Add a word, an icon or a shape.
- The colours of code, live values and lamps are in the theme as well, and are for those things only.

### Outside the app

Pictures, the banner, slides and the website have no tokens. Use the dark column there: `#121416` as the ground, `#e2e5e7` for text, `#f5b83d` and `#4ec5b2`. As text on white, both colours are too pale, so take the light column's `#7a5200` and `#0b7f6f`.

The drawing of Takt and Twin has lighter and darker shades of its own, in `COLOURS` in `mascot.js`. They are for the drawing only.

## Type, shape and motion

- **Type:** the system's own font, and its monospaced one for code and signal names. Body text is 13 pixels. The wordmark is set in Inter, as outlines. The banner uses Inter too.
- **Corners:** 6 pixels for controls, 8 for cards, 10 for dialogs (`rounded-control`, `rounded-card`, `rounded-dialog`).
- **Depth:** surfaces step from `s0` to `s3` with hairlines between them. Only what floats has a shadow (`shadow-pop`).
- **Motion:** controls change at once. Only the simulation and the mascot move.
- **Decoration:** no gradients or glass in the app. The logo's plate has the only gradient.

## The app icon

Wails makes the icons of both systems from two sources in `build/`:

| Source | Becomes | Used by |
|---|---|---|
| `build/appicon.png`, 1024 pixels | `build/windows/icon.ico`, 16 to 256 pixels | Windows: the app and its installer |
| `build/appicon.icon`, made for Icon Composer | `build/darwin/Assets.car` and `icons.icns` | macOS 26 and later, and older macOS |

`wails3 task common:generate:icons` makes them, and a build runs it when the sources have changed. Only a Mac with macOS 26 and Xcode 26 or later can make `Assets.car`. Anywhere else Wails draws `icons.icns` from the PNG and **leaves the old `Assets.car` as it is**, so macOS would go on showing the old icon. After changing the icon, run the task on such a Mac and commit what it writes.

macOS cuts the corners and adds the light itself, so `appicon.icon` holds the two without the plate, on a plain ground.

## Changing something here

1. Change the shape, a colour or a mood in [mascot/mascot.js](mascot/mascot.js), never in an SVG file.
2. Run `node branding/build.mjs`. It writes every SVG here, the app's `logo.svg` and `logo-small.svg`, and the mark in `appicon.icon`.
3. If the logo changed, draw the PNG and make the icons:
   ```sh
   rsvg-convert -w 1024 branding/logos/taktwin.svg -o build/appicon.png
   wails3 task common:generate:icons
   ```
4. If the logo or the look of the app changed, take a new picture of [banner.html](banner.html), as it says at its top.

To change a colour of the app, change `theme.css` first, then its row here.
