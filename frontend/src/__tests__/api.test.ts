import { describe, it, expect } from 'vitest'
import { getCsrf, setCsrf, ApiError } from '../api/client'
import { clientStatus } from '../pages/Clients'
import type { Client } from '../api/types'

describe('csrf handling', () => {
  it('stores and exposes the CSRF token', () => {
    setCsrf('abc123')
    expect(getCsrf()).toBe('abc123')
  })
})

describe('ApiError', () => {
  it('carries status and message', () => {
    const e = new ApiError(403, 'missing or invalid CSRF token')
    expect(e.status).toBe(403)
    expect(e.message).toContain('CSRF')
  })
})

function makeClient(partial: Partial<Client>): Client {
  return {
    id: 1, inbound_id: 1, name: 'c', email: 'c@panel', uuid: 'u', flow: '',
    traffic_limit: 0, used_up: 0, used_down: 0, expires_at: null, enabled: true,
    notes: '', created_at: '', updated_at: '', last_activity: null,
    ...partial,
  }
}

describe('clientStatus (mirrors backend enforcement rules)', () => {
  it('marks disabled clients', () => {
    expect(clientStatus(makeClient({ enabled: false }))).toBe('disabled')
  })
  it('marks expired clients', () => {
    expect(clientStatus(makeClient({ expires_at: '2000-01-01T00:00:00Z' }))).toBe('expired')
  })
  it('marks over-quota clients', () => {
    expect(clientStatus(makeClient({ traffic_limit: 100, used_up: 60, used_down: 40 }))).toBe('quota')
  })
  it('marks clients expiring within 7 days', () => {
    const soon = new Date(Date.now() + 2 * 86400000).toISOString()
    expect(clientStatus(makeClient({ expires_at: soon }))).toBe('expiring')
  })
  it('marks healthy clients as active', () => {
    const far = new Date(Date.now() + 90 * 86400000).toISOString()
    expect(clientStatus(makeClient({ expires_at: far, traffic_limit: 1000, used_up: 5 }))).toBe('active')
  })
})
