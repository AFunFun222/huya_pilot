<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import Sidebar from './components/Sidebar.vue'
import StepBar from './components/StepBar.vue'
import ChatPanel from './components/ChatPanel.vue'
import ExecutionDrawer from './components/ExecutionDrawer.vue'
import NewRequirementDialog from './components/NewRequirementDialog.vue'
import DeleteRequirementDialog from './components/DeleteRequirementDialog.vue'
import ConfirmStepDialog from './components/ConfirmStepDialog.vue'
import DevModeDialog from './components/DevModeDialog.vue'
import DocumentViewer from './components/DocumentViewer.vue'
import GrillQuestionsDialog from './components/GrillQuestionsDialog.vue'
import KnowledgeDialog from './components/KnowledgeDialog.vue'
import OralRequirementDialog from './components/OralRequirementDialog.vue'
import RecordViewer from './components/RecordViewer.vue'
import ServicePicker from './components/ServicePicker.vue'
import SettingsDialog from './components/SettingsDialog.vue'
import WelcomePanel from './components/WelcomePanel.vue'
import { api } from './api'
import { STEP_TOTAL } from './constants'
import type { ChatLog, CreatePayload, Detail, GrillRound, Message, Requirement, StreamEvent } from './types'

const requirements = ref<Requirement[]>([])
const selectedId = ref<number | null>(null)
const detail = ref<Detail | null>(null)
const messages = ref<Message[]>([])
const events = ref<StreamEvent[]>([])
const chatActive = ref(false)
const chatStartedAt = ref(0)
const chatLogs = ref<ChatLog[]>([])
const stopping = ref(false)
const error = ref('')
const acting = ref(false)
const stoppingStep = ref(false)
const showNew = ref(false)
const showDelete = ref(false)
const deleteTarget = ref<Requirement | null>(null)
const viewMenu = ref<HTMLDetailsElement | null>(null)
const showDocs = ref(false)
const showRecord = ref(false)
const showKnowledge = ref(false)
const showSettings = ref(false)
const showDev = ref(false)
const showOral = ref(false)
const oralBusy = ref(false)
const confirmOpen = ref(false)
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
const currentStep = computed(() => {
  const d = detail.value
  if (!d) return null
  return d.steps.find((s) => s.step_no === d.requirement.current_step) || null
})
const pendingOral = computed(() => {
  const d = detail.value
  if (!d) return false
  const step = d.steps.find((s) => s.step_no === 2)
  if (step?.status !== 'waiting_human') return false
  const idx = messages.value.map((m) => m.kind).lastIndexOf('oral')
  if (idx < 0) return false
  return !messages.value.slice(idx + 1).some((m) => m.role === 'user')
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
const pendingGate = computed(() => {
  const d = detail.value
  if (!d) return null
  const current = d.steps.find((s) => s.step_no === d.requirement.current_step)
  if (current?.status === 'waiting_human') return current
  return d.steps.find((s) => s.status === 'waiting_human') || null
})
const gateMessage = computed(() => {
  const no = pendingGate.value?.step_no
  if (!no) return ''
  const list = messages.value.filter((m) => m.kind === 'gate' && m.related_step === no)
  return list.length ? list[list.length - 1].content : ''
})
const showGateConfirm = computed(() => {
  const gate = pendingGate.value
  if (!gate) return false
  if (gate.step_no === 5 && (canAnswer.value || canFinishGrill.value)) return false
  if (gate.step_no === 2 && pendingOral.value) return false
  return true
})

async function refreshList() {
  requirements.value = await api.listRequirements('all')
}

async function refreshDetail() {
  if (!selectedId.value) return
  detail.value = await api.get(selectedId.value)
  if (detail.value.chat_active) {
    chatActive.value = true
    if (!chatStartedAt.value) chatStartedAt.value = Math.floor(Date.now() / 1000)
  } else if (chatActive.value) {
    chatActive.value = false
    chatLogs.value = []
    stopping.value = false
  }
}

async function refreshMessages() {
  if (!selectedId.value) return
  messages.value = await api.messages(selectedId.value)
}

async function refreshAll() {
  await withAction(async () => {
    await Promise.all([refreshList(), refreshDetail(), refreshMessages()])
  })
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

const CHAT_STALE_SECONDS = 2 * 3600
const REFRESH_DEBOUNCE_MS = 150
type RefreshKind = 'detail' | 'list' | 'messages'
const pendingRefresh: Record<RefreshKind, boolean> = { detail: false, list: false, messages: false }
let refreshTimer: number | undefined

function scheduleRefresh(...kinds: RefreshKind[]) {
  for (const kind of kinds) pendingRefresh[kind] = true
  if (refreshTimer) return
  refreshTimer = window.setTimeout(() => {
    refreshTimer = undefined
    const run = { ...pendingRefresh }
    pendingRefresh.detail = false
    pendingRefresh.list = false
    pendingRefresh.messages = false
    if (run.messages) void refreshMessages()
    if (run.detail) void refreshDetail()
    if (run.list) void refreshList()
  }, REFRESH_DEBOUNCE_MS)
}

function resetScheduledRefresh() {
  if (refreshTimer) {
    window.clearTimeout(refreshTimer)
    refreshTimer = undefined
  }
  pendingRefresh.detail = false
  pendingRefresh.list = false
  pendingRefresh.messages = false
}

function onEvent(ev: StreamEvent) {
  events.value.push(ev)
  if (events.value.length > 1200) {
    events.value.splice(0, events.value.length - 1200)
  }
  switch (ev.type) {
    case 'message.created':
      scheduleRefresh('messages')
      break
    case 'chat.started': {
      const p = ev.payload as Record<string, unknown> | null
      const startedAt = Number(p?.started_at) || Math.floor(Date.now() / 1000)
      if (Math.floor(Date.now() / 1000) - startedAt > CHAT_STALE_SECONDS) break
      chatActive.value = true
      chatStartedAt.value = startedAt
      chatLogs.value = []
      break
    }
    case 'chat.log':
      appendChatLog(ev)
      break
    case 'chat.finished':
    case 'chat.failed':
      chatActive.value = false
      stopping.value = false
      chatLogs.value = []
      scheduleRefresh('messages', 'detail')
      break
    case 'requirement.updated':
    case 'step.started':
    case 'step.gate':
    case 'step.finished':
    case 'step.failed':
    case 'artifact.created':
      scheduleRefresh('detail', 'list')
      break
    default:
      break
  }
}

function appendChatLog(ev: StreamEvent) {
  const p = ev.payload as Record<string, unknown> | null
  if (!p) return
  const stream = typeof p.stream_type === 'string' ? p.stream_type : ''
  if (stream === 'assistant') {
    const text = typeof p.text === 'string' ? p.text : ''
    if (text.trim()) chatLogs.value.push({ kind: 'thought', text: truncateChat(text, 240) })
  } else if (stream === 'tool') {
    const name = typeof p.tool_name === 'string' ? p.tool_name : ''
    if (!name) return
    const input = chatToolText(name, typeof p.tool_input === 'string' ? p.tool_input : '')
    chatLogs.value.push({ kind: 'action', text: input ? `${name} · ${input}` : name })
  } else {
    return
  }
  if (chatLogs.value.length > 8) chatLogs.value.splice(0, chatLogs.value.length - 8)
}

function chatToolText(name: string, raw: string): string {
  const fields: Record<string, string[]> = {
    Bash: ['command'],
    Write: ['file_path'],
    Edit: ['file_path'],
    Read: ['file_path'],
    Grep: ['pattern'],
    Glob: ['pattern'],
    Task: ['description'],
  }
  const keys = fields[name] || ['command', 'file_path', 'path', 'pattern', 'query', 'description']
  try {
    const input = JSON.parse(raw) as Record<string, unknown>
    for (const key of keys) {
      const value = input[key]
      if (typeof value === 'string' && value.trim()) return truncateChat(value, 120)
    }
  } catch {
    /* 流式输入可能被截断 */
  }
  for (const key of keys) {
    const match = raw.match(new RegExp(`"${key}"\\s*:\\s*"([^"]*)"`))
    if (match && match[1]) return truncateChat(match[1], 120)
  }
  return truncateChat(raw, 120)
}

function truncateChat(text: string, max: number): string {
  const oneLine = text.replace(/\s+/g, ' ').trim()
  return oneLine.length > max ? `${oneLine.slice(0, max)}…` : oneLine
}

async function selectRequirement(id: number) {
  selectedId.value = id
  drawerOpen.value = false
  showPicker.value = false
  showDelete.value = false
  deleteTarget.value = null
  showDocs.value = false
  showRecord.value = false
  showKnowledge.value = false
  showDev.value = false
  showOral.value = false
  confirmOpen.value = false
  grillOpen.value = false
  grillRound.value = null
  lastGrillId.value = 0
  chatActive.value = false
  chatStartedAt.value = 0
  chatLogs.value = []
  stopping.value = false
  events.value = []
  error.value = ''
  resetScheduledRefresh()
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

async function submitOral(content: string, skip: boolean) {
  if (!selectedId.value) return
  oralBusy.value = true
  error.value = ''
  try {
    await api.submitOral(selectedId.value, content, skip)
    showOral.value = false
    await Promise.all([refreshDetail(), refreshMessages(), refreshList()])
  } catch (e) {
    error.value = e instanceof Error ? e.message : '提交口述需求失败'
  } finally {
    oralBusy.value = false
  }
}

async function cancel() {
  if (!selectedId.value) return
  if (!window.confirm('确定终止这个需求吗？已执行的步骤记录会保留。')) return
  await withAction(async () => {
    await api.cancel(selectedId.value as number)
    await Promise.all([refreshDetail(), refreshList()])
  })
}

function openServices() {
  if (!detail.value) return
  showPicker.value = true
}

function requestDelete(r: Requirement) {
  error.value = ''
  deleteTarget.value = r
  showDelete.value = true
}

async function deleteRequirement(confirmName: string) {
  const target = deleteTarget.value
  if (!target) return
  await withAction(async () => {
    const res = await api.deleteRequirement(target.id, confirmName)
    showDelete.value = false
    deleteTarget.value = null
    if (selectedId.value === target.id) {
      closeStream()
      selectedId.value = null
      detail.value = null
      messages.value = []
      events.value = []
    }
    await refreshList()
    if (!selectedId.value) {
      const next = active.value[0] || history.value[0]
      if (next) await selectRequirement(next.id)
    }
    if (res.warning) error.value = res.warning
  })
}

function closeViewMenu() {
  if (viewMenu.value) viewMenu.value.open = false
}

function openDocs() {
  showDocs.value = true
  closeViewMenu()
}

function openRecord() {
  showRecord.value = true
  closeViewMenu()
}

function openCurrentDetail() {
  if (!detail.value) return
  openDrawer(detail.value.requirement.current_step)
  closeViewMenu()
}

async function send(text: string) {
  if (!selectedId.value) return
  await withAction(async () => {
    await api.sendMessage(selectedId.value as number, text)
    await refreshMessages()
  })
}

async function stopChat() {
  if (!selectedId.value || stopping.value) return
  stopping.value = true
  try {
    await api.stopChat(selectedId.value as number)
  } catch (e) {
    const message = e instanceof Error ? e.message : '停止失败'
    if (message.includes('没有正在执行')) {
      chatActive.value = false
      chatLogs.value = []
    } else {
      error.value = message
    }
  } finally {
    stopping.value = false
  }
}

async function stopCurrentStep() {
  const step = currentStep.value
  if (!selectedId.value || !step || stoppingStep.value) return
  stoppingStep.value = true
  error.value = ''
  try {
    await api.stopStep(selectedId.value, step.step_no)
    chatActive.value = false
    chatLogs.value = []
    await Promise.all([refreshDetail(), refreshMessages(), refreshList()])
  } catch (e) {
    error.value = e instanceof Error ? e.message : '停止步骤失败'
  } finally {
    stoppingStep.value = false
  }
}

async function skipStep(step: number) {
  if (!selectedId.value || !step) return
  if (!window.confirm(`跳过第 ${step} 步？`)) return
  await withAction(async () => {
    await api.skipStep(selectedId.value as number, step)
    drawerOpen.value = false
    confirmOpen.value = false
    await Promise.all([refreshDetail(), refreshMessages(), refreshList()])
  })
}

async function skipPendingGate() {
  const step = pendingGate.value?.step_no
  if (!selectedId.value || !step) return
  await withAction(async () => {
    await api.skipStep(selectedId.value as number, step)
    confirmOpen.value = false
    await Promise.all([refreshDetail(), refreshMessages(), refreshList()])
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

function openGateConfirm() {
  error.value = ''
  confirmOpen.value = true
}

async function confirmGate(decision: string, comment: string, skipSplit: boolean) {
  const step = pendingGate.value?.step_no
  if (!selectedId.value || !step) return
  await withAction(async () => {
    await api.confirm(selectedId.value as number, step, decision, comment, [], skipSplit)
    confirmOpen.value = false
    await Promise.all([refreshDetail(), refreshMessages(), refreshList()])
  })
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

watch(pendingOral, (value) => {
  if (value) showOral.value = true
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

async function openInGoLand() {
  if (!selectedId.value) return
  await withAction(async () => {
    await api.openInIDE(selectedId.value as number)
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

onBeforeUnmount(() => {
  resetScheduledRefresh()
  closeStream()
})
</script>

<template>
  <div class="app">
    <Sidebar
      :active="active"
      :history="history"
      :archived="archived"
      :selected-id="selectedId"
      :step-total="STEP_TOTAL"
      @select="selectRequirement"
      @create="showNew = true"
      @knowledge="showKnowledge = true"
      @settings="showSettings = true"
      @services="openServices"
      @delete="requestDelete"
    />

    <main v-if="detail" class="main">
      <header class="topbar">
        <div>
          <h1>{{ detail.requirement.name }}</h1>
          <div class="meta">
            <span>{{ detail.requirement.branch_name }}</span>
            <span>{{ statusText[detail.requirement.status] || detail.requirement.status }}</span>
            <span>第 {{ detail.requirement.current_step }}/{{ STEP_TOTAL }} 步</span>
            <span v-if="detail.requirement.dev_mode">{{ detail.requirement.dev_mode.toUpperCase() }}</span>
            <span>{{ detail.repos.length }} 个服务</span>
          </div>
        </div>
        <div class="topbar-actions">
          <button class="btn ghost" :disabled="acting" title="刷新需求、步骤与消息" @click="refreshAll">
            刷新
          </button>
          <button
            v-if="detail.repos.length"
            class="btn ghost"
            :disabled="acting || !mainDocsReady"
            :title="mainDocsTitle"
            @click="revealDocs"
          >
            打开需求目录
          </button>
          <button
            v-if="detail.requirement.workspace_path"
            class="btn ghost"
            :disabled="acting"
            title="用 GoLand 打开本次项目的工作区目录"
            @click="openInGoLand"
          >
            GoLand 打开
          </button>
          <details ref="viewMenu" class="menu">
            <summary class="btn ghost">查看 ▾</summary>
            <div class="menu-panel">
              <button class="menu-item" @click="openDocs">文档</button>
              <button class="menu-item" @click="openRecord">执行记录</button>
              <button class="menu-item" @click="openCurrentDetail">执行详情</button>
            </div>
          </details>
          <button v-if="pendingOral" class="btn primary" @click="showOral = true">补充口述需求</button>
          <button v-if="showGateConfirm" class="btn primary" @click="openGateConfirm">
            确认第 {{ pendingGate?.step_no }} 步
          </button>
          <button v-if="canAnswer" class="btn primary" @click="openGrill()">回答问题</button>
          <button v-else-if="canFinishGrill" class="btn primary" @click="openDevMode">结束问答</button>
          <button class="btn primary" :disabled="acting || !canStart" @click="start">{{ startLabel }}</button>
          <button
            v-if="currentStep?.status === 'running'"
            class="btn danger"
            :disabled="acting || stoppingStep"
            @click="stopCurrentStep"
          >
            {{ stoppingStep ? '停止中…' : '停止本步' }}
          </button>
          <button
            v-if="['running', 'waiting_human', 'failed'].includes(detail.requirement.status)"
            class="btn danger"
            :disabled="acting"
            @click="cancel"
          >
            终止
          </button>
        </div>
      </header>

      <StepBar :steps="detail.steps" :current="detail.requirement.current_step" @select="openDrawer" />

      <div v-if="error" class="banner">{{ error }}</div>

      <ChatPanel
        :messages="messages"
        :detail="detail"
        :busy="acting || chatActive"
        :chat-active="chatActive"
        :chat-started-at="chatStartedAt"
        :chat-logs="chatLogs"
        :stopping="stopping"
        @send="send"
        @confirm="confirm"
        @run="runStep"
        @open-questions="openGrill"
        @stop="stopChat"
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
      @skip="skipStep"
    />

    <NewRequirementDialog
      v-if="showNew"
      :busy="acting"
      :error="error"
      @close="showNew = false"
      @submit="createRequirement"
    />

    <DeleteRequirementDialog
      v-if="showDelete && deleteTarget"
      :name="deleteTarget.name"
      :branch="deleteTarget.branch_name"
      :workspace="deleteTarget.workspace_path"
      :busy="acting"
      :error="error"
      @close="showDelete = false"
      @submit="deleteRequirement"
    />

    <RecordViewer
      v-if="showRecord && selectedId"
      :requirement-id="selectedId || 0"
      @close="showRecord = false"
    />

    <DocumentViewer
      v-if="showDocs && selectedId"
      :requirement-id="selectedId || 0"
      @close="showDocs = false"
    />

    <KnowledgeDialog
      v-if="showKnowledge"
      :requirement-id="selectedId || 0"
      @close="showKnowledge = false"
    />

    <SettingsDialog v-if="showSettings" @close="showSettings = false" />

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

    <ConfirmStepDialog
      v-if="confirmOpen && pendingGate"
      :step-no="pendingGate.step_no"
      :message="gateMessage"
      :busy="acting"
      :error="error"
      @close="confirmOpen = false"
      @confirm="confirmGate"
      @skip="skipPendingGate"
    />

    <OralRequirementDialog
      v-if="showOral && detail"
      :name="detail.requirement.name"
      :initial="detail.requirement.description"
      :busy="oralBusy"
      :error="error"
      @close="showOral = false"
      @submit="submitOral"
    />

    <ServicePicker
      v-if="showPicker && detail"
      :detail="detail"
      @close="showPicker = false"
      @confirmed="onServicesConfirmed"
    />
  </div>
</template>
