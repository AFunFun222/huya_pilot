<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import type { Detail, StreamEvent } from '../types'

const props = defineProps<{
  detail: Detail
  events: StreamEvent[]
  stepNo: number
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'run', step: number, clean: boolean): void
  (e: 'rollback', step: number): void
  (e: 'skip', step: number): void
}>()

const body = ref<HTMLElement | null>(null)
const now = ref(Date.now())
const expanded = reactive<Record<number, boolean>>({})
let timer: number | undefined

onMounted(() => {
  timer = window.setInterval(() => {
    now.value = Date.now()
  }, 1000)
})

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})

const filtered = computed(() => {
  if (!props.stepNo) return props.events
  const step = props.detail.steps.find((s) => s.step_no === props.stepNo)
  if (!step) return []
  return props.events.filter((ev) => ev.step_id === step.id)
})

const currentStep = computed(() => props.detail.steps.find((s) => s.step_no === props.stepNo))
const stepRunning = computed(() => currentStep.value?.status === 'running')
const requirementRunning = computed(() => props.detail.requirement.status === 'running')
const visible = computed(() => filtered.value.filter(isMeaningful))
const elapsed = computed(() => {
  const started = currentStep.value?.started_at || 0
  if (!stepRunning.value || !started) return ''
  const total = Math.max(0, Math.floor(now.value / 1000) - started)
  const minutes = Math.floor(total / 60)
  const seconds = total % 60
  if (minutes >= 60) {
    const hours = Math.floor(minutes / 60)
    return `${hours}:${String(minutes % 60).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
  }
  return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
})
const liveActivity = computed(() => {
  for (let i = visible.value.length - 1; i >= 0; i--) {
    const ev = visible.value[i]
    const line = toolLineOf(ev) || textOf(ev)
    if (line) return truncate(line, 90)
  }
  return ''
})

watch(
  () => visible.value.length,
  async () => {
    await nextTick()
    if (body.value) body.value.scrollTop = body.value.scrollHeight
  },
)

const valuableTools = new Set([
  'Bash',
  'Write',
  'Edit',
  'MultiEdit',
  'Grep',
  'Glob',
  'Task',
  'Agent',
  'Skill',
  'WebFetch',
  'WebSearch',
  'NotebookEdit',
])

function truncate(text: string, max: number): string {
  const oneLine = text.replace(/\s+/g, ' ').trim()
  return oneLine.length > max ? `${oneLine.slice(0, max)}…` : oneLine
}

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

function toolLineOf(ev: StreamEvent): string {
  const p = payloadOf(ev)
  if (!p || p.stream_type !== 'tool') return ''
  const name = typeof p.tool_name === 'string' ? p.tool_name : ''
  if (!valuableTools.has(name)) return ''
  const raw = typeof p.tool_input === 'string' ? p.tool_input : ''
  const fields = toolFields[name] || defaultToolFields
  let detail = ''
  try {
    const input = JSON.parse(raw) as Record<string, unknown>
    detail = pickField(input, fields)
  } catch {
    /* 流式输入可能被截断，退化为正则提取 */
  }
  if (!detail) detail = pickFromRaw(raw, fields)
  if (!detail) detail = raw
  return detail ? `${name} · ${truncate(detail, 220)}` : name
}

const defaultToolFields = ['file_path', 'path', 'command', 'pattern', 'query', 'description', 'url', 'notebook_path']
const toolFields: Record<string, string[]> = {
  Bash: ['command'],
  Grep: ['pattern', 'path'],
  Glob: ['pattern', 'path'],
  Read: ['file_path', 'path'],
  Write: ['file_path', 'path'],
  Edit: ['file_path', 'path'],
  MultiEdit: ['file_path', 'path'],
  Task: ['description', 'prompt'],
  Agent: ['description', 'prompt'],
  Skill: ['skill', 'name'],
  WebFetch: ['url'],
  WebSearch: ['query'],
}

function pickField(input: Record<string, unknown>, fields: string[]): string {
  for (const field of fields) {
    const value = input[field]
    if (typeof value === 'string' && value.trim()) return value
  }
  return ''
}

function pickFromRaw(raw: string, fields: string[]): string {
  for (const field of fields) {
    const match = raw.match(new RegExp(`"${field}"\\s*:\\s*"([^"]*)"`))
    if (match && match[1]) return match[1].replace(/\\n/g, '\n').replace(/\\"/g, '"').replace(/\\\\/g, '\\')
  }
  return ''
}

