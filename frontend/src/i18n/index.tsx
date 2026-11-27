import React, { createContext, useCallback, useContext, useEffect, useState } from 'react'
import fa, { type Dict } from './fa'
import en from './en'
import { api } from '../api/client'

export type Lang = 'fa' | 'en'

const dicts: Record<Lang, Dict> = { fa, en }

interface I18nCtx {
  lang: Lang
  dir: 'rtl' | 'ltr'
  t: (key: keyof Dict | string) => string
  setLang: (l: Lang) => void
}

const Ctx = createContext<I18nCtx>({ lang: 'fa', dir: 'rtl', t: (k) => String(k), setLang: () => {} })

export function LangProvider({ children }: { children: React.ReactNode }) {
  const [lang, setLangState] = useState<Lang>(() => {
    const saved = localStorage.getItem('amir.lang')
    return saved === 'en' ? 'en' : 'fa' // Persian is the default
  })

  const dir: 'rtl' | 'ltr' = lang === 'fa' ? 'rtl' : 'ltr'

  useEffect(() => {
    document.documentElement.lang = lang
    document.documentElement.dir = dir
  }, [lang, dir])

  const setLang = useCallback((l: Lang) => {
    setLangState(l)
    localStorage.setItem('amir.lang', l)
    // persist as the panel-wide default (best effort)
    api.post('/api/settings', { language: l }).catch(() => {})
  }, [])

  const t = useCallback(
    (key: keyof Dict | string) => {
      const d = dicts[lang] as Record<string, string>
      return d[key as string] ?? (key as string)
    },
    [lang],
  )

  return <Ctx.Provider value={{ lang, dir, t, setLang }}>{children}</Ctx.Provider>
}

export function useI18n() {
  return useContext(Ctx)
}

// --- formatting helpers ---------------------------------------------------

export function fmtBytes(n: number | null | undefined): string {
  if (n === null || n === undefined || isNaN(n)) return '—'
  if (n < 1024) return `${n} B`
  const units = ['KB', 'MB', 'GB', 'TB', 'PB']
  let v = n
  let i = -1
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v >= 100 ? Math.round(v) : v.toFixed(v >= 10 ? 1 : 2)} ${units[i]}`
}

export function fmtDate(iso: string | null | undefined, lang: Lang): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (isNaN(d.getTime())) return '—'
  return d.toLocaleString(lang === 'fa' ? 'fa-IR' : 'en-GB', {
    year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit',
  })
}

export function fmtUptime(seconds: number | null | undefined): string {
  if (seconds === null || seconds === undefined) return '—'
  const d = Math.floor(seconds / 86400)
  const h = Math.floor((seconds % 86400) / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  if (d > 0) return `${d}d ${h}h`
  if (h > 0) return `${h}h ${m}m`
  return `${m}m`
}

export function fmtRemaining(expiresAt: string | null | undefined, lang: Lang): string {
  if (!expiresAt) return '—'
  const ms = new Date(expiresAt).getTime() - Date.now()
  if (isNaN(ms)) return '—'
  if (ms <= 0) return lang === 'fa' ? 'منقضی شده' : 'expired'
  const days = Math.floor(ms / 86400000)
  const hours = Math.floor((ms % 86400000) / 3600000)
  if (days > 0) return lang === 'fa' ? `${days} روز` : `${days}d`
  if (hours > 0) return lang === 'fa' ? `${hours} ساعت` : `${hours}h`
  const minutes = Math.max(1, Math.floor((ms % 3600000) / 60000))
  return lang === 'fa' ? `${minutes} دقیقه` : `${minutes}m`
}
