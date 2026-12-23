import { computed, ref } from 'vue'

// Questions over the page, in the app's own dialog, which AskDialog shows in each window. One
// shows at a time; another asked meanwhile waits for its turn. Never use confirm(), alert() or
// prompt(): a webview does not show them on a Mac.

export interface Question {
  id: number
  // What is asked, as a short question, and what it means.
  title: string
  text?: string
  // The answers to choose from, the main one first, and what answers nothing.
  answers: string[]
  cancel: string
  // Something is lost by the main answer, so it is red and not a press of Enter away.
  danger?: boolean
  answer: (value: string | null) => void
}

const waiting = ref<Question[]>([])
export const question = computed<Question | null>(() => waiting.value[0] ?? null)

let asked = 0
function put(q: Omit<Question, 'id' | 'answer'>): Promise<string | null> {
  return new Promise((resolve) => {
    const id = ++asked
    const answer = (value: string | null) => {
      waiting.value = waiting.value.filter((w) => w.id !== id)
      resolve(value)
    }
    waiting.value = [...waiting.value, { ...q, id, answer }]
  })
}

// ask asks before something is done, and says whether the action was chosen.
export async function ask(q: { title: string; text?: string; action: string; danger?: boolean }): Promise<boolean> {
  return (await put({ title: q.title, text: q.text, answers: [q.action], cancel: 'Cancel', danger: q.danger })) === q.action
}

// choose asks which of several actions to take, the main one first, and gives the one chosen,
// or null for Cancel.
export const choose = (q: { title: string; text?: string; actions: string[]; danger?: boolean }): Promise<string | null> =>
  put({ title: q.title, text: q.text, answers: q.actions, cancel: 'Cancel', danger: q.danger })

// tell shows what went wrong, where the page has no place for it.
export async function tell(title: string, text: string) {
  await put({ title, text, answers: [], cancel: 'Close' })
}

// Answers nothing to every question still open, as when another project opens: they were about
// the one before.
export function dropQuestions() {
  for (const q of waiting.value) q.answer(null)
}
