import { ref, computed } from 'vue'
import { defineStore } from 'pinia'

export const useThemeStore = defineStore('theme', () => {
  const isDarkMode = ref(false)

  if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
    document.documentElement.classList.add('my-app-dark')
    isDarkMode.value = true
  }

  const darkModeIcon = computed(() => (isDarkMode.value ? 'oi oi-sun' : 'oi oi-moon'))

  function toggleDarkMode() {
    document.documentElement.classList.toggle('my-app-dark')
    isDarkMode.value = !isDarkMode.value
  }

  return { isDarkMode, darkModeIcon, toggleDarkMode }
})
