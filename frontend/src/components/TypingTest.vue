<script setup lang="ts">

  import { ref } from 'vue';
  import { useEventListener } from '@vueuse/core';
  import Prompt from '@/assets/js/prompt';
  import keydownEventListener from '../assets/js/typing';

  const result = ref();

  const props = defineProps(['promptText', 'language']);
  const prompt = ref<Prompt>(new Prompt('', props.language.name.toLowerCase()));

  console.log(props.language)

  const data = await fetch(
    `/api/v2/code?language=${props.language.name}&extension=${props.language.extensions[0].replace(".", "")}`
  ).then(async response => {
    if (response.status === 200) {
      return await response.json();
    } else {
      console.log(await response.text())
      return null;
    }
  }).catch(error => {
    console.log(error)
    return null;
  })

  result.value = data;

  const codePrompt = data?.text;

  prompt.value = new Prompt(codePrompt, props.language.name.toLowerCase());


  let timer = 0;
  const time = ref(30);
  const timerStarted = ref(false);

  const resultsDisplay = ref(false);
  const results = ref();

  useEventListener(window, 'keydown', (e) => {

    if (!prompt.value) {
      return;
    }

    console.log(typeof e);

    if (!timerStarted.value) {
      timer = setInterval(() => {
        time.value--;
        if (time.value == 0) {
          clearInterval(timer);
          results.value = prompt.value.results();
          resultsDisplay.value = true;
        }
      }, 1000);
      timerStarted.value = true;
    }

    keydownEventListener(e, prompt)

    const lastLine = prompt.value.lines.length - 1;
    // @ts-expect-error - List access using length
    const lastWord = prompt.value.lines[lastLine].words.length - 1;
    // @ts-expect-error - List access using length
    const lastCharacter = prompt.value.lines[lastLine].words[lastWord].characters.length - 1;
    if (prompt.value.currentCharacter(lastLine, lastWord, lastCharacter)) {
      console.log("Finished!");
    }
  });

</script>

<template>
  <div class="">
    <div class="" :key="prompt.promptRaw" ref="refesh" v-if="prompt != null">

      <div>Time: {{ time }} seconds</div>
      <div v-if="resultsDisplay">
        <span>Results: {{ results }} WPM</span>
      </div>

      <div class="flex flex-col mb-3">
        <div>
          <a :href="`https://github.com/${result.owner}/${result.repo}`"
            class="underline text-blue-600 hover:text-blue-800 visited:text-purple-600" target="_blank">
            {{ result.owner }}/{{ result.repo }}
          </a>
        </div>
        <div>
          <a :href="`https://github.com/${result.owner}/${result.repo}/blob/main/${result.path}#L${result.lineStart}-L${result.lineEnd}`"
            class="underline text-blue-600 hover:text-blue-800 visited:text-purple-600" target="_blank">
            {{ result.path }} L{{ result.lineStart }}:{{ result.lineEnd }}
          </a>
        </div>
      </div>
      <ChallengeBlock :prompt="prompt" />
    </div>
    <div v-else>Please select a language.</div>
  </div>
</template>
