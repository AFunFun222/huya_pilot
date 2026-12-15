<script setup lang="ts">
import { computed, ref } from 'vue'
import { marked } from 'marked'

const props = defineProps<{
  stepNo: number
  message: string
  busy: boolean
  error: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'confirm', decision: string, comment: string, skipSplit: boolean): void
  (e: 'skip'): void
}>()

const comment = ref('')
const localError = ref('')
const splitWanted = ref(false)
const html = computed(() => marked.parse(props.message || '', { async: false }) as string)
const placeholder = computed(() => {
  if (props.stepNo === 5) return '填写 tdd 或 sdd 选择开发模式；可补充说明'
  if (props.stepNo === 8) return '填写 a 或 b 选择监控方案；可补充说明'
  return '可选：修改意见或补充说明'
})

function act(decision: string) {
  if (decision === 'revise' && !comment.value.trim()) {
    localError.value = '提交修改意见时请填写内容'
    return
  }
  localError.value = ''
  emit('confirm', decision, comment.value.trim(), !splitWanted.value)
}
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal">
      <h2>确认第 {{ stepNo }} 步</h2>
      <p class="modal-sub">确认后流程继续；也可以提交修改意见或打回重做。</p>

      <div v-if="message" class="markdown confirm-message" v-html="html"></div>

      <div v-if="stepNo === 6" class="split-option">
        <label>
          <input v-model="splitWanted" type="checkbox" />
          <span>需要拆分需求文档（生成「拆分/」子文档）</span>
        </label>
        <div class="field-hint">默认不拆分；勾选后才执行第 7 步，否则跳过并直接进入第 8 步「配置-监控」。</div>
      </div>

      <div class="field">
        <label>意见 / 备注</label>
        <textarea v-model="comment" rows="3" :placeholder="placeholder"></textarea>
      </div>

      <p v-if="localError || error" class="error-text">{{ localError || error }}</p>

      <div class="modal-actions">
        <button class="btn ghost" :disabled="busy" @click="emit('close')">取消</button>
        <button class="btn ghost" :disabled="busy" @click="emit('skip')">跳过本步</button>
        <button class="btn ghost" :disabled="busy" @click="act('redo')">打回重做</button>
        <button class="btn" :disabled="busy" @click="act('revise')">提交修改意见</button>
        <button class="btn primary" :disabled="busy" @click="act('approve')">
          {{ busy ? '处理中…' : '确认并继续' }}
        </button>
      </div>
    </div>
  </div>
</template>