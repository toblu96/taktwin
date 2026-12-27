import { computed, ref, shallowRef } from 'vue'
import type { Finding, Place } from '../../../bindings/github.com/toblu96/taktwin/internal/review'
import type { ReviewResult } from '../../../bindings/github.com/toblu96/taktwin/internal/simapp'
import type { Advice } from '../../state/mentor'

// A look over a program: three ideas at most, the most useful first, so that there is an end to
// it. They stay the same while the program is changed, and each is ticked off once nothing of it
// is left. What else there was comes only with another look.
export interface Idea {
  finding: Finding
  done: boolean
}
const AT_ONCE = 3
const WORDS = ['No', 'One', 'Two', 'Three']

export function useReview(look: () => Promise<ReviewResult>) {
  const ideas = shallowRef<Idea[] | null>(null)
  const picked = ref('')
  // How many ideas there are besides those shown.
  const more = ref(0)

  function show(all: Finding[]) {
    ideas.value = all.slice(0, AT_ONCE).map((finding) => ({ finding, done: false }))
    more.value = Math.max(0, all.length - AT_ONCE)
    picked.value = ideas.value[0]?.finding.rule ?? ''
  }
  async function start() {
    const r = await look()
    if (r.ok) show(r.findings ?? [])
    return r.ok
  }

  // Looks again after a change. While the program does not read as one, the ideas stay as they
  // are.
  async function follow() {
    if (!ideas.value) return
    const r = await look()
    if (!r.ok || !ideas.value) return
    const all = r.findings ?? []
    ideas.value = ideas.value.map((i) => {
      const now = all.find((f) => f.rule === i.finding.rule)
      return { finding: now ?? i.finding, done: !now }
    })
    more.value = all.filter((f) => !ideas.value!.some((i) => i.finding.rule === f.rule)).length
    if (ideas.value.find((i) => i.finding.rule === picked.value)?.done) picked.value = ideas.value.find((i) => !i.done)?.finding.rule ?? ''
  }

  const left = computed(() => ideas.value?.filter((i) => !i.done) ?? [])
  const current = computed(() => left.value.find((i) => i.finding.rule === picked.value) ?? left.value[0])

  // What Takt and Twin say meanwhile: works says that the program passed its check, and check
  // checks it again.
  function advice(go: (at: Place) => unknown, works: boolean, check?: () => unknown): Advice | null {
    if (!ideas.value) return null
    const again = more.value ? { label: 'Look again', run: start } : undefined
    const n = ideas.value.length
    if (!n) return { mood: 'happy', title: 'Nothing to tidy up', text: 'We looked it over, and would leave it as it is.' }
    if (!left.value.length)
      return {
        mood: 'happy',
        title: ['', 'That’s done', 'Both done', 'All three done'][n],
        text: check ? 'Does it still do its work? A check tells.' : 'Easier to read now, for you and for others.',
        action: check ? { label: 'Check it', run: check } : again,
        also: check ? again : undefined,
      }
    const at = current.value?.finding.places?.[0]
    return {
      mood: 'search',
      title: left.value.length < n ? `${WORDS[left.value.length]} left` : `${WORDS[n]} idea${n === 1 ? '' : 's'}`,
      text: works ? 'It passed its check. Take what helps you.' : 'This is about reading and changing it, not about whether it works.',
      action: at && { label: `Show me line ${at.line}`, run: () => go(at) },
    }
  }

  return { ideas, picked, more, start, follow, advice, close: () => (ideas.value = null) }
}
