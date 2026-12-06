<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import type { Detail, StreamEvent } from '../types'

const props = defineProps<{
  detail: Detail
  events: StreamEvent[]
  stepNo: number
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'run', step: number, clean: boolean): void
}>()

const body = ref<HTMLElement | null>(null)

const filtered = computed(() => {
  if (!props.stepNo) return props.events
  const step = props.detail.steps.find((s) => s.step_no === props.stepNo)
  if (!step) return []
  return props.events.filter((ev) => ev.step_id === step.id)
})

watch(
  () => filtered.value.length,
  async () => {
    await nextTick()
    if (body.value) body.value.scrollTop = body.value.scrollHeight
  },
)

function payloadOf(ev: StreamEvent): Record<string, unknown> | null {
  return ev.payload && typeof ev.payload === 'object' ? (ev.payload as Record<string, unknown>) : null
}

function textOf(ev: StreamEvent): string {
  if (ev.type === 'requirement.updated') return '需求状态已更新'
  if (ev.type === 'message.created') return '新消息'
  const p = payloadOf(ev)
  if (!p) return ''
  if (typeof p.text === 'string' && p.text) return p.text
  if (typeof p.error === 'string' && p.error) return p.error
  if (typeof p.summary === 'string' && p.summary) return p.summary
  if (typeof p.title === 'string' && p.title) return p.title
  if (typeof p.path === 'string' && p.path) return p.path
  return ''
}

function toolOf(ev: StreamEvent): string {
  const p = payloadOf(ev)
  if (!p) return ''
  if (typeof p.tool_name === 'string' && p.tool_name) {
    return `${p.tool_name} ${String(p.tool_input || '')}`.trim()
  }
  return ''
}

function timeOf(ev: StreamEvent): string {
  return new Date(ev.created_at * 1000).toLocaleTimeString()
}

async function copyPath(path: string) {
  try {
    await navigator.clipboard.writeText(path)
  } catch {
    /* clipboard unavailable */
  }
}
</script>

<template>
  <aside class="drawer">
    <div class="drawer-header">
      <div>
        <div class="drawer-title">执行详情</div>
        <div class="drawer-sub">
          {{ stepNo ? `第 ${stepNo} 步` : '全部事件' }} · {{ filtered.length }} 条
        </div>
      </div>
      <div class="drawer-actions">
        <button class="btn" :disabled="!stepNo" @click="emit('run', stepNo, false)">重跑</button>
        <button class="btn ghost" :disabled="!stepNo" @click="emit('run', stepNo, true)">干净重跑</button>
        <button class="btn ghost" @click="emit('close')">关闭</button>
      </div>
    </div>

    <div ref="body" class="drawer-body">
      <div v-for="ev in filtered" :key="ev.id" class="event">
        <div class="event-meta">{{ ev.type }} · {{ timeOf(ev) }}</div>
        <div v-if="textOf(ev)" class="event-text">{{ textOf(ev) }}</div>
        <pre v-if="toolOf(ev)" class="tool">{{ toolOf(ev) }}</pre>
      </div>
      <div v-if="!filtered.length" class="empty-chat">暂无执行事件</div>
    </div>

    <div class="drawer-section">
      <div class="group-title">产物 · {{ detail.artifacts.length }}</div>
      <div v-for="a in detail.artifacts" :key="a.id" class="artifact-row">
        <span class="artifact-kind">{{ a.kind }}</span>
        <span class="artifact-path" :title="a.path">{{ a.path }}</span>
        <button class="btn ghost tiny" @click="copyPath(a.path)">复制</button>
      </div>
      <div v-if="!detail.artifacts.length" class="group-empty">暂无产物</div>
    </div>
  </aside>
</template>
