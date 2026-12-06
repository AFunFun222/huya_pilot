<script setup lang="ts">
const emit = defineEmits<{
  (e: 'create'): void
}>()

const items = [
  {
    title: '建需求，切分支',
    desc: '自动生成 feature/zjx_* 或 fix/zjx_*，从 master 拉取后创建，并记录基线 commit。',
  },
  {
    title: '选服务，有依据',
    desc: '按需求文本、已选仓库的 go.mod 依赖和历史共现推荐服务，每条候选都附证据。',
  },
  {
    title: '两轮追问，定模式',
    desc: '先对齐需求理解，再对齐实现理解；随后由你确认 TDD 或 SDD 开发模式。',
  },
  {
    title: '关卡确认，再交付',
    desc: '分析、编码、测试、提交与测试分支合并逐步确认；生产发布始终是红线。',
  },
]
</script>

<template>
  <div class="welcome">
    <div class="welcome-inner">
      <div class="welcome-kicker">WELCOME</div>
      <h1>Huya_Pilot</h1>
      <p class="welcome-lede">
        从需求到上线的研发副驾驶。Agent 负责跑流程，关键节点停下来等你拍板。
      </p>
      <div class="welcome-actions">
        <button class="btn primary" @click="emit('create')">新建第一个需求</button>
      </div>

      <ol class="welcome-list">
        <li v-for="(item, index) in items" :key="item.title">
          <span class="welcome-no">{{ String(index + 1).padStart(2, '0') }}</span>
          <div>
            <div class="welcome-item-title">{{ item.title }}</div>
            <p class="welcome-item-desc">{{ item.desc }}</p>
          </div>
        </li>
      </ol>
    </div>
  </div>
</template>
