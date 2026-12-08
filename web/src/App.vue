<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import Sidebar from './components/Sidebar.vue'
import StepBar from './components/StepBar.vue'
import ChatPanel from './components/ChatPanel.vue'
import ExecutionDrawer from './components/ExecutionDrawer.vue'
import NewRequirementDialog from './components/NewRequirementDialog.vue'
import DeleteRequirementDialog from './components/DeleteRequirementDialog.vue'
import DevModeDialog from './components/DevModeDialog.vue'
import DocumentViewer from './components/DocumentViewer.vue'
import GrillQuestionsDialog from './components/GrillQuestionsDialog.vue'
import ServicePicker from './components/ServicePicker.vue'
import WelcomePanel from './components/WelcomePanel.vue'
import { api } from './api'
import type { CreatePayload, Detail, GrillRound, Message, Requirement, StreamEvent } from './types'

const requirements = ref<Requirement[]>([])
const selectedId = ref<number | null>(null)
const detail = ref<Detail | null>(null)
const messages = ref<Message[]>([])
const events = ref<StreamEvent[]>([])
const error = ref('')
const acting = ref(false)
const showNew = ref(false)
const showDelete = ref(false)
const showDocs = ref(false)
const showDev = ref(false)
const showPicker = ref(false)
const grillOpen = ref(false)
const grillRound = ref<GrillRound | null>(null)
const lastGrillId = ref(0)
const drawerOpen = ref(false)
const drawerStep = ref(0)
let source: EventSource | null = null

const statusText: Record<string, string> = {
  draft: '待开始',
  running: '执行中',
  waiting_human: '等待确认',
  failed: '失败',
  completed: '已完成',
  archived: '已归档',
  aborted: '已终止',
}

const active = computed(() =>
  requirements.value.filter((r) => ['draft', 'running', 'waiting_human', 'failed'].includes(r.status)),
)
const history = computed(() => requirements.value.filter((r) => r.status === 'completed'))
const archived = computed(() => requirements.value.filter((r) => ['archived', 'aborted'].includes(r.status)))
const canStart = computed(() => {
  const s = detail.value?.requirement.status
  return !!s && !['completed', 'archived', 'aborted', 'running', 'waiting_human'].includes(s)
})
const startLabel = computed(() => {
  const s = detail.value?.requirement.status
  return s === 'draft' || !detail.value?.requirement.current_step ? '开始流程' : '继续执行'
})
const mainDocsReady = computed(() => detail.value?.repos[0]?.branch_status === 'created')
const mainDocsTitle = computed(() =>
  mainDocsReady.value
    ? `在 Finder 中显示：${detail.value?.main_docs_path || ''}`
    : '第 1 步创建分支后可打开主服务的需求目录',
)
const latestGrill = computed<Message | null>(() => {
  const idx = messages.value.map((m) => m.kind).lastIndexOf('questions')
  if (idx < 0) return null
  if (messages.value.slice(idx + 1).some((m) => m.role === 'user')) return null
  return messages.value[idx]
})
const canAnswer = computed(() => {
  const d = detail.value
  if (!d || !latestGrill.value) return false
  const step = d.steps.find((s) => s.step_no === 5)
  return d.requirement.current_step === 5 && step?.status === 'waiting_human'
})
const canFinishGrill = computed(() => {
  const d = detail.value
  if (!d) return false
  const step = d.steps.find((s) => s.step_no === 5)
  const hasQuestions = messages.value.some((m) => m.kind === 'questions')
  return (
    hasQuestions && !latestGrill.value && d.requirement.current_step === 5 && step?.status === 'waiting_human'
  )
})
const recommendedDevMode = computed(() => {
  for (let i = messages.value.length - 1; i >= 0; i--) {
    const m = messages.value[i]
    if (m.role !== 'assistant') continue
    const marker = m.content.match(/dev_mode\s*:\s*(tdd|sdd)/i)
    if (marker) return marker[1].toLowerCase()
    const hint = m.content.match(/推荐[^。\n]{0,120}?(tdd|sdd)/i)
    if (hint) return hint[1].toLowerCase()
  }
  return detail.value?.requirement.dev_mode || 'sdd'
})

async function refreshList() {
  requirements.value = await api.listRequirements('all')
}

async function refreshDetail() {
  if (!selectedId.value) return
  detail.value = await api.get(selectedId.value)
}

async function refreshMessages() {
  if (!selectedId.value) return
  messages.value = await api.messages(selectedId.value)
}

function closeStream() {
  source?.close()
  source = null
}

function connect(id: number) {
  closeStream()
  source = new EventSource(`/api/requirements/${id}/events`)
  source.onmessage = (event) => {
    try {
      onEvent(JSON.parse(event.data) as StreamEvent)
    } catch {
      /* ignore malformed event */
    }
  }
}

