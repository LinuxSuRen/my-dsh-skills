export const STATUS_ALL = 'all'
export const STATUS_ENABLED = 'enabled'
export const STATUS_DISABLED = 'disabled'
export const STATUS_BUILTIN = 'builtin'

export const VIEW_STORAGE_KEY = 'askills.view'

// filterSkills narrows the skill list by free-text query, source and
// status. Keeping it free of DOM access makes it unit-testable.
export function filterSkills(skills, { query = '', source = 'all', status = 'all' } = {}) {
  const keyword = query.trim().toLowerCase()
  return skills.filter((skill) => {
    if (source !== 'all' && skill.sourceId !== source) return false
    if (status !== 'all' && skill.status !== status) return false
    if (keyword === '') return true
    return [skill.name, skill.description, skill.whenToUse]
      .filter(Boolean)
      .some((value) => String(value).toLowerCase().includes(keyword))
  })
}

export function sourceCounts(skills) {
  const counts = {}
  for (const skill of skills) {
    counts[skill.sourceId] = (counts[skill.sourceId] || 0) + 1
  }
  return counts
}

// initialView prefers the view the user picked before and otherwise
// defaults to cards on narrow viewports and the table on wide ones.
export function initialView(storage, width) {
  try {
    const stored = storage?.getItem(VIEW_STORAGE_KEY)
    if (stored === 'table' || stored === 'cards') return stored
  } catch {
    // Storage can be unavailable (private mode, embedded webview).
  }
  return width < 1024 ? 'cards' : 'table'
}
