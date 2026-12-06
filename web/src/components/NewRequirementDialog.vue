<script setup lang="ts">
import { reactive, ref } from 'vue'
import type { CreatePayload } from '../types'

const props = defineProps<{
  busy: boolean
  error: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', payload: CreatePayload): void
}>()

const form = reactive<CreatePayload>({
  name: '',
  description: '',
  category: 'feature',
  slug: '',
  repo_group_url: '',
})

const localError = ref('')

function submit() {
  if (!form.name.trim()) {
    localError.value = '请填写需求名称'
    return
  }
  localError.value = ''
  emit('submit', { ...form })
}
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal">
      <h2>新建需求</h2>
      <p class="modal-sub">
        需求会创建独立工作区，并从 master 切出分支。服务清单在下一步确认，系统会给出候选与证据。
      </p>

      <div class="field">
        <label>需求名称</label>
        <input v-model="form.name" placeholder="例如：优惠券支持叠加使用" />
      </div>

      <div class="field">
        <label>需求描述</label>
        <textarea v-model="form.description" rows="5" placeholder="背景、目标、验收点、涉及接口…"></textarea>
      </div>

      <div class="field-row">
        <div class="field">
          <label>类型</label>
          <select v-model="form.category">
            <option value="feature">新功能（feature/zjx_xxx）</option>
            <option value="fix">修复（fix/zjx_xxx）</option>
          </select>
        </div>
        <div class="field">
          <label>分支短名（可选）</label>
          <input v-model="form.slug" placeholder="默认按需求名生成" />
        </div>
      </div>

      <div class="field">
        <label>仓库组地址（可选）</label>
        <input v-model="form.repo_group_url" placeholder="https://git.huya.info/projecta" />
      </div>

      <p v-if="localError || props.error" class="error-text">{{ localError || props.error }}</p>

      <div class="modal-actions">
        <button class="btn ghost" @click="emit('close')">取消</button>
        <button class="btn primary" :disabled="busy" @click="submit">
          {{ busy ? '创建中…' : '创建并选择服务' }}
        </button>
      </div>
    </div>
  </div>
</template>
