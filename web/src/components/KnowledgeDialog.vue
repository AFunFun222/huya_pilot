<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { api } from '../api'
import type { KnowledgeData } from '../types'

const props = defineProps<{
  requirementId: number
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const data = ref<KnowledgeData>({ skills: [], records: [] })
const loading = ref(false)
const distilling = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const editingSkill = ref<number | null>(null)
const editingRecord = ref<number | null>(null)
const skillForm = reactive({ name: '', description: '', when_to_use: '', content: '', tags: '' })
const recordForm = reactive({ content: '', tags: '' })
const mode = ref<'list' | 'optimize'>('list')
const optimizeIds = ref<number[]>([])
const optimizeInstruction = ref('')
const optimizing = ref(false)
const optimizeError = ref('')
const optimizeNotice = ref('')

onMounted(load)

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await api.knowledge()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '加载经验库失败'
  } finally {
    loading.value = false
  }
}

async function distill() {
  if (!props.requirementId) return
  distilling.value = true
  error.value = ''
  notice.value = ''
  try {
    const res = await api.distillKnowledge(props.requirementId)
    notice.value = `已沉淀 ${res.skills.length} 个 Skills、${res.records.length} 条 RAG 记录`
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '沉淀失败'
  } finally {
    distilling.value = false
  }
}

async function removeSkill(id: number) {
  if (!window.confirm('确定删除这个技能？')) return
  try {
    await api.deleteSkill(id)
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '删除技能失败'
  }
}

async function removeRecord(id: number) {
  if (!window.confirm('确定删除这条 RAG 记录？')) return
  try {
    await api.deleteKnowledgeRecord(id)
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '删除记录失败'
  }
}

function tagsOf(raw: string): string[] {
  try {
    const value = JSON.parse(raw || '[]')
    return Array.isArray(value) ? value : []
  } catch {
    return []
  }
}

function splitTags(raw: string): string[] {
  return raw
    .split(/[,，、]+/)
    .map((t) => t.trim())
    .filter(Boolean)
}

function startEditSkill(id: number) {
  const sk = data.value.skills.find((s) => s.id === id)
  if (!sk) return
  editingSkill.value = id
  skillForm.name = sk.name
  skillForm.description = sk.description
  skillForm.when_to_use = sk.when_to_use
  skillForm.content = sk.content
  skillForm.tags = tagsOf(sk.tags).join('，')
}

async function saveSkill(id: number) {
  saving.value = true
  error.value = ''
  try {
    await api.updateSkill(id, {
      name: skillForm.name.trim(),
      description: skillForm.description.trim(),
      when_to_use: skillForm.when_to_use.trim(),
      content: skillForm.content.trim(),
      tags: splitTags(skillForm.tags),
    })
    editingSkill.value = null
    notice.value = '技能已保存'
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '保存技能失败'
  } finally {
    saving.value = false
  }
}

function startEditRecord(id: number) {
  const r = data.value.records.find((item) => item.id === id)
  if (!r) return
  editingRecord.value = id
  recordForm.content = r.content
  recordForm.tags = tagsOf(r.tags).join('，')
}

async function saveRecord(id: number) {
  saving.value = true
  error.value = ''
  try {
    await api.updateKnowledgeRecord(id, {
      content: recordForm.content.trim(),
      tags: splitTags(recordForm.tags),
    })
    editingRecord.value = null
    notice.value = '知识记录已保存'
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '保存知识记录失败'
  } finally {
    saving.value = false
  }
}

