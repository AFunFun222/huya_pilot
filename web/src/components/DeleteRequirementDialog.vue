<script setup lang="ts">
import { computed, ref } from 'vue'

const props = defineProps<{
  name: string
  branch: string
  workspace: string
  busy: boolean
  error: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', name: string): void
}>()

const input = ref('')
const matched = computed(() => input.value.trim() === props.name)

function submit() {
  if (!matched.value || props.busy) return
  emit('submit', input.value.trim())
}
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal">
      <h2>删除需求</h2>
      <p class="modal-sub">
        将从本项目移除该需求的记录、步骤、消息、产物等全部数据，并删除工作区目录（含已克隆的服务仓）。若流程正在执行，会先强制终止。此操作不可恢复。
      </p>

      <div class="field">
        <label>工作区</label>
        <div class="field-hint delete-path">{{ workspace || '（工作区尚未创建）' }}</div>
      </div>

      <div class="field">
        <label>分支</label>
        <div class="field-hint delete-path">{{ branch || '—' }}</div>
      </div>

      <div class="field">
        <label>输入需求名称 <code>{{ name }}</code> 以确认</label>
        <input v-model="input" :placeholder="name" autofocus @keydown.enter="submit" />
      </div>

      <p v-if="error" class="error-text">{{ error }}</p>

      <div class="modal-actions">
        <button class="btn ghost" :disabled="busy" @click="emit('close')">取消</button>
        <button class="btn danger" :disabled="!matched || busy" @click="submit">
          {{ busy ? '删除中…' : '确认删除' }}
        </button>
      </div>
    </div>
  </div>
</template>
