<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import type { Detail, Message } from '../types'
import MessageItem from './MessageItem.vue'
import GateCard from './GateCard.vue'

const props = defineProps<{
  messages: Message[]
  detail: Detail | null
  busy: boolean
}>()

const emit = defineEmits<{
  (e: 'send', text: string): void
  (e: 'confirm', step: number, decision: string, comment: string): void
  (e: 'run', step: number): void
  (e: 'openQuestions', message: Message): void
}>()

const draft = ref('')
const chatBody = ref<HTMLElement | null>(null)

watch(
  () => props.messages.length,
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
    </div>
  </div>

  <div class="composer">
    <div class="composer-inner">
      <textarea
        v-model="draft"
        placeholder="输入消息，Enter 发送，Shift+Enter 换行…"
        :disabled="busy"
        @keydown.enter.exact.prevent="send"
      ></textarea>
      <button class="btn primary" :disabled="busy || !draft.trim()" @click="send">发送</button>
    </div>
  </div>
</template>
