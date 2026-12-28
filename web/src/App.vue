<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { Refresh, Search } from '@element-plus/icons-vue'
import zhCn from 'element-plus/es/locale/lang/zh-cn'

import { getSkillContent, getState, setSkillEnabled } from './api'
import { filterSkills, initialView, sourceCounts, VIEW_STORAGE_KEY } from './filter'
import {
  DEFAULT_PAGE_SIZE,
  PAGE_SIZE_OPTIONS,
  clampPage,
  paginate,
} from './pagination'
import SkillCards from './components/SkillCards.vue'
import SkillDetail from './components/SkillDetail.vue'
import SkillTable from './components/SkillTable.vue'

const state = ref(emptyState())
const loading = ref(true)
const loadError = ref('')
const query = ref('')
const sourceFilter = ref('all')
const statusFilter = ref('all')
const view = ref(initialView(readStorage(), window.innerWidth))
const page = ref(1)
const pageSize = ref(DEFAULT_PAGE_SIZE)
const viewportWidth = ref(window.innerWidth)
const resultsRef = ref(null)
const busyKey = ref('')
const detailOpen = ref(false)
const detailSkill = ref(null)
const detailContent = ref('')
const detailLoading = ref(false)

const statusOptions = [
  { value: 'all', label: '全部状态' },
  { value: 'enabled', label: '已启用' },
  { value: 'disabled', label: '已禁用' },
  { value: 'builtin', label: '内置' },
]

function emptyState() {
  return {
    sources: [],
    skills: [],
    stats: { enabled: 0, disabled: 0, builtin: 0, sources: 0 },
  }
}

function readStorage() {
  try {
    return window.localStorage
  } catch {
    return null
  }
}

const stats = computed(() => state.value.stats)

const sourceOptions = computed(() => {
  const counts = sourceCounts(state.value.skills)
  return [
    { value: 'all', label: '全部来源', count: state.value.skills.length },
    ...state.value.sources.map((source) => ({
      value: source.id,
      label: source.exists ? source.label : `${source.label}（不存在）`,
      count: counts[source.id] || 0,
    })),
  ]
})

const filtered = computed(() =>
  filterSkills(state.value.skills, {
    query: query.value,
    source: sourceFilter.value,
    status: statusFilter.value,
  }),
)

const paged = computed(() =>
  paginate(filtered.value, { page: page.value, pageSize: pageSize.value }),
)

const visibleSkills = computed(() => paged.value.items)

const totalPages = computed(() => paged.value.pages)

// A short result set needs no pager, but once the user picked another
// page size the pager stays so that they can switch back.
const showPager = computed(
  () =>
    filtered.value.length > DEFAULT_PAGE_SIZE ||
    pageSize.value !== DEFAULT_PAGE_SIZE,
)

// The pager keeps its own touch targets. Wide screens get the full
// layout; tablets and phones trade the controls that do not fit for
// larger buttons, and the narrowest screens show a page indicator
// instead of page numbers so 320px never needs horizontal scrolling.
const pagerLayout = computed(() => {
  if (viewportWidth.value <= 480) return 'prev, slot, next'
  if (viewportWidth.value <= 768) return 'prev, pager, next'
  if (viewportWidth.value <= 1023) return 'sizes, prev, pager, next'
  return 'sizes, prev, pager, next, jumper'
})

const pagerCount = computed(() => (viewportWidth.value <= 1023 ? 5 : 7))

const hasFilters = computed(
  () =>
    query.value.trim() !== '' ||
    sourceFilter.value !== 'all' ||
    statusFilter.value !== 'all',
)

watch([query, sourceFilter, statusFilter], () => {
  page.value = 1
})

watch(pageSize, () => {
  page.value = 1
})

// A refresh or a status toggle can shrink the list under the current
// page; clamp it so the pager never points past the last page.
watch(
  () => filtered.value.length,
  (length) => {
    page.value = clampPage(page.value, length, pageSize.value)
  },
)

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    state.value = await getState()
  } catch (error) {
    loadError.value = error.message
  } finally {
    loading.value = false
  }
}

function resetFilters() {
  query.value = ''
  sourceFilter.value = 'all'
  statusFilter.value = 'all'
}

function switchView(next) {
  view.value = next
  try {
    window.localStorage.setItem(VIEW_STORAGE_KEY, next)
  } catch {
    // Storage can be unavailable; the switch still works for this page.
  }
}

