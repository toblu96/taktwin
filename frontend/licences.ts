import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'
import type { Plugin } from 'vite'

// The software Taktwin is built with and its licences, as /licences.json, which Settings › About
// shows: the npm packages whose code is in the bundle, found in node_modules, and the Go modules,
// whose licences `go run ./cmd/taktwin-licences` keeps in ../licences. The dev server has no
// bundle and lists the packages that package.json names.
type Licence = { name: string; version: string; licence: string; text: string }

const here = import.meta.dirname
const read = (path: string) => readFileSync(path, 'utf8').replaceAll('\r\n', '\n').trim()

const MIT = (holder: string) => `MIT License

Copyright (c) ${holder}

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.`

// The packages that come without a file of their licence, with who holds the copyright.
const without: Record<string, string> = {
  '@iconify-json/fluent': MIT('2020 Microsoft Corporation'),
  '@wailsio/runtime': MIT('2018-Present Lea Anthony'),
}
const names: Record<string, string> = { '@iconify-json/fluent': 'Fluent UI System Icons' }

const licenceFiles = (dir: string) => readdirSync(dir).filter((f) => /^(licen[cs]e|copying|notice)(\.md|\.txt)?$/i.test(f))

function npmPackage(dir: string): Licence {
  const { name, version, license } = JSON.parse(read(join(dir, 'package.json')))
  const text = licenceFiles(dir).map((f) => read(join(dir, f)))
  if (!text.length && !without[name]) throw new Error(`${name} has no file with its licence: add its text to licences.ts`)
  return { name: names[name] ?? name, version, licence: license, text: text.join('\n\n----\n\n') || without[name] }
}

// The licence a text is, by its own words.
const kind = (text: string) =>
  /Apache License/.test(text) ? 'Apache-2.0' : /Redistribution and use in source/.test(text) ? 'BSD-3-Clause' : /MIT License|Permission is hereby granted/.test(text) ? 'MIT' : 'See its text'

function goModules(): Licence[] {
  const versions = new Map([...read(join(here, '../go.mod')).matchAll(/^\t(\S+) v(\S+)/gm)].map((m) => [m[1], m[2]]))
  const dir = join(here, '../licences')
  return readdirSync(dir).map((file) => {
    const name = file.slice(0, -'.txt'.length).replaceAll('+', '/')
    const text = read(join(dir, file))
    return { name, version: versions.get(name) ?? '', licence: kind(text), text }
  })
}

const goItself = () => ({ name: 'Go', version: '', licence: 'BSD-3-Clause', text: read(join(here, '../licences/golang.org+x+text.txt')) })

/** The package a module of the bundle belongs to: the innermost node_modules on its way. */
function packageOf(id: string): string | null {
  const m = id.replaceAll('\\', '/').match(/^\0?(.*\/node_modules\/(?:@[^/]+\/)?[^/?]+)/)
  return m && existsSync(join(m[1], 'package.json')) ? m[1] : null
}

function list(dirs: Iterable<string>) {
  // The icons and Tailwind's styles are compiled in without a module of their package.
  const all = new Set([...dirs, ...['@iconify-json/fluent', 'tailwindcss'].map((p) => join(here, 'node_modules', p))])
  const others = [...[...all].map(npmPackage), ...goModules(), goItself()].sort((a, b) => a.name.replace('@', '').localeCompare(b.name.replace('@', ''), 'en'))
  return JSON.stringify([{ name: 'Taktwin', version: '', licence: 'Apache-2.0', text: `${read(join(here, '../NOTICE'))}\n\n----\n\n${read(join(here, '../LICENSE'))}` }, ...others])
}

export default function licences(): Plugin {
  return {
    name: 'taktwin:licences',
    configureServer(server) {
      server.middlewares.use('/licences.json', (_req, res) => {
        const { dependencies } = JSON.parse(read(join(here, 'package.json')))
        res.setHeader('Content-Type', 'application/json')
        res.end(list(Object.keys(dependencies).map((name) => join(here, 'node_modules', name))))
      })
    },
    generateBundle(_options, bundle) {
      const dirs = new Set<string>()
      for (const chunk of Object.values(bundle)) if (chunk.type === 'chunk') for (const id of Object.keys(chunk.modules)) dirs.add(packageOf(id) ?? '')
      dirs.delete('')
      this.emitFile({ type: 'asset', fileName: 'licences.json', source: list(dirs) })
    },
  }
}
