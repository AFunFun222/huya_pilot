<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'
import type { Candidate, Detail, Evidence, ServiceSelection } from '../types'

const props = defineProps<{
  detail: Detail
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'confirmed'): void
}>()

const candidates = ref<Candidate[]>([])
const chosen = ref<Record<string, boolean>>({})
const manual = ref('')
const manualURL = ref('')
const loading = ref(false)
const error = ref('')

onMounted(async () => {
  await suggest()
})

async function suggest() {
  loading.value = true
  error.value = ''
  try {
    candidates.value = await api.suggestServices(props.detail.requirement.id)
    for (const c of candidates.value) {
      chosen.value[c.service_name] = c.decision === 'accepted'
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : '获取候选服务失败'
  } finally {
    loading.value = false
  }
}

function evidence(c: Candidate): Evidence[] {
  try {
    const parsed = JSON.parse(c.evidence_json || '[]') as Evidence[]
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function addManual() {
  const name = manual.value.trim()
  if (!name) return
  const url = manualURL.value.trim()
  if (!candidates.value.some((c) => c.service_name === name)) {
    candidates.value.unshift({
      id: Date.now(),
      requirement_id: props.detail.requirement.id,
      service_name: name,
      clone_url: url,
      evidence_json: JSON.stringify([{ type: 'manual', summary: '手动添加', ref: name }]),
      score: 0,
      decision: 'pending',
    })
  } else if (url) {
    const hit = candidates.value.find((c) => c.service_name === name)
    if (hit) hit.clone_url = url
  }
  chosen.value[name] = true
  manual.value = ''
  manualURL.value = ''
}

async function confirm() {
  const list: ServiceSelection[] = candidates.value
    .filter((c) => chosen.value[c.service_name])
    .map((c) => ({ name: c.service_name, clone_url: c.clone_url }))
  if (!list.length) {
    error.value = '至少选择一个服务'
    return
  }
  loading.value = true
  error.value = ''
  try {
    await api.cloneServices(props.detail.requirement.id, list)
    emit('confirmed')
  } catch (e) {
    error.value = e instanceof Error ? e.message : '保存服务失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal">
      <h2>选择要拉取的服务</h2>
      <p class="modal-sub">
        系统根据需求文本、已选仓库依赖和历史共现给出候选。每条都附证据，请确认后再克隆。
        分支会在流程第一步统一创建。
      </p>

      <div v-for="c in candidates" :key="c.service_name" class="candidate">
        <div class="candidate-head">
          <input v-model="chosen[c.service_name]" type="checkbox" :id="'svc-' + c.service_name" />
          <label class="candidate-name" :for="'svc-' + c.service_name">{{ c.service_name }}</label>
          <span class="candidate-score">匹配度 {{ c.score }}</span>
        </div>
        <div class="candidate-url">{{ c.clone_url }}</div>
        <ul v-if="evidence(c).length" class="evidence">
          <li v-for="(ev, idx) in evidence(c)" :key="idx">
            <span class="evidence-tag">{{ ev.type }}</span>{{ ev.summary }}
          </li>
        </ul>
      </div>

      <div v-if="!candidates.length && !loading" class="group-empty">暂无候选服务，请手动添加。</div>

      <div class="manual-row">
        <input v-model="manual" placeholder="服务名，如 acommunity_user_svr" @keydown.enter="addManual" />
        <input v-model="manualURL" placeholder="可选：git@git.huya.info:projecta/...git" @keydown.enter="addManual" />
        <button class="btn" @click="addManual">添加</button>
      </div>

      <ul v-if="detail.repos.length" class="repo-list">
        <li v-for="r in detail.repos" :key="r.id">已选择：{{ r.service_name }} · {{ r.clone_status }}</li>
      </ul>

      <p v-if="error" class="error-text">{{ error }}</p>

      <div class="modal-actions">
        <button class="btn ghost" @click="emit('close')">取消</button>
        <button class="btn primary" :disabled="loading" @click="confirm">
          {{ loading ? '处理中…' : '确认服务' }}
        </button>
      </div>
    </div>
  </div>
</template>
