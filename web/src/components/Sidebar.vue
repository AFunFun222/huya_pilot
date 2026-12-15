<script setup lang="ts">
import type { Requirement } from '../types'

defineProps<{
  active: Requirement[]
  history: Requirement[]
  archived: Requirement[]
  selectedId: number | null
  stepTotal: number
}>()

const emit = defineEmits<{
  (e: 'select', id: number): void
  (e: 'create'): void
  (e: 'knowledge'): void
  (e: 'settings'): void
}>()

const statusText: Record<string, string> = {
  draft: '待开始',
  running: '执行中',
  waiting_human: '等待确认',
  failed: '失败',
  completed: '已完成',
  archived: '已归档',
  aborted: '已终止',
}

function statusLabel(status: string): string {
  return statusText[status] || status
}
</script>

<template>
  <aside class="sidebar">
    <div class="sidebar-header">
      <div class="brand">Huya_Pilot</div>
      <div class="brand-sub">人机协同研发工作台</div>
    </div>

    <div class="sidebar-scroll">
      <div class="group-title">正在进行 <span class="count">{{ active.length }}</span></div>
      <div v-if="!active.length" class="group-empty">还没有进行中的需求</div>
      <div
        v-for="r in active"
        :key="r.id"
        class="req-card"
        :class="{ active: r.id === selectedId }"
        @click="emit('select', r.id)"
      >
        <div class="req-name">{{ r.name }}</div>
        <div class="req-meta">
          <span class="dot" :class="'dot-' + r.status"></span>
          {{ statusLabel(r.status) }} · 第 {{ r.current_step || 0 }}/{{ stepTotal }} 步
        </div>
        <div class="req-branch">{{ r.branch_name }}</div>
      </div>

      <div class="group-title">历史 <span class="count">{{ history.length }}</span></div>
      <div v-if="!history.length" class="welcome-mini">
        <div class="welcome-mini-title">欢迎使用 Huya_Pilot</div>
        <ul>
          <li>新建需求，自动创建分支</li>
          <li>每个关卡由你确认</li>
          <li>完成的需求归档在这里</li>
        </ul>
      </div>
      <div
        v-for="r in history"
        :key="r.id"
        class="req-card"
        :class="{ active: r.id === selectedId }"
        @click="emit('select', r.id)"
      >
        <div class="req-name">{{ r.name }}</div>
        <div class="req-meta">
          <span class="dot dot-completed"></span>
          {{ statusLabel(r.status) }} · 已归档
        </div>
        <div class="req-branch">{{ r.branch_name }}</div>
      </div>

      <details v-if="archived.length" class="archive">
        <summary>已归档 · {{ archived.length }}</summary>
        <div
          v-for="r in archived"
          :key="r.id"
          class="req-card"
          :class="{ active: r.id === selectedId }"
          @click="emit('select', r.id)"
        >
          <div class="req-name">{{ r.name }}</div>
          <div class="req-meta">{{ statusLabel(r.status) }}</div>
        </div>
      </details>
    </div>

    <div class="sidebar-footer">
      <button class="btn ghost full" @click="emit('knowledge')">经验库</button>
      <button class="btn ghost full" @click="emit('settings')">设置</button>
      <button class="btn primary full" @click="emit('create')">＋ 新建需求</button>
    </div>
  </aside>
</template>
