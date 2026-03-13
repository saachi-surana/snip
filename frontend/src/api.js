// Centralized API client. JWT is stored in module-level memory only (never localStorage).
let _token = null

export function setToken(t) {
  _token = t
}

export function getToken() {
  return _token
}

export function clearToken() {
  _token = null
}

const BASE_URL = import.meta.env.VITE_API_URL || ''

async function request(method, path, body) {
  const headers = { 'Content-Type': 'application/json' }
  if (_token) headers['Authorization'] = `Bearer ${_token}`

  const res = await fetch(`${BASE_URL}${path}`, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })

  if (res.status === 401) {
    clearToken()
    window.location.href = '/login'
    throw new Error('unauthorized')
  }

  if (res.status === 204) return null

  const data = await res.json()

  if (!res.ok) {
    throw new Error(data.error || `HTTP ${res.status}`)
  }

  return data
}

// Auth
export const api = {
  register: (email, password) =>
    request('POST', '/auth/register', { email, password }),

  login: (email, password) =>
    request('POST', '/auth/login', { email, password }),

  // Links
  createLink: (payload) =>
    request('POST', '/api/links', payload),

  listLinks: () =>
    request('GET', '/api/links'),

  deleteLink: (code) =>
    request('DELETE', `/api/links/${code}`),

  getAnalytics: (code) =>
    request('GET', `/api/links/${code}/analytics`),

  getQRBlob: async (code) => {
    const headers = {}
    if (_token) headers['Authorization'] = `Bearer ${_token}`
    const res = await fetch(`${BASE_URL}/api/links/${code}/qr`, { headers })
    if (res.status === 401) {
      clearToken()
      window.location.href = '/login'
      throw new Error('unauthorized')
    }
    if (!res.ok) {
      const data = await res.json().catch(() => ({}))
      throw new Error(data.error || `HTTP ${res.status}`)
    }
    return res.blob()
  },
}
