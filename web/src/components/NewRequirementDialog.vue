<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../api'
import type { CreatePayload, ServiceOption } from '../types'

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
const localError = ref('')
const options = ref<ServiceOption[]>([])
const selected = ref<string[]>([])
const query = ref('')
const open = ref(false)

const suggestions = computed(() => {
  const q = query.value.trim().toLowerCase()
  const pool = options.value.filter((o) => !selected.value.includes(o.name))
  if (!q) return pool.slice(0, 8)
  return pool
    .filter((o) => {
      const aliases = o.aliases || []
      return o.name.toLowerCase().includes(q) || aliases.some((a) => a.toLowerCase().includes(q))
    })
    .slice(0, 8)
})

onMounted(async () => {
  try {
    options.value = await api.listServices()
  } catch {
    /* 目录不可用时仍允许手动输入 */
  }
})

function add(name: string) {
  const trimmed = name.trim()
  if (!trimmed) return
  for (const part of trimmed.split(/[\s,，、]+/)) {
    if (part && !selected.value.includes(part)) selected.value.push(part)
  }
  query.value = ''
}

function addTyped() {
  const q = query.value.trim()
  if (!q) return
  const exact = options.value.find(
    (o) =>
      o.name.toLowerCase() === q.toLowerCase() ||
      (o.aliases || []).some((a) => a.toLowerCase() === q.toLowerCase()),
  )
  add(exact ? exact.name : q)
}

function remove(name: string) {
  selected.value = selected.value.filter((n) => n !== name)
}

function submit() {
  const name = form.name.trim()
  if (!name) {
    localError.value = '请填写需求名称'
    return
  }
  if (query.value.trim()) addTyped()
  localError.value = ''
  emit('submit', { name, category: form.category, services: selected.value.slice() })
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
        <div v-if="selected.length" class="svc-selected">
          <span v-for="s in selected" :key="s" class="svc-chip">
            {{ s }}
            <button type="button" title="移除" @click="remove(s)">×</button>
          </span>
        </div>
        <div class="svc-search">
          <input
            v-model="query"
            placeholder="搜索常用服务，回车添加；也可直接输入服务名"
            @focus="open = true"
            @blur="open = false"
            @keydown.enter.prevent="addTyped"
            @keydown.esc="open = false"
          />
          <div v-if="open && suggestions.length" class="svc-suggest">
            <div
              v-for="o in suggestions"
              :key="o.name"
              class="svc-option"
              @mousedown.prevent="add(o.name)"
            >
              <span>{{ o.name }}</span>
              <small v-if="o.aliases?.length">{{ o.aliases.join(' / ') }}</small>
            </div>
          </div>
          <div v-else-if="open && query.trim()" class="svc-suggest">
            <div class="svc-empty">没有匹配的常用服务，回车添加「{{ query.trim() }}」</div>
          </div>
        </div>
        <div class="field-hint">
          常用服务来自 config.yaml 的 <code>common_services</code>，别名可在 <code>services</code> 中配置；
          支持逗号分隔一次添加多个。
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
