<script setup lang="ts">

  import { ref } from 'vue';
  import TypingTest from './TypingTest.vue';

  const language = ref(null);
  const refreshKey = ref(0);


</script>

<template>
  <div class="p-5 flex flex-col gap-5">
    <div class="font-bold">Code Type</div>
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
