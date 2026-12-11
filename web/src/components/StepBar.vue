<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import type { Step } from '../types'

defineProps<{
  steps: Step[]
  current: number
}>()

const emit = defineEmits<{
  (e: 'select', no: number): void
}>()

const titles = [
  '分支',
  '需求文档',
  '解析',
  '分析',
  '问答',
  '半径复查',
  '拆分',
  '配置',
  '编码',
  '测试',
  '交付',
  '监控',
]

const keyTitles: Record<string, string> = {
  branch: '分支',
  requirement_md: '需求文档',
  parse: '解析',
  analysis: '分析',
  grill: '问答',
  review_radius: '半径复查',
  split: '拆分',
  config_docs: '配置',
  code: '编码',
  test: '测试',
  deliver: '交付',
  monitor: '监控',
}

const now = ref(Date.now())
let timer: number | undefined

onMounted(() => {
  timer = window.setInterval(() => {
    now.value = Date.now()
  }, 1000)
})

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})

function title(s: Step): string {
  return keyTitles[s.step_key] || titles[s.step_no - 1] || ''
}

function elapsed(startedAt: number): string {
  if (!startedAt) return ''
  const total = Math.max(0, Math.floor(now.value / 1000) - startedAt)
  const minutes = Math.floor(total / 60)
  const seconds = total % 60
  if (minutes >= 60) {
    return `${Math.floor(minutes / 60)}h${String(minutes % 60).padStart(2, '0')}m`
  }
  return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
}
</script>

<template>
  <div class="stepbar">
    <button
      v-for="s in steps"
      :key="s.id"
      class="step"
      :class="[s.status, { current: s.step_no === current }]"
      :title="`第 ${s.step_no} 步 · ${title(s)} · ${s.status}${s.status === 'running' ? ' · 已用时 ' + elapsed(s.started_at) : ''}`"
      @click="emit('select', s.step_no)"
    >
      <span class="no">{{ s.step_no }}</span>{{ title(s) }}
      <span v-if="s.status === 'running'" class="step-live">
        <span class="spinner"></span>{{ elapsed(s.started_at) }}
      </span>
    </button>
  </div>
</template>