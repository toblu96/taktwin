import { ref } from 'vue'

// A list whose rows a person can put in another order: by a row's grip, dragged within the
// list, and from its menu with Move up and Move down, which the keyboard reaches. Each list
// keeps one of these for its rows (UiListRow), so that a row dragged from one list does not
// drop into another, such as the steps inside a repeat.
export type ListOrder = ReturnType<typeof useListOrder>

export function useListOrder(move: (from: number, to: number) => void) {
  // grabbed is the row whose grip the pointer pressed: only it may be dragged, so that dragging
  // in a field selects text instead.
  const grabbed = ref<number | null>(null)
  const dragged = ref<number | null>(null)
  const over = ref<number | null>(null)
  function end() {
    grabbed.value = dragged.value = over.value = null
  }
  return {
    grabbed,
    dragged,
    over,
    move,
    start(i: number, e: DragEvent) {
      if (grabbed.value !== i) return e.preventDefault()
      e.stopPropagation()
      dragged.value = i
      e.dataTransfer?.setData('text/plain', String(i))
      if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move'
    },
    enter(i: number, e: DragEvent) {
      if (dragged.value === null) return
      e.preventDefault()
      e.stopPropagation()
      over.value = i
    },
    // A drop is this list's only where the row came from it; else it goes on to the list
    // around, such as a step dropped onto the steps inside a repeat.
    drop(i: number, e: DragEvent) {
      if (dragged.value === null) return
      e.preventDefault()
      e.stopPropagation()
      if (dragged.value !== i) move(dragged.value, i)
      end()
    },
    end,
  }
}

// moveIn moves an entry of a list to another place in it.
export function moveIn<T>(list: T[], from: number, to: number) {
  if (to < 0 || to >= list.length || from === to) return
  const [entry] = list.splice(from, 1)
  list.splice(to, 0, entry)
}
