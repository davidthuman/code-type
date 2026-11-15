<script setup lang="ts">

  import { ref, watch } from 'vue';
  import { storeToRefs } from 'pinia';

  import TypingTest from './TypingTest.vue';
  import { useThemeStore } from '@/stores/theme.ts';

  import lightCodeTheme from 'highlight.js/styles/github.css?inline'
  import darkCodeTheme from 'highlight.js/styles/github-dark.css?inline'

  const themeStore = useThemeStore()

  const { isDarkMode } = storeToRefs(themeStore)

  const hljsStyle = document.createElement('style')
  hljsStyle.id = 'hljs-theme'
  document.head.appendChild(hljsStyle)

  const language = ref(null);
  const refreshKey = ref(0);

  import 'highlight.js/lib/common'
  watch((isDarkMode), (dark) => {
    hljsStyle.textContent = dark ? darkCodeTheme : lightCodeTheme
  }, { immediate: true })

</script>

<template>
  <div class="p-5 flex flex-col gap-5">
    <div class="flex flex-row justify-between">
      <div class="font-bold">Code Type</div>
      <Button :icon="themeStore.darkModeIcon" @click="themeStore.toggleDarkMode()" />
    </div>

    <div class="flex gap-3">
      <Suspense>
        <LanguageDropdown v-model="language" />
      </Suspense>
      <Button _icon="pi pi-home" size="small" aria-label="Save" label="Refresh" @click="refreshKey = refreshKey + 1"
        :disabled="language === null" />
    </div>

    <TypingTest :key="refreshKey" v-if="language !== null" :language="language" />
    <div v-else>Please select a language.</div>
  </div>
</template>
