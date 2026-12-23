---
name: taktwin-look
description: Use when changing how Taktwin looks - a page, a component in frontend/src/ui, a colour, a text size, an icon, the logo or the mascot - or when reviewing such a change. Says which colour role to pick and how to prove the result with the contrast check, axe-core and pictures in dark and light.
---

# Changing how Taktwin looks

The rules are in `branding/README.md` (what colours, type, logo and mascot mean) and in "The UI" of `AGENTS.md` (how controls behave). Read both first. This skill is the order to work in.

## 1. Pick, don't invent

- Use a component from `frontend/src/ui/`. A new general control goes there, and into the lab. One that knows Taktwin, such as a signal's lamp, goes into the folder of its area in `frontend/src/components/`.
- Ask what a colour would say. Nothing: grey. Where you are: teal. The one main action, or take note: amber. Right or running: green. Failed or lost: red.
- A control's colour is its `color`, never classes of your own. Leave it out unless it means something.
- A selected row, page or section has `t-selected`.
- If no role fits, add one to `theme.css` for dark and light that names a step of the palette, a row in the guide, and its pairs in `branding/check.mjs`. If the palette seems to lack a step, ask the user.

## 2. Check

In `frontend/`:

```sh
npm run fmt && npm run lint && npx vue-tsc --noEmit
npm run check:look   # contrast, raw values, the guide, the brand's files
npm run check:lab    # axe-core over every control, and pictures in dark and light
```

Never add an exception to `check.mjs`, or lower a contrast, to make a check pass. Say what fails and ask.

## 3. Look

Open the pictures that `check:lab` names. For a page, run the app in server mode ("Seeing a UI change in the real app" in `AGENTS.md`) and take pictures of it in dark and in light: `document.documentElement.dataset.theme = 'light'`. Then ask:

- Is there one amber button at most, and is it the main action?
- Do you see at once where you are, and does nothing else compete with it?
- Does everything line up with its neighbours, and did nothing change its size?
- Does each state also have a word, an icon or a shape?

Show the user the pictures of what changed.