function isMeaningful(ev: StreamEvent): boolean {
  if (ev.type === 'step.log') {
    const p = payloadOf(ev)
    if (!p) return false
    if (p.stream_type === 'assistant') {
      return typeof p.text === 'string' && p.text.trim() !== '' && !p.tool_name
    }
    if (p.stream_type === 'tool') {
      return toolLineOf(ev) !== ''
    }
    return false
  }
  return ['step.started', 'step.gate', 'step.finished', 'step.failed', 'artifact.created'].includes(ev.type)
}

function labelOf(ev: StreamEvent): string {
  switch (ev.type) {
    case 'step.started':
      return '开始执行'
    case 'step.gate':
      return '等待确认'
    case 'step.finished':
      return '步骤完成'
    case 'step.failed':
      return '步骤失败'
    case 'artifact.created':
      return '生成产物'
    default:
      return ''
  }
}

function isThinking(ev: StreamEvent): boolean {
  const p = payloadOf(ev)
  return ev.type === 'step.log' && p?.stream_type === 'assistant' && typeof p.text === 'string' && !!p.text.trim()
}

function canExpand(ev: StreamEvent): boolean {
  return isThinking(ev) && Array.from(textOf(ev)).length > 200
}

function displayText(ev: StreamEvent): string {
  const text = textOf(ev)
  if (!isThinking(ev) || expanded[ev.id]) return text
  const chars = Array.from(text)
  return chars.length > 200 ? `${chars.slice(0, 200).join('')}…` : text
}

function toggleExpand(id: number) {
  expanded[id] = !expanded[id]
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
          {{ stepNo ? `第 ${stepNo} 步` : '全部事件' }} · {{ visible.length }} 条
          <template v-if="stepRunning"> · 执行中 {{ elapsed }}</template>
        </div>
        <div v-if="stepRunning && liveActivity" class="drawer-live">
          <span class="spinner"></span>{{ liveActivity }}
        </div>
      </div>
      <div class="drawer-actions">
        <button
          class="btn"
          :disabled="!stepNo || requirementRunning || stepRunning || (stepNo > 0 && stepNo > detail.requirement.current_step)"
          title="将本步及之后的步骤重置为未开始"
          @click="emit('rollback', stepNo)"
        >
          回退到此步
        </button>
        <button
          class="btn"
          :disabled="!stepNo || stepRunning || (stepNo > 0 && stepNo > detail.requirement.current_step)"
          title="跳过本步并进入下一步"
          @click="emit('skip', stepNo)"
        >
          跳过本步
        </button>
        <button class="btn" :disabled="!stepNo" @click="emit('run', stepNo, false)">重跑</button>
        <button class="btn ghost" :disabled="!stepNo" @click="emit('run', stepNo, true)">干净重跑</button>
        <button class="btn ghost" @click="emit('close')">关闭</button>
      </div>
    </div>

    <div ref="body" class="drawer-body">
      <div v-for="ev in visible" :key="ev.id" class="event">
        <div v-if="labelOf(ev)" class="event-meta">{{ labelOf(ev) }}</div>
        <div v-if="toolLineOf(ev)" class="event-tool">{{ toolLineOf(ev) }}</div>
        <div v-if="textOf(ev)" class="event-text">{{ displayText(ev) }}</div>
        <button v-if="canExpand(ev)" class="event-expand" @click="toggleExpand(ev.id)">
          {{ expanded[ev.id] ? '收起' : '展开全文' }}
        </button>
      </div>
      <div v-if="!visible.length" class="empty-chat">暂无执行输出</div>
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
