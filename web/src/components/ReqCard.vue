<script setup lang="ts">
import type { Requirement } from '../types'

const props = defineProps<{
  requirement: Requirement
  selected: boolean
  swiped: boolean
  statusLabel: string
  meta: string
}>()

const emit = defineEmits<{
  (e: 'select'): void
  (e: 'delete'): void
  (e: 'swipe', open: boolean): void
}>()

const SWIPE_THRESHOLD = 24
const CLICK_GUARD_MS = 300

let startX = 0
let startY = 0
let pressed = false
let swipedAt = 0

function onPointerDown(e: PointerEvent) {
  pressed = true
  startX = e.clientX
  startY = e.clientY
  ;(e.currentTarget as HTMLElement).setPointerCapture?.(e.pointerId)
}

function onPointerUp(e: PointerEvent) {
  if (!pressed) return
  pressed = false
  const dx = e.clientX - startX
  const dy = e.clientY - startY
  if (Math.abs(dx) < SWIPE_THRESHOLD || Math.abs(dx) < Math.abs(dy)) return
  swipedAt = Date.now()
  emit('swipe', dx < 0)
}

function onClick() {
  if (Date.now() - swipedAt < CLICK_GUARD_MS) return
  if (props.swiped) {
    emit('swipe', false)
    return
  }
  emit('select')
}
</script>

<template>
  <div class="req-row" :class="{ swiped }">
    <button class="req-delete" @click.stop="emit('delete')">删除</button>
    <div
      class="req-card"
      :class="{ active: selected }"
      @click="onClick"
      @pointerdown="onPointerDown"
      @pointerup="onPointerUp"
    >
      <div class="req-name">{{ requirement.name }}</div>
      <div class="req-meta">
        <span class="dot" :class="'dot-' + requirement.status"></span>
        {{ meta || statusLabel }}
      </div>
      <div v-if="requirement.branch_name" class="req-branch">{{ requirement.branch_name }}</div>
    </div>
  </div>
</template>
