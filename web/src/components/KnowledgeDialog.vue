<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { api } from '../api'
import KnowledgeSkillCard from './KnowledgeSkillCard.vue'
import type { KnowledgeData, KnowledgeSkillDraft } from '../types'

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
const recordForm = reactive({ content: '', tags: '' })
const mode = ref<'list' | 'optimize'>('list')
const tab = ref<'task' | 'convention'>('task')
const maximized = ref(false)
const optimizeIds = ref<number[]>([])
const optimizeInstruction = ref('')
const optimizing = ref(false)
const optimizeError = ref('')
const optimizeNotice = ref('')
const conventionDistilling = ref(false)
const creating = ref(false)
const creatingBusy = ref(false)
const createForm = reactive({ name: '', description: '', when_to_use: '', content: '', tags: '' })

const taskSkills = computed(() => data.value.skills.filter((s) => s.kind !== 'convention'))
const conventions = computed(() => data.value.skills.filter((s) => s.kind === 'convention'))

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

async function distillConvention() {
  if (!props.requirementId) return
  conventionDistilling.value = true
  error.value = ''
  notice.value = ''
  try {
    const skill = await api.distillConvention(props.requirementId)
    notice.value = `已沉淀约定：${skill.name}`
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '沉淀约定失败'
  } finally {
    conventionDistilling.value = false
  }
}

async function saveConvention() {
  creatingBusy.value = true
  error.value = ''
  notice.value = ''
  try {
    const skill = await api.createConvention({
      name: createForm.name.trim(),
      description: createForm.description.trim(),
      when_to_use: createForm.when_to_use.trim(),
      content: createForm.content.trim(),
      tags: splitTags(createForm.tags),
    })
    creating.value = false
    createForm.name = ''
    createForm.description = ''
    createForm.when_to_use = ''
    createForm.content = ''
    createForm.tags = ''
    notice.value = `已新增约定：${skill.name}`
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '新增约定失败'
  } finally {
    creatingBusy.value = false
  }
}

function startCreate() {
  creating.value = true
  error.value = ''
  notice.value = ''
}

function selectTab(next: 'task' | 'convention') {
  tab.value = next
  editingSkill.value = null
  error.value = ''
}

