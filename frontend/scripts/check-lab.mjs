/*
  Opens the lab in a browser, in dark and in light, runs axe-core over every control, and saves a
  picture of each look:

    npm run check:lab                  # pictures go to a new temporary folder
    npm run check:lab -- some/folder   # or to this one

  It uses the Chrome, Edge, Brave or Chromium that is installed, or the one in CHROME_PATH.
*/
import { spawn } from 'node:child_process'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { createServer } from 'vite'

const frontend = fileURLToPath(new URL('..', import.meta.url))
const wait = (ms) => new Promise((done) => setTimeout(done, ms))
const browserPath = [
  process.env.CHROME_PATH,
  ...['Google Chrome', 'Microsoft Edge', 'Brave Browser', 'Chromium'].map((name) => `/Applications/${name}.app/Contents/MacOS/${name}`),
  ...['Google\\Chrome\\Application\\chrome.exe', 'Microsoft\\Edge\\Application\\msedge.exe'].flatMap((path) =>
    [process.env.PROGRAMFILES, process.env['PROGRAMFILES(X86)']].filter(Boolean).map((folder) => join(folder, path)),
  ),
  ...['google-chrome', 'chromium', 'chromium-browser', 'microsoft-edge'].map((name) => `/usr/bin/${name}`),
].find((path) => path && existsSync(path))
if (!browserPath) {
  console.error('No browser found: set CHROME_PATH to a Chrome, Edge, Brave or Chromium.')
  process.exit(1)
}

const out = process.argv[2] ? resolve(process.argv[2]) : mkdtempSync(join(tmpdir(), 'taktwin-lab-'))
mkdirSync(out, { recursive: true })
const profile = mkdtempSync(join(tmpdir(), 'taktwin-browser-'))
const server = await createServer({ root: frontend, configFile: join(frontend, 'vite.config.ts'), logLevel: 'error', server: { port: 9247, strictPort: false } })
await server.listen()
const address = server.resolvedUrls.local[0]
const browser = spawn(browserPath, ['--headless=new', '--remote-debugging-port=0', `--user-data-dir=${profile}`, '--no-first-run', 'about:blank'], { stdio: 'ignore' })

async function end(code) {
  clearTimeout(limit)
  if (browser.exitCode === null) {
    const gone = new Promise((done) => browser.once('exit', done))
    browser.kill('SIGKILL')
    await gone
  }
  await server.close()
  rmSync(profile, { recursive: true, force: true, maxRetries: 5 })
  process.exit(code)
}
const limit = setTimeout(() => {
  console.error('The lab did not answer within a minute.')
  void end(1)
}, 60_000)

try {
  // The browser writes the port it chose into its profile.
  const portFile = join(profile, 'DevToolsActivePort')
  while (!existsSync(portFile)) await wait(50)
  await wait(100)
  const port = readFileSync(portFile, 'utf8').split('\n')[0]
  const page = (await (await fetch(`http://127.0.0.1:${port}/json`)).json()).find((t) => t.type === 'page')
  const socket = new WebSocket(page.webSocketDebuggerUrl)
  await new Promise((done) => (socket.onopen = done))
  let last = 0
  const waiting = new Map()
  socket.onmessage = (message) => {
    const { id, result, error } = JSON.parse(message.data)
    const answer = waiting.get(id)
    waiting.delete(id)
    if (error) answer?.failed(new Error(error.message))
    else answer?.done(result)
  }
  const send = (method, params = {}) =>
    new Promise((done, failed) => {
      waiting.set(++last, { done, failed })
      socket.send(JSON.stringify({ id: last, method, params }))
    })
  const run = async (expression) => {
    const { result, exceptionDetails } = await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true })
    if (exceptionDetails) throw new Error(exceptionDetails.exception?.description ?? exceptionDetails.text)
    return result.value
  }

  const axe = readFileSync(join(frontend, 'node_modules/axe-core/axe.min.js'), 'utf8')
  let problems = 0
  for (const theme of ['dark', 'light']) {
    await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 3200, deviceScaleFactor: 1, mobile: false })
    await send('Page.navigate', { url: `${address}lab.html?theme=${theme}` })
    while (!(await run(`document.readyState === 'complete' && location.search.includes('${theme}') && !!document.querySelector('#lab [role=switch]')`))) await wait(100)
    await wait(300)
    const picture = await send('Page.captureScreenshot', { format: 'png' })
    const file = join(out, `lab-${theme}.png`)
    writeFileSync(file, Buffer.from(picture.data, 'base64'))
    await run(axe)
    const found = await run(
      `axe.run(document, { runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'] }).then((r) => r.violations.map((v) => ({ help: v.help, nodes: v.nodes.map((n) => n.target.join(' ') + (n.any[0] ? ': ' + n.any[0].message : '')) })))`,
    )
    for (const v of found) console.error(`${theme}: ${v.help}\n${v.nodes.map((n) => `  ${n}`).join('\n')}`)
    problems += found.length
    console.log(`${theme}: ${found.length ? `${found.length} rules broken` : 'axe-core found nothing'}. ${file}`)
  }
  await end(problems ? 1 : 0)
} catch (e) {
  console.error(e)
  await end(1)
}