function skillIdentity(skill) {
  return `${skill.sourceId}/${skill.name}`
}

async function toggle(skill) {
  if (skill.readOnly) {
    return
  }
  const disabling = skill.status === 'enabled'
  if (disabling) {
    const source = state.value.sources.find((item) => item.id === skill.sourceId)
    const backup = source?.backupPath || '备份目录'
    try {
      await ElMessageBox.confirm(
        `禁用后会把「${skill.name}」的目录移动到 ${backup}，需要时可以在这里重新启用。`,
        '禁用技能',
        {
          confirmButtonText: '禁用',
          cancelButtonText: '取消',
          type: 'warning',
        },
      )
    } catch {
      return
    }
  }

  busyKey.value = skillIdentity(skill)
  try {
    state.value = await setSkillEnabled(skill, !disabling)
    ElMessage.success(disabling ? `已禁用 ${skill.name}` : `已启用 ${skill.name}`)
  } catch (error) {
    ElMessage.error(error.message)
  } finally {
    busyKey.value = ''
  }
}

async function openDetail(skill) {
  detailSkill.value = skill
  detailContent.value = ''
  detailLoading.value = true
  detailOpen.value = true
  try {
    const data = await getSkillContent(skill)
    detailContent.value = data?.content || ''
  } catch (error) {
    ElMessage.error(error.message)
  } finally {
    detailLoading.value = false
  }
}

function handleResize() {
  viewportWidth.value = window.innerWidth
}

