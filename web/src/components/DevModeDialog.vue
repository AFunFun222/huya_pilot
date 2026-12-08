<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{
  recommended: string
  busy: boolean
  error: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', mode: string): void
}>()

const mode = ref(props.recommended === 'tdd' ? 'tdd' : 'sdd')

function submit() {
  if (!props.busy) emit('submit', mode.value)
}
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal">
      <h2>结束问答，进入第 6 步</h2>
      <p class="modal-sub">
        选择开发模式。Agent 的推荐已默认选中；确认后第 5 步完成，自动开始第 6 步「最小修改半径复查」。
      </p>

      <div class="field">
        <label class="devmode-option" :class="{ active: mode === 'tdd' }">
          <input v-model="mode" type="radio" value="tdd" />
          <div>
            <div class="devmode-name">TDD</div>
            <div class="field-hint">先写测试再实现，适合已有功能升级、需要回归保护的场景。</div>
          </div>
        </label>
        <label class="devmode-option" :class="{ active: mode === 'sdd' }">
          <input v-model="mode" type="radio" value="sdd" />
          <div>
            <div class="devmode-name">SDD</div>
            <div class="field-hint">规格驱动开发，适合近乎全新的模块。</div>
          </div>
        </label>
      </div>

      <p v-if="error" class="error-text">{{ error }}</p>

      <div class="modal-actions">
        <button class="btn ghost" :disabled="busy" @click="emit('close')">取消</button>
        <button class="btn primary" :disabled="busy" @click="submit">
          {{ busy ? '处理中…' : '确认并进入第 6 步' }}
        </button>
      </div>
    </div>
  </div>
</template>