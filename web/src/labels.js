const STATUS_LABELS = {
  enabled: '已启用',
  disabled: '已禁用',
  builtin: '内置',
}

const STATUS_TAG_TYPES = {
  enabled: 'success',
  disabled: 'info',
  builtin: 'warning',
}

export function statusLabel(status) {
  return STATUS_LABELS[status] || '未知'
}

export function statusTagType(status) {
  return STATUS_TAG_TYPES[status] || 'info'
}

const dateFormatter = new Intl.DateTimeFormat('zh-CN', {
  dateStyle: 'medium',
  timeStyle: 'short',
})

export function formatTime(value) {
  if (!value) return '—'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '—'
  return dateFormatter.format(date)
}

export function skillKey(skill) {
  return `${skill.sourceId}/${skill.status}/${skill.name}`
}
