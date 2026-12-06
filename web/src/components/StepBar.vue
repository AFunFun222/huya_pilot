<script setup lang="ts">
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
  '编码',
  '配置',
  '测试',
  '交付',
  '监控',
]

function title(no: number): string {
  return titles[no - 1] || ''
}
</script>

<template>
  <div class="stepbar">
    <button
      v-for="s in steps"
      :key="s.id"
      class="step"
      :class="[s.status, { current: s.step_no === current }]"
      :title="`第 ${s.step_no} 步 · ${title(s.step_no)} · ${s.status}`"
      @click="emit('select', s.step_no)"
    >
      <span class="no">{{ s.step_no }}</span>{{ title(s.step_no) }}
    </button>
  </div>
</template>
