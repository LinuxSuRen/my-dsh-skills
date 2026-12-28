const DEFAULT_TIMEOUT = 15000

export class ApiError extends Error {
  constructor(message, code = 'unknown') {
    super(message)
    this.name = 'ApiError'
    this.code = code
  }
}

async function request(path, { method = 'GET', body, timeout = DEFAULT_TIMEOUT } = {}) {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), timeout)
  let response
  try {
    response = await fetch(path, {
      method,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: controller.signal,
    })
  } catch (error) {
    if (error?.name === 'AbortError') {
      throw new ApiError('请求超时，请稍后重试', 'timeout')
    }
    throw new ApiError('无法连接后端服务，请确认 askills dashboard 仍在运行', 'network')
  } finally {
    clearTimeout(timer)
  }

  let payload = null
  try {
    payload = await response.json()
  } catch {
    payload = null
  }

  if (!response.ok) {
    throw new ApiError(
      payload?.error?.message || `请求失败（HTTP ${response.status}）`,
      payload?.error?.code || `http_${response.status}`,
    )
  }
  return payload?.data ?? null
}

export function getState() {
  return request('/api/state')
}

export function getSkillContent({ sourceId, name, status }) {
  const query = new URLSearchParams({ source: sourceId, name, status })
  return request(`/api/skills/content?${query.toString()}`)
}

export function setSkillEnabled({ sourceId, name }, enabled) {
  return request(`/api/skills/${enabled ? 'enable' : 'disable'}`, {
    method: 'POST',
    body: { source: sourceId, name },
  })
}
