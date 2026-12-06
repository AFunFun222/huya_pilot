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

const form = reactive({
  name: '',
  category: 'feature',
})
const servicesText = ref('')
const localError = ref('')

function submit() {
  const name = form.name.trim()
  if (!name) {
    localError.value = '请填写需求名称'
    return
  }
  const services = servicesText.value
    .split(/[\s,，、]+/)
    .map((s) => s.trim())
    .filter(Boolean)
  localError.value = ''
  emit('submit', { name, category: form.category, services })
}
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal">
      <h2>新建需求</h2>
      <p class="modal-sub">
        系统会自动生成分支短名与 <code>feature/zjx_*</code> / <code>fix/zjx_*</code> 分支，
        并按服务名搜索仓库地址。
      </p>

      <div class="field">
        <label>需求名称</label>
        <input v-model="form.name" placeholder="例如：优惠券支持叠加使用" @keydown.enter="submit" />
      </div>

      <div class="field">
        <label>类型</label>
        <select v-model="form.category">
          <option value="feature">新功能（feature/zjx_xxx）</option>
          <option value="fix">修复（fix/zjx_xxx）</option>
        </select>
      </div>

      <div class="field">
        <label>服务列表</label>
        <textarea
          v-model="servicesText"
          rows="3"
          placeholder="acommunity_store_svr, coupon_svr"
        ></textarea>
        <div class="field-hint">
          用逗号、空格或换行分隔。系统先查配置目录，再按 <code>service_search_groups</code> 搜索仓库；找不到会在第一步提示。
        </div>
      </div>

      <p v-if="localError || props.error" class="error-text">{{ localError || props.error }}</p>

      <div class="modal-actions">
        <button class="btn ghost" @click="emit('close')">取消</button>
        <button class="btn primary" :disabled="busy" @click="submit">
          {{ busy ? '创建中…' : '创建需求' }}
        </button>
      </div>
    </div>
  </div>
</template>
