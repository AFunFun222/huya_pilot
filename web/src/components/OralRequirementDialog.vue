<script setup lang="ts">
import { ref, watch } from 'vue'

const props = defineProps<{
  name: string
  initial: string
  busy: boolean
  error: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', content: string, skip: boolean): void
}>()

const content = ref(props.initial.trim() || '无')

watch(
  () => props.initial,
  (value) => {
    content.value = value.trim() || '无'
  },
)

function submit() {
  const text = content.value.trim()
  if (text === '无') {
    emit('submit', '', true)
    return
  }
  emit('submit', text, false)
}

function skip() {
  emit('submit', '', true)
}
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal">
      <h2>补充口述需求</h2>
      <p class="modal-sub">
        第 2 步会把需求描述整理成结构化 Markdown。需求目录里的文档会在第 3 步解析；如果已经有文档，可以直接跳过。
      </p>
      <p class="modal-sub">需求：{{ name }}</p>

      <div class="field">
        <label>口述需求</label>
        <textarea
          v-model="content"
          rows="9"
          placeholder="例如：钱包支付时，如果用户没有可用的支付渠道，在支付入口弹出一个提示气泡；气泡文案、展示次数、关闭方式等按需求说明处理。"
        ></textarea>
        <div class="field-hint">默认填「无」表示没有口述内容，将直接使用需求目录中的文档。</div>
      </div>

      <p v-if="error" class="error-text">{{ error }}</p>

      <div class="modal-actions">
        <button class="btn ghost" :disabled="busy" @click="emit('close')">稍后</button>
        <button class="btn ghost" :disabled="busy" @click="skip">跳过（使用已有文档）</button>
        <button class="btn primary" :disabled="busy || !content.trim()" @click="submit">
          {{ busy ? '处理中…' : '保存并开始第 2 步' }}
        </button>
      </div>
    </div>
  </div>
</template>
