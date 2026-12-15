<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import type { PromptData, PromptItem } from '../types'

const emit = defineEmits<{
  (e: 'close'): void
}>()

const data = ref<PromptData>({ steps: [], placeholders: [] })
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const selected = ref(1)
const draft = ref('')

const current = computed<PromptItem | null>(
  () => data.value.steps.find((s) => s.step_no === selected.value) || null,
)
const dirty = computed(() => {
  const item = current.value
  if (!item || !item.editable) return false
  return draft.value.trim() !== item.template.trim()
})

onMounted(load)

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await api.prompts()
    if (!data.value.steps.some((s) => s.step_no === selected.value)) {
      const first = data.value.steps.find((s) => s.editable) || data.value.steps[0]
      selected.value = first ? first.step_no : 1
    }
    draft.value = current.value?.template || ''
  } catch (e) {
    error.value = e instanceof Error ? e.message : '加载提示词失败'
  } finally {
    loading.value = false
  }
}

function selectStep(stepNo: number) {
  if (stepNo === selected.value) return
  if (dirty.value && !window.confirm('当前步骤有未保存的修改，确定切换吗？')) return
  selected.value = stepNo
  draft.value = current.value?.template || ''
  notice.value = ''
  error.value = ''
}

async function saveStep() {
  const item = current.value
  if (!item || !item.editable) return
  saving.value = true
  error.value = ''
  notice.value = ''
  const template = draft.value.trim()
  try {
    await api.updatePrompt(item.step_no, template)
    item.template = template
    item.is_custom = true
    item.updated_at = Math.floor(Date.now() / 1000)
    draft.value = template
    notice.value = '已保存，下一次执行该步骤时生效'
  } catch (e) {
    error.value = e instanceof Error ? e.message : '保存提示词失败'
  } finally {
    saving.value = false
  }
}

async function resetStep() {
  const item = current.value
  if (!item || !item.editable) return
  if (!window.confirm(`确定恢复第 ${item.step_no} 步的默认提示词？`)) return
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    await api.resetPrompt(item.step_no)
    await load()
    notice.value = '已恢复默认提示词'
  } catch (e) {
    error.value = e instanceof Error ? e.message : '恢复默认失败'
  } finally {
    saving.value = false
  }
}

function requestClose() {
  if (dirty.value && !window.confirm('有未保存的修改，确定关闭吗？')) return
  emit('close')
}

function placeholderText(name: string): string {
  return `{{${name}}}`
}

function formatTime(ts: number): string {
  if (!ts) return ''
  return new Date(ts * 1000).toLocaleString('zh-CN', { hour12: false })
}
</script>

<template>
  <div class="modal-mask" @click.self="requestClose">
    <div class="modal settings-modal">
      <div class="doc-head">
        <h2>设置 · 步骤提示词</h2>
        <button class="btn ghost" @click="requestClose">关闭</button>
      </div>

      <p class="modal-sub">
        编辑每一步发给 Agent 的提示词，支持 <code>{{ placeholderText('requirement_name') }}</code> 这类占位符，渲染时自动替换；保存后下一次执行该步骤即生效。
        第 1、11 步由系统规则执行，不调用模型。
      </p>

      <div class="settings-layout">
        <div class="settings-list">
          <button
            v-for="s in data.steps"
            :key="s.step_no"
            class="settings-item"
            :class="{ active: s.step_no === selected }"
            @click="selectStep(s.step_no)"
          >
            <span class="settings-step">{{ s.step_no }}</span>
            <span class="settings-title">{{ s.title }}</span>
            <span v-if="s.is_custom" class="settings-badge custom">已自定义</span>
            <span v-else-if="!s.editable" class="settings-badge">系统</span>
          </button>
          <div v-if="loading" class="group-empty">加载中…</div>
        </div>

        <div class="settings-editor">
          <template v-if="current">
            <div class="settings-head">
              <div>
                <div class="settings-editor-title">第 {{ current.step_no }} 步 · {{ current.title }}</div>
                <div class="settings-editor-sub">
                  <span v-if="!current.editable">系统规则步骤</span>
                  <span v-else-if="current.is_custom">已自定义 · 更新于 {{ formatTime(current.updated_at) }}</span>
                  <span v-else>当前为默认提示词</span>
                </div>
              </div>
              <div class="doc-head-actions">
                <button
                  v-if="current.editable && current.is_custom"
                  class="btn ghost"
                  :disabled="saving"
                  @click="resetStep"
                >
                  恢复默认
                </button>
                <button
                  v-if="current.editable"
                  class="btn primary"
                  :disabled="saving || !dirty"
                  @click="saveStep"
                >
                  {{ saving ? '保存中…' : '保存' }}
                </button>
              </div>
            </div>

            <p v-if="notice" class="knowledge-notice">{{ notice }}</p>
            <p v-if="error" class="error-text">{{ error }}</p>

            <textarea
              v-if="current.editable"
              v-model="draft"
              class="settings-textarea"
              spellcheck="false"
              placeholder="请输入该步骤的提示词"
            ></textarea>
            <div v-else class="settings-locked">{{ current.note }}</div>

            <div v-if="current.editable" class="settings-placeholders">
              <div class="field-hint">{{ current.note }}</div>
              <div class="settings-ph-list">
                <span v-for="ph in data.placeholders" :key="ph.name" class="settings-ph" :title="ph.desc">
                  <code>{{ placeholderText(ph.name) }}</code>
                  <span>{{ ph.desc }}</span>
                </span>
              </div>
            </div>
          </template>
          <div v-else-if="!loading" class="group-empty">暂无提示词</div>
        </div>
      </div>
    </div>
  </div>
</template>
