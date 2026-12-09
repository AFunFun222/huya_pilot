<script setup lang="ts">
import { computed, ref } from 'vue'
import { marked } from 'marked'
import type { Message, Step } from '../types'

const props = defineProps<{
  message: Message
  step: Step | undefined
  disabled: boolean
  interactive?: boolean
}>()

const emit = defineEmits<{
  (e: 'confirm', step: number, decision: string, comment: string): void
  (e: 'run', step: number): void
}>()

const comment = ref('')
const html = computed(() => marked.parse(props.message.content || '', { async: false }) as string)
const waiting = computed(() => props.step?.status === 'waiting_human')
const statusText = computed(() => {
  if (waiting.value) return '等待确认'
  const map: Record<string, string> = {
    pending: '未开始',
    running: '执行中',
    succeeded: '已确认',
    failed: '失败',
    skipped: '已跳过',
  }
  return map[props.step?.status || ''] || '未开始'
})

function act(decision: string) {
  emit('confirm', props.message.related_step, decision, comment.value.trim())
  if (decision !== 'revise') comment.value = ''
}
</script>

<template>
  <div class="gate-card" :class="{ done: !waiting }">
    <div class="gate-head">
      <span class="gate-dot"></span>
      {{ statusText }} · 第 {{ message.related_step }} 步
    </div>
    <div class="markdown" v-html="html"></div>
    <template v-if="waiting && !disabled && interactive !== false">
      <textarea
        v-model="comment"
        placeholder="可选：修改意见；第 5 步填 tdd / sdd，第 12 步填 a / b"
      ></textarea>
      <div class="gate-actions">
        <button class="btn primary" @click="act('approve')">确认并继续</button>
        <button class="btn" @click="act('revise')">提交修改意见</button>
        <button class="btn ghost" @click="act('redo')">打回重做</button>
        <button class="btn ghost" @click="emit('run', message.related_step)">重跑本步</button>
      </div>
    </template>
  </div>
</template>
