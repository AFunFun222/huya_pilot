<script setup lang="ts">
import { reactive, ref } from 'vue'
import type { GrillQuestion, GrillRound } from '../types'

const props = defineProps<{
  round: GrillRound
  busy: boolean
  error: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', text: string): void
}>()

interface Answer {
  selected: string[]
  other: string
  note: string
}

const answers = reactive<Record<string, Answer>>({})
for (const q of props.round.questions) {
  const selected = q.recommended && q.options.some((o) => o.key === q.recommended) ? [q.recommended] : []
  answers[q.id] = { selected, other: '', note: '' }
}

const localError = ref('')
const OTHER = '__other__'

function toggle(q: GrillQuestion, key: string) {
  const a = answers[q.id]
  if (q.multiple) {
    a.selected = a.selected.includes(key) ? a.selected.filter((k) => k !== key) : [...a.selected, key]
  } else {
    a.selected = [key]
  }
}

function selectOther(q: GrillQuestion) {
  if (!answers[q.id].selected.includes(OTHER)) toggle(q, OTHER)
}

function submit() {
  for (let i = 0; i < props.round.questions.length; i++) {
    const q = props.round.questions[i]
    const a = answers[q.id]
    if (!a.selected.length) {
      localError.value = `请回答第 ${i + 1} 题`
      return
    }
    if (a.selected.includes(OTHER) && !a.other.trim()) {
      localError.value = `第 ${i + 1} 题选择了「其他」，请填写内容`
      return
    }
  }
  localError.value = ''
  emit('submit', compose())
}

function compose(): string {
  const lines = [`第 ${props.round.round || 1} 轮回答：`]
  props.round.questions.forEach((q, i) => {
    const a = answers[q.id]
    const parts: string[] = []
    for (const key of a.selected) {
      if (key === OTHER) {
        parts.push(`其他：${a.other.trim()}`)
      } else {
        const opt = q.options.find((o) => o.key === key)
        parts.push(opt ? `${key}. ${opt.text}` : key)
      }
    }
    lines.push(`${i + 1}. ${q.title}`)
    lines.push(`选择：${parts.join('；')}`)
    if (a.note.trim()) lines.push(`备注：${a.note.trim()}`)
    lines.push('')
  })
  return lines.join('\n').trim()
}
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal grill-modal">
      <h2>第 {{ round.round || 1 }} 轮追问</h2>
      <p class="modal-sub">请选择选项并填写备注；没有合适选项时选「其他」自行补充。</p>

      <div class="grill-list">
        <div v-for="(q, idx) in round.questions" :key="q.id" class="grill-q">
          <div class="grill-title">{{ idx + 1 }}. {{ q.title }}</div>
          <div v-if="q.context" class="grill-context">{{ q.context }}</div>
          <div v-if="q.recommended" class="grill-recommend">
            <span class="grill-badge">推荐 {{ q.recommended }}</span>
            <span v-if="q.recommend_reason">{{ q.recommend_reason }}</span>
          </div>
          <div class="grill-options">
            <label v-for="opt in q.options" :key="opt.key" class="grill-option">
              <input
                :type="q.multiple ? 'checkbox' : 'radio'"
                :name="q.id"
                :value="opt.key"
                :checked="answers[q.id].selected.includes(opt.key)"
                @change="toggle(q, opt.key)"
              />
              <span class="grill-key">{{ opt.key }}</span>
              <span class="grill-option-body">
                <span class="grill-option-text">
                  {{ opt.text }}
                  <span v-if="opt.key === q.recommended" class="grill-badge">推荐</span>
                </span>
                <span v-if="opt.detail" class="grill-option-detail">{{ opt.detail }}</span>
              </span>
            </label>
            <label v-if="q.allow_other !== false" class="grill-option">
              <input
                :type="q.multiple ? 'checkbox' : 'radio'"
                :name="q.id"
                :value="OTHER"
                :checked="answers[q.id].selected.includes(OTHER)"
                @change="selectOther(q)"
              />
              <span class="grill-key">其他</span>
              <span class="grill-option-body">
                <input
                  v-model="answers[q.id].other"
                  class="grill-other-input"
                  placeholder="请填写你的方案或补充"
                  @focus="selectOther(q)"
                />
              </span>
            </label>
          </div>
          <textarea
            v-model="answers[q.id].note"
            rows="2"
            placeholder="备注（可选）：补充说明、约束或例外"
          ></textarea>
        </div>
      </div>

      <p v-if="localError || error" class="error-text">{{ localError || error }}</p>

      <div class="modal-actions">
        <button class="btn ghost" :disabled="busy" @click="emit('close')">稍后回答</button>
        <button class="btn primary" :disabled="busy" @click="submit">
          {{ busy ? '提交中…' : '提交回答' }}
        </button>
      </div>
    </div>
  </div>
</template>