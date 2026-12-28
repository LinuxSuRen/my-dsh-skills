export const PAGE_SIZE_OPTIONS = [10, 20, 50, 100]
export const DEFAULT_PAGE_SIZE = PAGE_SIZE_OPTIONS[0]

// pageCount always reports at least one page so the pager never renders
// a "page 0 of 0" state, even when the filtered list is empty.
export function pageCount(total, pageSize) {
  const size = Number(pageSize)
  const count = Number(total)
  if (!Number.isFinite(size) || size <= 0) return 1
  if (!Number.isFinite(count) || count <= 0) return 1
  return Math.max(1, Math.ceil(count / size))
}

// clampPage keeps the current page inside the range produced by the
// current filters. Filters and refreshes can shrink the list at any
// time, so the pager asks this instead of trusting the stored page.
export function clampPage(page, total, pageSize) {
  const current = Math.trunc(Number(page))
  if (!Number.isFinite(current)) return 1
  return Math.min(Math.max(1, current), pageCount(total, pageSize))
}

// paginate returns the slice for one page plus the normalized page and
// total page count, which keeps the view free of off-by-one logic.
export function paginate(items, { page = 1, pageSize = DEFAULT_PAGE_SIZE } = {}) {
  const list = Array.isArray(items) ? items : []
  const current = clampPage(page, list.length, pageSize)
  const start = (current - 1) * pageSize
  return {
    items: list.slice(start, start + pageSize),
    page: current,
    pages: pageCount(list.length, pageSize),
  }
}
