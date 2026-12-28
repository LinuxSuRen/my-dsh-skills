<script setup>
import { computed } from 'vue'

import { formatTime, statusLabel, statusTagType } from '../labels'

const visible = defineModel({ type: Boolean, default: false })

const props = defineProps({
  skill: { type: Object, default: null },
  sources: { type: Array, default: () => [] },
  content: { type: String, default: '' },
  loading: { type: Boolean, default: false },
})

const installedLabel = computed(() => {
  const labels = Object.fromEntries(props.sources.map((source) => [source.id, source.label]))
  return (props.skill?.installedIn || []).map((id) => labels[id] || id).join('、')
})
</script>

<template>
  <el-dialog
    v-model="visible"
    width="min(760px, 94vw)"
    top="6vh"
    destroy-on-close
    class="skill-dialog"
  >
    <template #header>
      <div v-if="skill" class="skill-dialog__header">
        <div class="skill-dialog__heading">
          <p class="skill-dialog__eyebrow">{{ skill.sourceLabel }}</p>
          <h2 class="skill-dialog__title">{{ skill.name }}</h2>
        </div>
        <el-tag :type="statusTagType(skill.status)" effect="light">
          {{ statusLabel(skill.status) }}
        </el-tag>
      </div>
    </template>

    <div v-if="skill" class="skill-dialog__body">
      <dl class="skill-meta">
        <div class="skill-meta__row">
          <dt>目录</dt>
          <dd class="mono">{{ skill.path || '内置（二进制）' }}</dd>
        </div>
        <div v-if="skill.modTime" class="skill-meta__row">
          <dt>更新于</dt>
          <dd>{{ formatTime(skill.modTime) }}</dd>
        </div>
        <div v-if="installedLabel" class="skill-meta__row">
          <dt>已安装于</dt>
          <dd>{{ installedLabel }}</dd>
        </div>
        <div v-if="skill.error" class="skill-meta__row">
          <dt>诊断</dt>
          <dd class="danger">{{ skill.error }}</dd>
        </div>
      </dl>

      <section v-if="skill.whenToUse" class="skill-when">
        <h3>适用场景</h3>
        <p>{{ skill.whenToUse }}</p>
      </section>

      <section class="skill-source">
        <h3>SKILL.md</h3>
        <div v-if="loading" class="skill-source__loading">
          <el-skeleton :rows="8" animated />
        </div>
        <pre v-else class="skill-source__content">{{ content || '（内容为空）' }}</pre>
      </section>
    </div>
  </el-dialog>
</template>

<style scoped>
.skill-dialog__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-3);
  padding-right: var(--space-5);
}

.skill-dialog__heading {
  min-width: 0;
}

.skill-dialog__eyebrow {
  margin: 0 0 2px;
  color: var(--color-text-dim);
  font-size: 12px;
}

.skill-dialog__title {
  margin: 0;
  font-family: var(--font-mono);
  font-size: 19px;
  overflow-wrap: anywhere;
}

.skill-meta {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 20px;
  margin: 0 0 var(--space-4);
}

.skill-meta__row {
  min-width: 0;
}

.skill-meta dt {
  color: var(--color-text-dim);
  font-size: 12px;
}

.skill-meta dd {
  margin: 0;
  color: var(--color-text-primary);
  font-size: 13px;
  overflow-wrap: anywhere;
}

.skill-when {
  margin-bottom: var(--space-4);
}

.skill-when h3,
.skill-source h3 {
  margin: 0 0 6px;
  color: var(--color-text-secondary);
  font-size: 13px;
  font-weight: 600;
}

.skill-when p {
  margin: 0;
  color: var(--color-text-primary);
  font-size: 13.5px;
  white-space: pre-wrap;
}

.skill-source__content {
  max-height: 46dvh;
  overflow: auto;
  margin: 0;
  padding: 14px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  background: var(--color-bg-sunken);
  font-family: var(--font-mono);
  font-size: 12.5px;
  line-height: 1.65;
  white-space: pre-wrap;
}

@media (max-width: 640px) {
  .skill-meta {
    grid-template-columns: 1fr;
  }

  .skill-source__content {
    max-height: 40dvh;
  }
}
</style>
