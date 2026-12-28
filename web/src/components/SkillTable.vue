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

function rowKey(skill) {
  return `${skill.sourceId}/${skill.status}/${skill.name}`
}

function isBusy(skill) {
  return props.busyKey === `${skill.sourceId}/${skill.name}`
}
</script>

<template>
  <div class="panel table-panel">
    <div class="table-wrap">
      <el-table :data="skills" :row-key="rowKey" class="skill-table">
        <el-table-column label="技能" min-width="220">
          <template #default="{ row }">
            <div class="cell-name">
              <button type="button" class="skill-name" @click="emit('open', row)">
                {{ row.name }}
              </button>
              <div class="cell-name__badges">
                <el-tag v-if="row.symlink" size="small" type="info" effect="plain">
                  软链接
                </el-tag>
                <el-tag
                  v-if="row.installedIn && row.installedIn.length"
                  size="small"
                  type="warning"
                  effect="plain"
                  :title="`已安装于 ${installedLabel(row)}`"
                >
                  已安装
                </el-tag>
                <el-tag
                  v-if="row.error"
                  size="small"
                  type="danger"
                  effect="plain"
                  :title="row.error"
                >
                  frontmatter 异常
                </el-tag>
              </div>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="来源" width="200">
          <template #default="{ row }">
            <el-tag size="small" effect="plain" class="source-tag">
              {{ row.sourceLabel }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="状态" width="96">
          <template #default="{ row }">
            <el-tag size="small" :type="statusTagType(row.status)" effect="light">
              {{ statusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="说明" min-width="260">
          <template #default="{ row }">
            <span class="skill-desc" :title="row.description">
              {{ row.description || '暂无描述' }}
            </span>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="150" align="right">
          <template #default="{ row }">
            <div class="cell-actions">
              <el-button link type="primary" @click="emit('open', row)">
                详情
              </el-button>
              <el-button
                v-if="!row.readOnly"
                link
                :type="row.status === 'enabled' ? 'danger' : 'success'"
                :loading="isBusy(row)"
                @click="emit('toggle', row)"
              >
                {{ row.status === 'enabled' ? '禁用' : '启用' }}
              </el-button>
              <span v-else class="cell-actions__muted">只读</span>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<style scoped>
.table-panel {
  overflow: hidden;
}

.table-wrap {
  width: 100%;
  overflow-x: auto;
}

.skill-table {
  min-width: 780px;
}

.cell-name {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
}

.skill-name {
  padding: 0;
  border: 0;
  background: none;
  color: var(--color-text-primary);
  font-family: var(--font-mono);
  font-size: 13.5px;
  font-weight: 600;
  text-align: left;
  cursor: pointer;
}

.skill-name:hover {
  color: var(--color-accent);
  text-decoration: underline;
  text-underline-offset: 3px;
}

.cell-name__badges {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.source-tag {
  max-width: 100%;
}

.skill-desc {
  display: -webkit-box;
  overflow: hidden;
  color: var(--color-text-secondary);
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.cell-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
}

.cell-actions__muted {
  color: var(--color-text-dim);
  font-size: 12px;
}

@media (max-width: 768px) {
  .skill-name {
    display: inline-flex;
    align-items: center;
    min-height: 44px;
  }
}
</style>
