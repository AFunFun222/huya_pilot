<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { ChatLog, Detail, Message } from '../types'
import MessageItem from './MessageItem.vue'
import GateCard from './GateCard.vue'

const props = defineProps<{
  messages: Message[]
  detail: Detail | null
  busy: boolean
  chatActive: boolean
  chatStartedAt: number
  chatLogs: ChatLog[]
  stopping: boolean
}>()

const emit = defineEmits<{
  (e: 'send', text: string): void
  (e: 'confirm', step: number, decision: string, comment: string): void
  (e: 'run', step: number): void
  (e: 'openQuestions', message: Message): void
  (e: 'stop'): void
}>()

const draft = ref('')
const chatBody = ref<HTMLElement | null>(null)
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

const elapsed = computed(() => {
  if (!props.chatActive || !props.chatStartedAt) return ''
  const total = Math.max(0, Math.floor(now.value / 1000) - props.chatStartedAt)
  const minutes = Math.floor(total / 60)
  const seconds = total % 60
  if (minutes >= 60) return `${Math.floor(minutes / 60)}h${String(minutes % 60).padStart(2, '0')}m`
  return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
})

watch(
  () => [props.messages.length, props.chatLogs.length, props.chatActive],
  async () => {
    await nextTick()
    if (chatBody.value) chatBody.value.scrollTop = chatBody.value.scrollHeight
  },
)

function send() {
  const text = draft.value.trim()
  if (!text || props.busy) return
  emit('send', text)
  draft.value = ''
}

function stepFor(no: number) {
  return props.detail?.steps.find((s) => s.step_no === no)
}

function onGateConfirm(step: number, decision: string, comment: string) {
  emit('confirm', step, decision, comment)
}

function onGateRun(step: number) {
  emit('run', step)
}
</script>

<template>
  <div ref="chatBody" class="chat">
    <div class="chat-inner">
      <div v-if="!messages.length" class="empty-chat">
        <div class="empty-title">开始你的需求</div>
        <p>
          创建需求后先确认候选服务并克隆；点击「开始流程」后，12 个步骤会逐步执行，并在关键节点停下来等待你确认。
        </p>
      </div>
      <template v-for="m in messages" :key="m.id">
        <GateCard
          v-if="m.kind === 'gate'"
          :message="m"
          :step="stepFor(m.related_step)"
          :disabled="busy"
          :interactive="false"
          @confirm="onGateConfirm"
          @run="onGateRun"
        />
        <div v-else-if="m.kind === 'questions'" class="grill-card">
          <div>
            <div class="grill-card-title">本轮追问已生成</div>
            <div class="grill-card-sub">在弹窗中选择选项并填写备注</div>
          </div>
          <button class="btn primary" :disabled="busy" @click="emit('openQuestions', m)">打开问答</button>
        </div>
        <MessageItem v-else :message="m" />
      </template>

      <div v-if="chatActive" class="chat-live">
        <div class="chat-live-head">
          <span class="spinner"></span>
          Agent 正在执行
          <span v-if="elapsed"> · {{ elapsed }}</span>
          <button class="btn ghost tiny chat-live-stop" :disabled="stopping" @click="emit('stop')">
            {{ stopping ? '停止中…' : '停止执行' }}
          </button>
        </div>
        <div v-if="!chatLogs.length" class="chat-live-line">等待模型响应…</div>
        <div v-for="(log, idx) in chatLogs" :key="idx" class="chat-live-line">
          <span class="chat-live-tag" :class="log.kind">{{ log.kind === 'thought' ? '思考' : '执行' }}</span>
          <span class="chat-live-text">{{ log.text }}</span>
        </div>
      </div>
    </div>
  </div>

  <div class="composer">
    <div class="composer-inner">
      <textarea
        v-model="draft"
        placeholder="输入消息，Enter 发送，Shift+Enter 换行…"
        :disabled="busy && !chatActive"
        @keydown.enter.exact.prevent="send"
      ></textarea>
      <button v-if="chatActive" class="btn danger" :disabled="stopping" @click="emit('stop')">
        {{ stopping ? '停止中…' : '停止执行' }}
      </button>
      <button v-else class="btn primary" :disabled="busy || !draft.trim()" @click="send">发送</button>
    </div>
  </div>
</template>
