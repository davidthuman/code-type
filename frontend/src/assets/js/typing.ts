import type { Ref } from 'vue'
import type Prompt from '@/assets/js/prompt'

const keydownEventListener = (e: KeyboardEvent, prompt: Ref<Prompt>) => {
  console.log(e.key)

  switch (e.key) {
    case 'Tab':
      e.preventDefault()
      prompt.value.tab()
      break
    case 'Backspace':
      prompt.value.backspace()
      break
    case 'Enter':
      prompt.value.enter()
      break
    case ' ':
      e.preventDefault()
      prompt.value.space()
      break
    case 'Space':
      e.preventDefault()
      prompt.value.space()
      break
    case 'Shift':
      break
    case 'CapsLock':
      break
    case "'":
      e.preventDefault()
      prompt.value.setInput("'")
      break
    default:
      prompt.value.setInput(e.key)
      break
  }
}

export default keydownEventListener