async function runOptimize() {
  if (!optimizeIds.value.length || !optimizeInstruction.value.trim()) return
  optimizing.value = true
  optimizeError.value = ''
  optimizeNotice.value = ''
  try {
    const res = await api.optimizeKnowledge(optimizeIds.value, optimizeInstruction.value.trim())
    optimizeNotice.value = res.summary || `已优化 ${res.skills.length} 个技能`
    optimizeIds.value = []
    optimizeInstruction.value = ''
    await load()
  } catch (e) {
    optimizeError.value = e instanceof Error ? e.message : '优化失败'
  } finally {
    optimizing.value = false
  }
}
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal knowledge-modal">
      <div class="doc-head">
        <h2>经验库</h2>
        <button class="btn ghost" @click="emit('close')">关闭</button>
      </div>

      <div class="knowledge-toolbar">
        <div class="knowledge-sub">
          {{
            mode === 'optimize'
              ? '勾选需要优化的 Skills，并告诉 Agent 怎么改。'
              : '把本次会话总结为 1 个可复用 Skill 和若干 RAG 记录；后续步骤与对话会按关键词自动检索并注入。'
          }}
        </div>
        <div class="knowledge-actions">
          <button
            v-if="data.skills.length"
            class="btn"
            @click="mode = mode === 'optimize' ? 'list' : 'optimize'"
          >
            {{ mode === 'optimize' ? '返回经验库' : '让 Agent 优化' }}
          </button>
          <button v-if="mode === 'list'" class="btn primary" :disabled="distilling || !requirementId" @click="distill">
            {{ distilling ? '正在提炼…' : '沉淀本次会话' }}
          </button>
        </div>
      </div>

      <p v-if="notice" class="knowledge-notice">{{ notice }}</p>
      <p v-if="error || loading" class="error-text">{{ error || '加载中…' }}</p>

      <div v-if="mode === 'optimize'" class="knowledge-optimize">
        <div class="optimize-list">
          <label v-for="sk in data.skills" :key="sk.id" class="optimize-item">
            <input v-model="optimizeIds" type="checkbox" :value="sk.id" />
            <span class="know-name">{{ sk.name }}</span>
            <span v-if="tagsOf(sk.tags).length" class="know-tag">
              {{ tagsOf(sk.tags).slice(0, 3).join(' / ') }}
            </span>
          </label>
          <div v-if="!data.skills.length" class="group-empty">暂无 Skills</div>
        </div>
        <textarea
          v-model="optimizeInstruction"
          rows="4"
          placeholder="例如：把索引相关注意事项补充进 content，删除过时信息，保持名称不变"
        ></textarea>
        <p v-if="optimizeError" class="error-text">{{ optimizeError }}</p>
        <p v-if="optimizeNotice" class="knowledge-notice">{{ optimizeNotice }}</p>
        <div class="know-edit-actions">
          <button class="btn ghost" :disabled="optimizing" @click="mode = 'list'">返回</button>
          <button
            class="btn primary"
            :disabled="optimizing || !optimizeIds.length || !optimizeInstruction.trim()"
            @click="runOptimize"
          >
            {{ optimizing ? 'Agent 正在优化…' : '开始优化' }}
          </button>
        </div>
      </div>

      <div v-else class="knowledge-body">
        <div class="knowledge-group">
          <div class="group-title">Skills · {{ data.skills.length }}</div>
          <div v-for="sk in data.skills" :key="sk.id" class="know-item">
            <template v-if="editingSkill === sk.id">
              <div class="field">
                <label>名称</label>
                <input v-model="skillForm.name" />
              </div>
              <div class="field">
                <label>描述</label>
                <input v-model="skillForm.description" />
              </div>
              <div class="field">
                <label>适用场景</label>
                <input v-model="skillForm.when_to_use" />
              </div>
              <div class="field">
                <label>标签（逗号分隔）</label>
                <input v-model="skillForm.tags" />
              </div>
              <div class="field">
                <label>内容（Markdown）</label>
                <textarea v-model="skillForm.content" rows="10"></textarea>
              </div>
              <div class="know-edit-actions">
                <button class="btn ghost" :disabled="saving" @click="editingSkill = null">取消</button>
                <button class="btn primary" :disabled="saving" @click="saveSkill(sk.id)">
                  {{ saving ? '保存中…' : '保存' }}
                </button>
              </div>
            </template>
            <template v-else>
              <div class="know-head">
                <span class="know-name">{{ sk.name }}</span>
                <span class="know-head-actions">
                  <button class="btn ghost tiny" @click="startEditSkill(sk.id)">编辑</button>
                  <button class="btn ghost tiny" @click="removeSkill(sk.id)">删除</button>
                </span>
              </div>
              <div v-if="sk.when_to_use" class="know-when">适用：{{ sk.when_to_use }}</div>
              <div v-if="tagsOf(sk.tags).length" class="know-tags">
                <span v-for="t in tagsOf(sk.tags)" :key="t" class="know-tag">{{ t }}</span>
              </div>
              <details class="know-details">
                <summary>查看内容</summary>
                <pre class="know-content">{{ sk.content }}</pre>
              </details>
            </template>
          </div>
          <div v-if="!data.skills.length" class="group-empty">暂无 Skills</div>
        </div>

        <div class="knowledge-group">
          <div class="group-title">RAG 记录 · {{ data.records.length }}</div>
          <div v-for="r in data.records" :key="r.id" class="know-item">
            <template v-if="editingRecord === r.id">
              <div class="field">
                <label>内容</label>
                <textarea v-model="recordForm.content" rows="3"></textarea>
              </div>
              <div class="field">
                <label>标签（逗号分隔）</label>
                <input v-model="recordForm.tags" />
              </div>
              <div class="know-edit-actions">
                <button class="btn ghost" :disabled="saving" @click="editingRecord = null">取消</button>
                <button class="btn primary" :disabled="saving" @click="saveRecord(r.id)">
                  {{ saving ? '保存中…' : '保存' }}
                </button>
              </div>
            </template>
            <template v-else>
              <div class="know-head">
                <span class="know-content-inline">{{ r.content }}</span>
                <span class="know-head-actions">
                  <button class="btn ghost tiny" @click="startEditRecord(r.id)">编辑</button>
                  <button class="btn ghost tiny" @click="removeRecord(r.id)">删除</button>
                </span>
              </div>
              <div v-if="tagsOf(r.tags).length" class="know-tags">
                <span v-for="t in tagsOf(r.tags)" :key="t" class="know-tag">{{ t }}</span>
              </div>
            </template>
          </div>
          <div v-if="!data.records.length" class="group-empty">暂无 RAG 记录</div>
        </div>
      </div>
    </div>
  </div>
</template>