<script setup lang="ts">

  import { ref } from 'vue';

  import { parse } from 'yaml';

  const model = defineModel()

  // Pull YAML file of supported languages
  const languages = ref(await fetch(
    'https://raw.githubusercontent.com/github-linguist/linguist/refs/heads/main/lib/linguist/languages.yml'
  )
    .then(async (response) => {
      if (!response.ok) {
        return [];
      }
      const yamlText = await response.text();
      const langObj = parse(yamlText);
      return Object.keys(langObj).map(key => ({ name: key, ...langObj[key] }));
    })
    .catch((error) => {
      console.error(error);
      return [];
    })
  );

  console.log(languages.value);

</script>

<template>

  <div class="flex gap-3">
    <Select v-model="model" size="small" :options="languages" optionLabel="name" filter
      placeholder="Select a Language" />
  </div>

</template>
