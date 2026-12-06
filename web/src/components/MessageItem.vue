<script setup lang="ts">
import { computed } from 'vue'
import { marked } from 'marked'
import type { Message } from '../types'

const props = defineProps<{
  message: Message
}>()

const html = computed(() => {
  const text = (props.message.content || '')
    .replace(/<script[\s\S]*?<\/script>/gi, '')
    .replace(/<style[\s\S]*?<\/style>/gi, '')
  return marked.parse(text, { async: false }) as string
})
</script>

<template>
  <div class="msg" :class="message.role">
    <div v-if="message.role !== 'user'" class="avatar">AI</div>
    <div class="bubble" :class="message.role">
      <div v-if="message.role === 'user'" class="plain">{{ message.content }}</div>
      <div v-else class="markdown" v-html="html"></div>
    </div>
  </div>
</template>
