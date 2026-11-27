import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { LangProvider, useI18n, fmtBytes, fmtRemaining } from '../i18n'

function Probe() {
  const { t, lang, dir } = useI18n()
  return (
    <div>
      <span data-testid="dir">{dir}</span>
      <span data-testid="lang">{lang}</span>
      <span data-testid="nav">{t('nav_nodes')}</span>
      <span data-testid="missing">{t('definitely_missing_key')}</span>
    </div>
  )
}

describe('i18n', () => {
  it('defaults to Persian with RTL direction', () => {
    render(
      <LangProvider>
        <Probe />
      </LangProvider>,
    )
    expect(screen.getByTestId('lang').textContent).toBe('fa')
    expect(screen.getByTestId('dir').textContent).toBe('rtl')
    // Persian translation is applied
    expect(screen.getByTestId('nav').textContent).toMatch(/نود/)
    // missing keys fall back to the key itself (never crash)
    expect(screen.getByTestId('missing').textContent).toBe('definitely_missing_key')
  })
})

describe('fmtBytes', () => {
  it('formats byte sizes correctly', () => {
    expect(fmtBytes(0)).toBe('0 B')
    expect(fmtBytes(1024)).toBe('1.00 KB')
    expect(fmtBytes(1536)).toBe('1.50 KB')
    expect(fmtBytes(1048576)).toBe('1.00 MB')
    expect(fmtBytes(null)).toBe('—')
  })
})

describe('fmtRemaining', () => {
  it('detects expired clients', () => {
    expect(fmtRemaining('2000-01-01T00:00:00Z', 'en')).toBe('expired')
    expect(fmtRemaining(null, 'en')).toBe('—')
  })
  it('shows days remaining', () => {
    const future = new Date(Date.now() + 3 * 86400000).toISOString()
    expect(fmtRemaining(future, 'en')).toBe('3d')
  })
})
