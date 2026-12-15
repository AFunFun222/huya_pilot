<script setup lang="ts">
import { reactive, watch } from 'vue'
import type { KnowledgeSkill, KnowledgeSkillDraft } from '../types'

const props = defineProps<{
  skill: KnowledgeSkill
  editing: boolean
  saving: boolean
}>()

const emit = defineEmits<{
  (e: 'edit'): void
  (e: 'cancel'): void
  (e: 'remove'): void
  (e: 'save', payload: KnowledgeSkillDraft): void
}>()

const form = reactive({ name: '', description: '', when_to_use: '', content: '', tags: '' })

watch(
  () => props.editing,
  (editing) => {
    if (!editing) return
    form.name = props.skill.name
    form.description = props.skill.description
    form.when_to_use = props.skill.when_to_use
    form.content = props.skill.content
    form.tags = tagsOf(props.skill.tags).join('，')
  },
  { immediate: true },
)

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

function submit() {
  emit('save', {
    name: form.name.trim(),
    description: form.description.trim(),
    when_to_use: form.when_to_use.trim(),
    content: form.content.trim(),
    tags: splitTags(form.tags),
  })
}
</script>

<template>
  <div class="know-item">
    <template v-if="editing">
      <div class="field">
        <label>名称</label>
        <input v-model="form.name" />
      </div>
      <div class="field">
        <label>描述</label>
        <input v-model="form.description" />
      </div>
      <div class="field">
        <label>适用场景</label>
        <input v-model="form.when_to_use" />
      </div>
      <div class="field">
        <label>标签（逗号分隔）</label>
        <input v-model="form.tags" />
      </div>
      <div class="field">
        <label>内容（Markdown）</label>
        <textarea v-model="form.content" rows="10"></textarea>
      </div>
      <div class="know-edit-actions">
        <button class="btn ghost" :disabled="saving" @click="emit('cancel')">取消</button>
        <button class="btn primary" :disabled="saving" @click="submit">
          {{ saving ? '保存中…' : '保存' }}
        </button>
      </div>
    </template>
    <template v-else>
      <div class="know-head">
        <span class="know-name">{{ skill.name }}</span>
        <span class="know-head-actions">
          <button class="btn ghost tiny" @click="emit('edit')">编辑</button>
          <button class="btn ghost tiny" @click="emit('remove')">删除</button>
        </span>
      </div>
      <div v-if="skill.when_to_use" class="know-when">适用：{{ skill.when_to_use }}</div>
      <div v-if="tagsOf(skill.tags).length" class="know-tags">
        <span v-for="t in tagsOf(skill.tags)" :key="t" class="know-tag">{{ t }}</span>
      </div>
      <details class="know-details">
        <summary>查看内容</summary>
        <pre class="know-content">{{ skill.content }}</pre>
      </details>
    </template>
  </div>
</template>
