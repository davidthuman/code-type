<script setup lang="ts">

  import { ref } from 'vue';

  const props = defineProps(['prompt']);

  const prompt = ref(props.prompt);

  import { useThemeStore } from '@/stores/theme.ts';
  const themeStore = useThemeStore()







</script>

<template>
  <div class="font-mono  border-2 p-5 rounded-md" style="white-space: pre-wrap;"
    v-bind:class="{ 'bg-surface-950': themeStore.isDarkMode, 'bg-surface-50': !themeStore.isDarkMode }">
    <div v-for="line in prompt.lines" :id="`line-${line.index}`" :key="line.index">
      <span v-for="word in line.words" :id="`line-${line.index}-word-${word.index}`" :key="word.index"
        :class="[word.className]">
        <span v-for="character in word.allCharacters()"
          :id="`line-${line.index}-word-${word.index}-character-${character.index}`" :key="character.index"
          v-bind:class="['', word.className, {
            'finished': character.finished() || prompt.passCharacter(line.index, word.index, character.index),
            'not-finished': (!character.finished() && !character.extra) || !prompt.passCharacter(line.index, word.index, character.index),
            'correct': character.correct() && (character.finished() || prompt.passCharacter(line.index, word.index, character.index)),
            'not-correct': !character.correct() && (character.finished() || prompt.passCharacter(line.index, word.index, character.index)),
            'extra': character.extra,
            'current-character': prompt.currentCharacter(line.index, word.index, character.index),

          }]">
          {{ character.characterRaw === '\n'
            ? ' '
            : (character.finished() ? character.input : character.characterRaw)
          }}
        </span>
      </span>
    </div>
  </div>
</template>

<style>
.current-character {
  animation: blink 0.60s infinite alternate;
}

@keyframes blink {
  from {
    background-color: rgba(255, 255, 255, 0);
  }

  to {
    background-color: rgb(183, 215, 255);
  }
}

.not-finished {
  color: color-mix(in srgb, currentColor 50%, transparent) !important;
}

.not-correct {
  color: rgb(255, 94, 94) !important;
}

.extra {
  color: rgb(255, 94, 94) !important;
}

.hljs-comment.finished {
  color: green !important;
}

.hljs-comment.not-finished {
  color: rgba(0, 128, 0, .50) !important;
}

.hljs-comment.not-correct {
  color: rgb(255, 94, 94) !important;
}
</style>