function onEvent(ev: StreamEvent) {
  events.value.push(ev)
  if (events.value.length > 1200) {
    events.value.splice(0, events.value.length - 1200)
  }
  switch (ev.type) {
    case 'message.created':
      void refreshMessages()
      break
    case 'requirement.updated':
    case 'step.started':
    case 'step.gate':
    case 'step.finished':
    case 'step.failed':
    case 'artifact.created':
      void refreshDetail()
      void refreshList()
      break
    default:
      break
  }
}

async function selectRequirement(id: number) {
  selectedId.value = id
  drawerOpen.value = false
  showPicker.value = false
  showDelete.value = false
  showDocs.value = false
  showDev.value = false
  grillOpen.value = false
  grillRound.value = null
  lastGrillId.value = 0
  events.value = []
  error.value = ''
  connect(id)
  try {
    await Promise.all([refreshDetail(), refreshMessages(), refreshList()])
  } catch (e) {
    error.value = e instanceof Error ? e.message : '加载需求失败'
  }
}

async function withAction(fn: () => Promise<void>) {
  if (acting.value) return
  acting.value = true
  error.value = ''
  try {
    await fn()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '操作失败'
  } finally {
    acting.value = false
  }
}

async function createRequirement(payload: CreatePayload) {
  await withAction(async () => {
    const created = await api.create(payload)
    showNew.value = false
    await refreshList()
    await selectRequirement(created.id)
  })
}

async function start() {
  if (!selectedId.value) return
  await withAction(async () => {
    await api.start(selectedId.value as number)
    await Promise.all([refreshDetail(), refreshList()])
  })
}

async function cancel() {
  if (!selectedId.value) return
  if (!window.confirm('确定终止这个需求吗？已执行的步骤记录会保留。')) return
  await withAction(async () => {
    await api.cancel(selectedId.value as number)
    await Promise.all([refreshDetail(), refreshList()])
  })
}

function openDelete() {
  error.value = ''
  showDelete.value = true
}

async function deleteRequirement(confirmName: string) {
  if (!selectedId.value) return
  const id = selectedId.value
  await withAction(async () => {
    const res = await api.deleteRequirement(id, confirmName)
    showDelete.value = false
    closeStream()
    selectedId.value = null
    detail.value = null
    messages.value = []
    events.value = []
    await refreshList()
    const next = active.value[0] || history.value[0]
    if (next) await selectRequirement(next.id)
    if (res.warning) error.value = res.warning
  })
}

async function send(text: string) {
  if (!selectedId.value) return
  await withAction(async () => {
    await api.sendMessage(selectedId.value as number, text)
    await refreshMessages()
  })
}

function parseGrill(message: Message): GrillRound | null {
  try {
    const round = JSON.parse(message.content) as GrillRound
    return round && Array.isArray(round.questions) && round.questions.length ? round : null
  } catch {
    return null
  }
}

function openGrill(message?: Message) {
  const target = message || latestGrill.value
  if (!target || !selectedId.value) return
  const round = parseGrill(target)
  if (!round) return
  grillRound.value = round
  grillOpen.value = true
  lastGrillId.value = target.id
}

async function submitGrill(text: string) {
  if (!selectedId.value) return
  await withAction(async () => {
    await api.sendMessage(selectedId.value as number, text)
    grillOpen.value = false
    grillRound.value = null
    await refreshMessages()
  })
}

function openDevMode() {
  error.value = ''
  showDev.value = true
}

async function finishGrill(mode: string) {
  if (!selectedId.value) return
  await withAction(async () => {
    await api.confirm(selectedId.value as number, 5, 'approve', mode)
    showDev.value = false
    await Promise.all([refreshDetail(), refreshMessages(), refreshList()])
  })
}

watch([latestGrill, canAnswer], () => {
  const message = latestGrill.value
  if (!message || !canAnswer.value || message.id === lastGrillId.value) return
  openGrill(message)
})

async function confirm(step: number, decision: string, comment: string) {
  if (!selectedId.value) return
  await withAction(async () => {
    await api.confirm(selectedId.value as number, step, decision, comment)
    await Promise.all([refreshDetail(), refreshMessages(), refreshList()])
  })
}

async function runStep(step: number, clean = false) {
  if (!selectedId.value || !step) return
  await withAction(async () => {
    await api.runStep(selectedId.value as number, step, clean)
    openDrawer(step)
    await refreshDetail()
  })
}

async function rollbackStep(step: number) {
  if (!selectedId.value || !step) return
  if (!window.confirm(`回退到第 ${step} 步？第 ${step} 步及之后的步骤会重置为未开始。`)) return
  const id = selectedId.value
  await withAction(async () => {
    await api.rollback(id, step)
    drawerOpen.value = false
    await Promise.all([refreshDetail(), refreshList()])
  })
}

async function onServicesConfirmed() {
  showPicker.value = false
  await withAction(async () => {
    await Promise.all([refreshDetail(), refreshList()])
  })
}