function handlePageChange() {
  resultsRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function handlePageSizeChange() {
  resultsRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

onMounted(() => {
  load()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
})
</script>

<template>
  <div class="app-shell">
    <header class="app-header">
      <div class="app-header__inner">
        <a
          class="brand"
          href="https://github.com/LinuxSuRen/my-dsh-skills"
          target="_blank"
          rel="noreferrer"
        >
          <img class="brand__logo" src="/logo.svg" alt="" width="40" height="40" />
          <span class="brand__text">
            <span class="brand__title">技能面板</span>
            <span class="brand__sub">askills dashboard</span>
          </span>
        </a>
        <div class="app-header__actions">
          <span class="server-badge">本机服务 · 无需登录</span>
          <el-button
            class="refresh-button"
            :icon="Refresh"
            :loading="loading"
            @click="load"
          >
            刷新
          </el-button>
        </div>
      </div>
    </header>

    <main class="page">
      <section class="overview" aria-label="技能概览">
        <article class="stat-card stat-card--enabled">
          <span class="stat-card__value">{{ stats.enabled }}</span>
          <span class="stat-card__label">已启用</span>
        </article>
        <article class="stat-card stat-card--disabled">
          <span class="stat-card__value">{{ stats.disabled }}</span>
          <span class="stat-card__label">已禁用</span>
        </article>
        <article class="stat-card stat-card--builtin">
          <span class="stat-card__value">{{ stats.builtin }}</span>
          <span class="stat-card__label">内置技能</span>
        </article>
        <article class="stat-card stat-card--sources">
          <span class="stat-card__value">{{ stats.sources }}</span>
          <span class="stat-card__label">来源目录</span>
        </article>
      </section>

      <section class="toolbar" aria-label="筛选技能">
        <el-input
          v-model="query"
          class="toolbar__search"
          :prefix-icon="Search"
          placeholder="搜索技能名称、描述或适用场景"
          clearable
          aria-label="搜索技能"
        />
        <el-select
          v-model="sourceFilter"
          class="toolbar__select"
          aria-label="按来源筛选"
        >
          <el-option
            v-for="option in sourceOptions"
            :key="option.value"
            :label="option.label"
            :value="option.value"
          >
            <span class="filter-option">
              <span>{{ option.label }}</span>
              <span class="filter-option__count">{{ option.count }}</span>
            </span>
          </el-option>
        </el-select>
        <el-select
          v-model="statusFilter"
          class="toolbar__select"
          aria-label="按状态筛选"
        >
          <el-option
            v-for="option in statusOptions"
            :key="option.value"
            :label="option.label"
            :value="option.value"
          />
        </el-select>
        <div class="view-toggle" role="group" aria-label="视图切换">
          <el-button
            :type="view === 'table' ? 'primary' : 'default'"
            plain
            @click="switchView('table')"
          >
            表格
          </el-button>
          <el-button
            :type="view === 'cards' ? 'primary' : 'default'"
            plain
            @click="switchView('cards')"
          >
            卡片
          </el-button>
        </div>
      </section>

      <section ref="resultsRef" class="results" aria-live="polite">
        <div class="results__meta">
          <p class="results__count">
            共 <strong>{{ filtered.length }}</strong> 个技能
            <span v-if="hasFilters" class="results__hint">
              （从 {{ state.skills.length }} 个中筛选）
            </span>
          </p>
          <el-button
            v-if="hasFilters"
            link
            type="primary"
            @click="resetFilters"
          >
            清除筛选
          </el-button>
        </div>

        <div v-if="loading" class="panel state-panel">
          <el-skeleton :rows="6" animated />
        </div>
        <div v-else-if="loadError" class="panel state-panel">
          <p class="state-panel__title">无法加载技能列表</p>
          <p class="state-panel__text">{{ loadError }}</p>
          <el-button type="primary" @click="load">重试</el-button>
        </div>
        <div v-else-if="filtered.length === 0" class="panel state-panel">
          <el-empty
            :description="
              hasFilters
                ? '没有匹配的技能，试试调整筛选条件'
                : '尚未发现本地技能，可先运行 askills install 安装内置技能'
            "
          />
        </div>
        <template v-else>
          <SkillTable
            v-if="view === 'table'"
            :skills="visibleSkills"
            :sources="state.sources"
            :busy-key="busyKey"
            @open="openDetail"
            @toggle="toggle"
          />
          <SkillCards
            v-else
            :skills="visibleSkills"
            :sources="state.sources"
            :busy-key="busyKey"
            @open="openDetail"
            @toggle="toggle"
          />
          <div v-if="showPager" class="pager">
            <!-- Page size and jumper are Element Plus copy; keep it in Chinese. -->
            <el-config-provider :locale="zhCn">
              <el-pagination
                v-model:current-page="page"
                v-model:page-size="pageSize"
                :page-sizes="PAGE_SIZE_OPTIONS"
                :pager-count="pagerCount"
                :layout="pagerLayout"
                :total="filtered.length"
                background
                aria-label="技能列表分页"
                @current-change="handlePageChange"
                @size-change="handlePageSizeChange"
              >
                <span class="pager__status">
                  第 {{ paged.page }} / {{ totalPages }} 页
                </span>
              </el-pagination>
            </el-config-provider>
          </div>
        </template>
      </section>

      <footer class="app-footer">
        <p>
          禁用技能会把目录移动到同级的 <code>*.disabled</code> 备份目录，在此可随时恢复。
        </p>
        <p>
          <a
            href="https://github.com/LinuxSuRen/my-dsh-skills"
            target="_blank"
            rel="noreferrer"
          >LinuxSuRen/my-dsh-skills</a>
          · 仅监听本机
        </p>
      </footer>
    </main>

    <SkillDetail
      v-model="detailOpen"
      :skill="detailSkill"
      :sources="state.sources"
      :content="detailContent"
      :loading="detailLoading"
    />
  </div>
</template>

<style scoped>
.app-header {
  position: sticky;
  top: 0;
  z-index: 20;
  background: var(--color-ink);
  color: var(--color-cream);
  border-bottom: 1px solid rgba(245, 239, 226, 0.16);
}

.app-header__inner {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
  max-width: 1280px;
  margin: 0 auto;
  padding: 14px clamp(14px, 3vw, 28px);
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  color: inherit;
}

.brand:hover {
  text-decoration: none;
}

.brand__logo {
  width: 40px;
  height: 40px;
  border-radius: 10px;
}

.brand__text {
  display: flex;
  flex-direction: column;
}

.brand__title {
  font-family: var(--font-display);
  font-size: 21px;
  line-height: 1.2;
  letter-spacing: 0.06em;
}

.brand__sub {
  color: rgba(245, 239, 226, 0.62);
  font-family: var(--font-mono);
  font-size: 11px;
  letter-spacing: 0.06em;
}

.app-header__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-3);
}

.server-badge {
  padding: 3px 10px;
  border: 1px solid rgba(245, 239, 226, 0.25);
  border-radius: 999px;
  color: rgba(245, 239, 226, 0.7);
  font-size: 12px;
  white-space: nowrap;
}

