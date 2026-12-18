<script setup>
import { computed } from 'vue'

import { statusLabel, statusTagType } from '../labels'

const props = defineProps({
  skills: { type: Array, required: true },
  sources: { type: Array, default: () => [] },
  busyKey: { type: String, default: '' },
})

const emit = defineEmits(['open', 'toggle'])

const sourceLabels = computed(() =>
  Object.fromEntries(props.sources.map((source) => [source.id, source.label])),
)

function installedLabel(skill) {
  return (skill.installedIn || [])
    .map((id) => sourceLabels.value[id] || id)
    .join('、')
}

function isBusy(skill) {
  return props.busyKey === `${skill.sourceId}/${skill.name}`
}
</script>

<template>
  <div class="card-grid">
    <article
      v-for="skill in skills"
      :key="`${skill.sourceId}/${skill.status}/${skill.name}`"
      class="skill-card"
      :class="`skill-card--${skill.status}`"
    >
      <div class="skill-card__top">
        <button type="button" class="skill-card__name" @click="emit('open', skill)">
          {{ skill.name }}
        </button>
        <el-tag size="small" :type="statusTagType(skill.status)" effect="light">
          {{ statusLabel(skill.status) }}
        </el-tag>
      </div>

      <p class="skill-card__source">
        <span class="source-dot" aria-hidden="true"></span>
        <span class="source-label">{{ skill.sourceLabel }}</span>
        <span v-if="skill.symlink" class="skill-card__flag">软链接</span>
      </p>

      <p class="skill-card__desc">{{ skill.description || '暂无描述' }}</p>
      <p v-if="skill.error" class="skill-card__error">{{ skill.error }}</p>
      <p v-if="skill.installedIn && skill.installedIn.length" class="skill-card__installed">
        已安装于 {{ installedLabel(skill) }}
      </p>

      <div class="skill-card__foot">
        <span class="skill-card__path" :title="skill.path || '内置技能'">
          {{ skill.path || '内置技能' }}
        </span>
        <div class="skill-card__actions">
          <el-button size="small" text @click="emit('open', skill)">
            详情
          </el-button>
          <el-button
            v-if="!skill.readOnly"
            size="small"
            plain
            :type="skill.status === 'enabled' ? 'danger' : 'primary'"
            :loading="isBusy(skill)"
            @click="emit('toggle', skill)"
          >
            {{ skill.status === 'enabled' ? '禁用' : '启用' }}
          </el-button>
        </div>
      </div>
    </article>
  </div>
</template>

<style scoped>
.card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 330px), 1fr));
  gap: var(--space-3);
}

.skill-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 190px;
  padding: var(--space-4);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-bg-panel);
  box-shadow: var(--shadow-panel);
}

.skill-card--disabled {
  background: var(--color-bg-sunken);
  border-style: dashed;
}

.skill-card--builtin {
  border-style: dashed;
}

.skill-card__top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-2);
}

.skill-card__name {
  padding: 0;
  border: 0;
  background: none;
  color: var(--color-text-primary);
  font-family: var(--font-mono);
  font-size: 15px;
  font-weight: 600;
  text-align: left;
  overflow-wrap: anywhere;
  cursor: pointer;
}

.skill-card__name:hover {
  color: var(--color-accent);
  text-decoration: underline;
  text-underline-offset: 3px;
}

.skill-card__source {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin: 0;
  color: var(--color-text-dim);
  font-size: 12px;
}

.source-dot {
  flex: none;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--color-accent);
}

.source-label {
  min-width: 0;
  overflow-wrap: anywhere;
}

.skill-card__flag {
  padding-left: 6px;
  border-left: 1px solid var(--color-border);
}

.skill-card__desc {
  display: -webkit-box;
  overflow: hidden;
  margin: 0;
  color: var(--color-text-secondary);
  font-size: 13px;
  line-height: 1.6;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
}

.skill-card__error {
  margin: 0;
  color: var(--color-danger);
  font-size: 12px;
}

.skill-card__installed {
  margin: 0;
  color: var(--color-warning);
  font-size: 12px;
}

.skill-card__foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2);
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid var(--color-border);
}

.skill-card__path {
  overflow: hidden;
  max-width: 100%;
  color: var(--color-text-dim);
  font-family: var(--font-mono);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.skill-card__actions {
  display: flex;
  gap: 6px;
  margin-left: auto;
}

@media (max-width: 768px) {
  .skill-card__name {
    display: inline-flex;
    align-items: center;
    min-height: 44px;
  }
}
</style>