async function revealDocs() {
  if (!selectedId.value) return
  await withAction(async () => {
    await api.revealDocs(selectedId.value as number)
  })
}

function mergeEvents(list: StreamEvent[]) {
  const map = new Map<number, StreamEvent>()
  for (const ev of events.value) map.set(ev.id, ev)
  for (const ev of list) map.set(ev.id, ev)
  events.value = Array.from(map.values()).sort((a, b) => a.id - b.id)
}

async function openDrawer(no: number) {
  drawerStep.value = no
  drawerOpen.value = true
  if (!selectedId.value || !no) return
  try {
    const res = await api.stepLogs(selectedId.value, no)
    mergeEvents(res.events)
  } catch {
    /* logs are best-effort */
  }
}

onMounted(async () => {
  try {
    await refreshList()
    const first = active.value[0] || history.value[0]
    if (first) await selectRequirement(first.id)
  } catch (e) {
    error.value = e instanceof Error ? e.message : '初始化失败'
  }
})

onBeforeUnmount(closeStream)
</script>

<template>
  <div class="app">
    <Sidebar
      :active="active"
      :history="history"
      :archived="archived"
      :selected-id="selectedId"
      @select="selectRequirement"
      @create="showNew = true"
    />

    <main v-if="detail" class="main">
      <header class="topbar">
        <div>
          <h1>{{ detail.requirement.name }}</h1>
          <div class="meta">
            <span>{{ detail.requirement.branch_name }}</span>
            <span>{{ statusText[detail.requirement.status] || detail.requirement.status }}</span>
            <span>第 {{ detail.requirement.current_step }}/12 步</span>
            <span v-if="detail.requirement.dev_mode">{{ detail.requirement.dev_mode.toUpperCase() }}</span>
            <span>{{ detail.repos.length }} 个服务</span>
          </div>
        </div>
        <div class="topbar-actions">
          <button
            v-if="detail.repos.length"
            class="btn ghost"
            :disabled="acting || !mainDocsReady"
            :title="mainDocsTitle"
            @click="revealDocs"
          >
            打开需求目录
          </button>
          <button class="btn ghost" @click="showPicker = true">服务</button>
          <button v-if="canAnswer" class="btn primary" @click="openGrill()">回答问题</button>
          <button v-else-if="canFinishGrill" class="btn primary" @click="openDevMode">结束问答</button>
          <button class="btn ghost" @click="showDocs = true">文档</button>
          <button class="btn" @click="openDrawer(detail.requirement.current_step)">执行详情</button>
          <button class="btn primary" :disabled="acting || !canStart" @click="start">{{ startLabel }}</button>
          <button
            v-if="['running', 'waiting_human', 'failed'].includes(detail.requirement.status)"
            class="btn danger"
            :disabled="acting"
            @click="cancel"
          >
            终止
          </button>
          <button
            class="btn danger"
            :disabled="acting"
            title="删除需求及其工作区，执行中会先强制终止流程"
            @click="openDelete"
          >
            删除
          </button>
        </div>
      </header>

      <StepBar :steps="detail.steps" :current="detail.requirement.current_step" @select="openDrawer" />

      <div v-if="error" class="banner">{{ error }}</div>

      <ChatPanel
        :messages="messages"
        :detail="detail"
        :busy="acting"
        @send="send"
        @confirm="confirm"
        @run="runStep"
        @open-questions="openGrill"
      />
    </main>

    <main v-else class="main">
      <WelcomePanel @create="showNew = true" />
    </main>

    <ExecutionDrawer
      v-if="drawerOpen && detail"
      :detail="detail"
      :events="events"
      :step-no="drawerStep"
      @close="drawerOpen = false"
      @run="runStep"
      @rollback="rollbackStep"
    />

    <NewRequirementDialog
      v-if="showNew"
      :busy="acting"
      :error="error"
      @close="showNew = false"
      @submit="createRequirement"
    />

    <DeleteRequirementDialog
      v-if="showDelete && detail"
      :name="detail.requirement.name"
      :branch="detail.requirement.branch_name"
      :workspace="detail.requirement.workspace_path"
      :busy="acting"
      :error="error"
      @close="showDelete = false"
      @submit="deleteRequirement"
    />

    <DocumentViewer
      v-if="showDocs && selectedId"
      :requirement-id="selectedId || 0"
      @close="showDocs = false"
    />

    <GrillQuestionsDialog
      v-if="grillOpen && grillRound"
      :round="grillRound"
      :busy="acting"
      :error="error"
      @close="grillOpen = false"
      @submit="submitGrill"
    />

    <DevModeDialog
      v-if="showDev"
      :recommended="recommendedDevMode"
      :busy="acting"
      :error="error"
      @close="showDev = false"
      @submit="finishGrill"
    />

    <ServicePicker
      v-if="showPicker && detail"
      :detail="detail"
      @close="showPicker = false"
      @confirmed="onServicesConfirmed"
    />
  </div>
</template>