.refresh-button {
  --el-button-bg-color: transparent;
  --el-button-text-color: var(--color-cream);
  --el-button-border-color: rgba(245, 239, 226, 0.4);
  --el-button-hover-bg-color: rgba(245, 239, 226, 0.12);
  --el-button-hover-text-color: var(--color-cream);
  --el-button-hover-border-color: rgba(245, 239, 226, 0.7);
}

.page {
  width: 100%;
  max-width: 1280px;
  margin: 0 auto;
  padding: clamp(16px, 3vw, 28px) clamp(12px, 3vw, 28px) var(--space-7);
}

.overview {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--space-3);
  margin-bottom: var(--space-4);
}

.stat-card {
  position: relative;
  overflow: hidden;
  padding: 14px 18px 14px 22px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-bg-panel);
  box-shadow: var(--shadow-panel);
}

.stat-card::before {
  content: '';
  position: absolute;
  inset: 0 auto 0 0;
  width: 4px;
  background: var(--stat-color, var(--color-accent));
}

.stat-card--enabled {
  --stat-color: var(--color-success);
}

.stat-card--disabled {
  --stat-color: var(--color-warning);
}

.stat-card--builtin {
  --stat-color: var(--color-text-dim);
}

.stat-card--sources {
  --stat-color: var(--color-accent);
}

.stat-card__value {
  display: block;
  font-family: var(--font-display);
  font-size: 30px;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
}

.stat-card__label {
  color: var(--color-text-secondary);
  font-size: 13px;
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-3);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-bg-panel);
  box-shadow: var(--shadow-panel);
}

.toolbar__search {
  flex: 1 1 260px;
  min-width: 0;
}

.toolbar__select {
  width: 190px;
}

.view-toggle {
  display: flex;
  gap: 6px;
  margin-left: auto;
}

.filter-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
}

.filter-option__count {
  color: var(--color-text-dim);
  font-family: var(--font-mono);
  font-size: 12px;
}

.results {
  margin-top: var(--space-4);
  scroll-margin-top: 88px;
}

.results__meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-2);
  margin-bottom: var(--space-3);
  min-height: 32px;
}

.results__count {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: 13px;
}

.results__count strong {
  color: var(--color-text-primary);
  font-family: var(--font-mono);
  font-size: 15px;
}

.results__hint {
  color: var(--color-text-dim);
}

.state-panel {
  padding: var(--space-6);
}

.state-panel__title {
  margin: 0 0 var(--space-1);
  font-size: 16px;
  font-weight: 600;
}

.state-panel__text {
  margin: 0 0 var(--space-4);
  color: var(--color-text-secondary);
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: var(--space-4);
}

.pager :deep(.el-pagination) {
  --el-pagination-button-bg-color: var(--color-bg-sunken);
  --el-pagination-bg-color: transparent;
  --el-pagination-border-radius: var(--radius-sm);
}

.pager__status {
  margin: 0 var(--space-2);
  color: var(--color-text-secondary);
  font-family: var(--font-mono);
  font-size: 13px;
  white-space: nowrap;
}

@media (max-width: 1023px) {
  .pager {
    justify-content: center;
  }

  .pager :deep(.el-pagination) {
    --el-pagination-button-width: 44px;
    --el-pagination-button-height: 44px;
    --el-pagination-font-size-small: 14px;
  }

  .pager :deep(.el-pager li) {
    height: 44px;
    line-height: 44px;
    min-width: 44px;
  }
}

.app-footer {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: var(--space-3);
  margin-top: var(--space-6);
  padding-top: var(--space-4);
  border-top: 1px solid var(--color-border);
  color: var(--color-text-dim);
  font-size: 12.5px;
}

.app-footer p {
  margin: 0;
}

@media (max-width: 860px) {
  .overview {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 768px) {
  .toolbar__search {
    flex-basis: 100%;
  }

  .toolbar__select {
    flex: 1 1 140px;
    width: auto;
  }

  .view-toggle {
    margin-left: 0;
    width: 100%;
  }

  .view-toggle :deep(.el-button) {
    flex: 1;
  }
}

@media (max-width: 560px) {
  .app-header__inner {
    padding: 12px 14px;
  }

  .brand__logo {
    width: 34px;
    height: 34px;
  }

  .brand__title {
    font-size: 18px;
  }

  .server-badge {
    display: none;
  }

  .stat-card {
    padding: 12px 14px 12px 18px;
  }

  .stat-card__value {
    font-size: 24px;
  }
}
</style>
