<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { marked } from 'marked'
import { api } from '../api'
import type { Doc } from '../types'

const props = defineProps<{
  requirementId: number
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const docs = ref<Doc[]>([])
const selected = ref('')
const html = ref('')
const error = ref('')
const maximized = ref(false)
const preview = ref<HTMLElement | null>(null)

const typeLabel: Record<string, string> = {
  analysis: '需求分析',
  requirement: '需求描述',
  parsed: '需求解析',
  qa: '问答记录',
  radius: '修改半径',
  split: '拆分文档',
  test: '测试报告',
  monitor: '监控方案',
  release: '发布',
  config: '配置',
  other: '其他',
}

const priority: Record<string, number> = { analysis: 0, requirement: 1, parsed: 2 }

const markdownDocs = computed(() => {
  const unique = new Map<string, Doc>()
  for (const d of docs.value) {
    if (!d.path.toLowerCase().endsWith('.md')) continue
    const name = d.path.split('/').pop() || d.path
    const key = `${d.doc_type}|${name}`
    const prev = unique.get(key)
    if (!prev || d.created_at > prev.created_at) unique.set(key, d)
  }
  return Array.from(unique.values()).sort(
    (a, b) => (priority[a.doc_type] ?? 9) - (priority[b.doc_type] ?? 9),
  )
})

interface DocGroup {
  key: string
  label: string
  docs: Doc[]
}

const groupDefs: Array<{ key: string; label: string; types: string[] }> = [
  { key: 'requirement', label: '需求文档', types: ['requirement', 'parsed', 'analysis', 'qa', 'radius'] },
  { key: 'split', label: '拆分文档', types: ['split'] },
  { key: 'delivery', label: '测试与交付', types: ['test', 'release', 'monitor'] },
  { key: 'config', label: '配置文档', types: ['config'] },
  { key: 'other', label: '其他', types: ['other', 'attachment'] },
]

const groupedDocs = computed<DocGroup[]>(() => {
  const groups: DocGroup[] = []
  for (const def of groupDefs) {
    const list = markdownDocs.value.filter((d) => def.types.includes(d.doc_type))
    if (list.length) groups.push({ key: def.key, label: def.label, docs: list })
  }
  return groups
})

const openGroups = reactive<Record<string, boolean>>({})

function toggleGroup(key: string) {
  openGroups[key] = openGroups[key] === false
}

function docName(d: Doc): string {
  const name = d.path.split('/').pop() || d.path
  return name.replace(/\.md$/i, '')
}

function docKind(d: Doc): string {
  return typeLabel[d.doc_type] || d.doc_type
}

onMounted(async () => {
  try {
    docs.value = await api.documents(props.requirementId)
    const first = markdownDocs.value.find((d) => d.doc_type === 'analysis') || markdownDocs.value[0]
    if (first) {
      await select(first.path)
    } else {
      error.value = '暂无 Markdown 文档'
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : '加载文档失败'
  }
})

async function select(path: string) {
  selected.value = path
  error.value = ''
  try {
    const res = await api.documentContent(props.requirementId, path)
    html.value = marked.parse(res.content || '', { async: false }) as string
  } catch (e) {
    html.value = ''
    error.value = e instanceof Error ? e.message : '读取文档失败'
  } finally {
    await nextTick()
    if (preview.value) preview.value.scrollTop = 0
  }
}
</script>

<template>
  <div class="modal-mask" @click.self="emit('close')">
    <div class="modal doc-modal" :class="{ maximized }">
      <div class="doc-head" @dblclick.self="maximized = !maximized">
        <h2 @dblclick="maximized = !maximized">需求文档</h2>
        <div class="doc-head-actions">
          <button class="btn ghost" :title="maximized ? '还原窗口' : '最大化窗口'" @click="maximized = !maximized">
            {{ maximized ? '还原' : '最大化' }}
          </button>
          <button class="btn ghost" @click="emit('close')">关闭</button>
        </div>
      </div>
      <div class="doc-body">
        <aside class="doc-list">
          <div v-for="g in groupedDocs" :key="g.key" class="doc-group">
            <button class="doc-group-head" @click="toggleGroup(g.key)">
              <span>{{ openGroups[g.key] === false ? '▸' : '▾' }} {{ g.label }}</span>
              <span class="doc-count">{{ g.docs.length }}</span>
            </button>
            <div v-show="openGroups[g.key] !== false" class="doc-group-body">
              <button
                v-for="d in g.docs"
                :key="d.path"
                class="doc-item"
                :class="{ active: d.path === selected }"
                @click="select(d.path)"
              >
                <span class="doc-name">{{ docName(d) }}</span>
                <span class="doc-kind">{{ docKind(d) }}</span>
              </button>
            </div>
          </div>
          <div v-if="!markdownDocs.length" class="group-empty">暂无 Markdown 文档</div>
        </aside>
        <div ref="preview" class="doc-preview">
          <div v-if="error" class="error-text">{{ error }}</div>
          <div v-else class="markdown" v-html="html"></div>
        </div>
      </div>
    </div>
  </div>
</template>
