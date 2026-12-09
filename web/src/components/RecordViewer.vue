<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { marked } from 'marked'
import { api } from '../api'

const props = defineProps<{
  requirementId: number
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const html = ref('')
const path = ref('')
const error = ref('')
const loading = ref(true)

onMounted(async () => {
  try {
    const res = await api.record(props.requirementId)
    path.value = res.path
    html.value = marked.parse(res.content || '', { async: false }) as string
  } catch (e) {
    error.value = e instanceof Error ? e.message : '读取执行记录失败'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal doc-modal record-modal">
      <div class="doc-head">
        <h2>执行记录</h2>
        <div class="doc-head-actions">
          <span v-if="path" class="record-path" :title="path">{{ path }}</span>
          <button class="btn ghost" @click="emit('close')">关闭</button>
        </div>
      </div>
      <div class="doc-preview record-body">
        <div v-if="loading" class="group-empty">加载中…</div>
        <div v-else-if="error" class="error-text">{{ error }}</div>
        <div v-else class="markdown" v-html="html"></div>
      </div>
    </div>
  </div>
</template>