async function removeSkill(id: number) {
  const skill = data.value.skills.find((s) => s.id === id)
  const label = skill?.kind === 'convention' ? '这条约定' : '这个技能'
  if (!window.confirm(`确定删除${label}？`)) return
  try {
    await api.deleteSkill(id)
    if (editingSkill.value === id) editingSkill.value = null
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
  editingSkill.value = id
}

async function saveSkill(id: number, payload: KnowledgeSkillDraft) {
  saving.value = true
  error.value = ''
  try {
    await api.updateSkill(id, payload)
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
    <div class="modal knowledge-modal" :class="{ maximized }">
      <div class="doc-head" @dblclick.self="maximized = !maximized">
        <h2 @dblclick="maximized = !maximized">经验库</h2>
        <div class="doc-head-actions">
          <button class="btn ghost" :title="maximized ? '还原窗口' : '最大化窗口'" @click="maximized = !maximized">
            {{ maximized ? '还原' : '最大化' }}
          </button>
          <button class="btn ghost" @click="emit('close')">关闭</button>
        </div>
      </div>

      <div class="knowledge-toolbar">
        <div class="knowledge-sub">
          任务级经验来自本次会话沉淀，按关键词注入；约定是你对 Agent 的行为要求，所有步骤与对话都会注入且优先级更高。用上方 Tab 切换。
        </div>
        <div class="knowledge-actions">
          <button
            v-if="data.skills.length"
            class="btn"
            @click="mode = mode === 'optimize' ? 'list' : 'optimize'"
          >
            {{ mode === 'optimize' ? '返回经验库' : '让 Agent 优化' }}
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
            <span v-if="sk.kind === 'convention'" class="know-tag">约定</span>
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

      <template v-else>
        <div class="knowledge-tabs">
          <button class="knowledge-tab" :class="{ active: tab === 'task' }" @click="selectTab('task')">
            任务级 Skills <span class="knowledge-tab-count">{{ taskSkills.length }}</span>
          </button>
          <button
            class="knowledge-tab"
            :class="{ active: tab === 'convention' }"
            @click="selectTab('convention')"
          >
            约定 <span class="knowledge-tab-count">{{ conventions.length }}</span>
          </button>
        </div>

        <div v-if="tab === 'task'" class="knowledge-body">
          <div class="knowledge-panel-head">
            <div class="knowledge-panel-title">任务级 Skills</div>
            <button class="btn primary tiny" :disabled="distilling || !requirementId" @click="distill">
              {{ distilling ? '正在提炼…' : '沉淀本次会话' }}
            </button>
          </div>
          <div class="knowledge-panel-sub">把当前需求会话总结为 1 个技能与若干 RAG 记录，后续按服务名/模块/关键词自动检索。</div>

          <KnowledgeSkillCard
            v-for="sk in taskSkills"
            :key="sk.id"
            :skill="sk"
            :editing="editingSkill === sk.id"
            :saving="saving"
            @edit="startEditSkill(sk.id)"
            @cancel="editingSkill = null"
            @remove="removeSkill(sk.id)"
            @save="saveSkill(sk.id, $event)"
          />
          <div v-if="!taskSkills.length" class="group-empty">暂无任务级 Skills</div>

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

        <div v-else class="knowledge-body">
          <div class="knowledge-panel-head">
            <div class="knowledge-panel-title">约定</div>
            <div class="knowledge-panel-actions">
              <button
                class="btn ghost tiny"
                :disabled="conventionDistilling || !requirementId"
                @click="distillConvention"
              >
                {{ conventionDistilling ? '正在提炼…' : '从当前会话沉淀' }}
              </button>
              <button class="btn primary tiny" @click="startCreate">新建约定</button>
            </div>
          </div>
          <div class="knowledge-panel-sub">约定是用户要求 Agent 遵守的行为规则，例如「修改前先确认工作区、禁止私自还原改动」。</div>

          <div v-if="creating" class="know-item">
            <div class="field">
              <label>名称</label>
              <input v-model="createForm.name" placeholder="例如：修改前先确认工作区" />
            </div>
            <div class="field">
              <label>描述</label>
              <input v-model="createForm.description" placeholder="一句话说明这条约定约束什么" />
            </div>
            <div class="field">
              <label>适用场景</label>
              <input v-model="createForm.when_to_use" placeholder="例如：修改代码或依赖之前" />
            </div>
            <div class="field">
              <label>标签（逗号分隔）</label>
              <input v-model="createForm.tags" placeholder="工作区，git，依赖" />
            </div>
            <div class="field">
              <label>内容（Markdown，按条列出）</label>
              <textarea
                v-model="createForm.content"
                rows="8"
                placeholder="1. 修改前先执行 git status / git diff，发现用户手动改动必须先确认；&#10;2. 禁止私自执行 git restore / git checkout 还原用户改动；"
              ></textarea>
            </div>
            <div class="know-edit-actions">
              <button class="btn ghost" :disabled="creatingBusy" @click="creating = false">取消</button>
              <button
                class="btn primary"
                :disabled="creatingBusy || !createForm.name.trim() || !createForm.content.trim()"
                @click="saveConvention"
              >
                {{ creatingBusy ? '保存中…' : '保存' }}
              </button>
            </div>
          </div>

          <KnowledgeSkillCard
            v-for="sk in conventions"
            :key="sk.id"
            :skill="sk"
            :editing="editingSkill === sk.id"
            :saving="saving"
            @edit="startEditSkill(sk.id)"
            @cancel="editingSkill = null"
            @remove="removeSkill(sk.id)"
            @save="saveSkill(sk.id, $event)"
          />
          <div v-if="!conventions.length && !creating" class="group-empty">暂无约定</div>
        </div>
      </template>
    </div>
  </div>
</template>
