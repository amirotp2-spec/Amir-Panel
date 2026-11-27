import React, { createContext, useContext, useEffect, useState } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import {
  LayoutDashboard, Server, ArrowDownToLine, Users, FileCode2, Rss, Activity, Shuffle,
  ArrowUpFromLine, QrCode, DatabaseBackup, ScrollText, Settings as SettingsIcon, LogOut,
  Menu, X, Languages, ShieldCheck,
} from 'lucide-react'
import { useI18n } from '../i18n'
import { api } from '../api/client'
import type { Admin } from '../api/types'
import { Button } from './kit'

// --- node filter context (multi-node) -------------------------------------

interface NodeFilterCtx {
  selected: number // 0 = all nodes
  setSelected: (id: number) => void
}
const NodeFilterContext = createContext<NodeFilterCtx>({ selected: 0, setSelected: () => {} })
export function NodeFilterProvider({ children }: { children: React.ReactNode }) {
  const [selected, setSelected] = useState<number>(() => {
    const v = localStorage.getItem('amir.nodeFilter')
    return v ? parseInt(v, 10) || 0 : 0
  })
  useEffect(() => {
    localStorage.setItem('amir.nodeFilter', String(selected))
  }, [selected])
  return <NodeFilterContext.Provider value={{ selected, setSelected }}>{children}</NodeFilterContext.Provider>
}
export function useNodeFilter() {
  return useContext(NodeFilterContext)
}

// --- layout ----------------------------------------------------------------

const NAV = [
  { to: '/', icon: LayoutDashboard, key: 'nav_dashboard' },
  { to: '/nodes', icon: Server, key: 'nav_nodes' },
  { to: '/inbounds', icon: ArrowDownToLine, key: 'nav_inbounds' },
  { to: '/clients', icon: Users, key: 'nav_clients' },
  { to: '/configurations', icon: FileCode2, key: 'nav_configurations' },
  { to: '/subscriptions', icon: Rss, key: 'nav_subscriptions' },
  { to: '/traffic', icon: Activity, key: 'nav_traffic' },
  { to: '/routing', icon: Shuffle, key: 'nav_routing' },
  { to: '/outbounds', icon: ArrowUpFromLine, key: 'nav_outbounds' },
  { to: '/qr', icon: QrCode, key: 'nav_qr' },
  { to: '/backups', icon: DatabaseBackup, key: 'nav_backups' },
  { to: '/logs', icon: ScrollText, key: 'nav_logs' },
  { to: '/settings', icon: SettingsIcon, key: 'nav_settings' },
]

export function Logo({ compact }: { compact?: boolean }) {
  return (
    <div className="flex items-center gap-2.5">
      <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-gradient-to-br from-blue-600 to-sky-500 shadow-glow">
        <ShieldCheck className="h-5 w-5 text-white" />
      </div>
      {!compact && (
        <div className="leading-tight">
          <p className="text-[15px] font-extrabold tracking-tight">Amir Panel</p>
          <p className="text-[10px] font-semibold text-muted">XRAY MANAGEMENT</p>
        </div>
      )}
    </div>
  )
}

export function AppLayout({ admin }: { admin: Admin | null }) {
  const { t, lang, setLang } = useI18n()
  const navigate = useNavigate()
  const [mobileOpen, setMobileOpen] = useState(false)

  const logout = async () => {
    try {
      await api.post('/api/logout')
    } finally {
      navigate('/login')
    }
  }

  const nav = (
    <nav className="flex flex-1 flex-col gap-0.5 overflow-y-auto px-3 py-2">
      {NAV.map(({ to, icon: Icon, key }) => (
        <NavLink
          key={to}
          to={to}
          end={to === '/'}
          onClick={() => setMobileOpen(false)}
          className={({ isActive }) =>
            `flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-semibold transition-all ${
              isActive
                ? 'bg-gradient-to-l from-blue-600/25 to-sky-500/10 text-sky-300 shadow-glow'
                : 'text-muted hover:bg-white/[0.05] hover:text-txt'
            }`
          }
        >
          <Icon className="h-4.5 w-4.5 shrink-0" />
          <span>{t(key)}</span>
        </NavLink>
      ))}
    </nav>
  )

  const footer = (
    <div className="border-t border-line px-4 py-3 text-center">
      <p className="text-xs font-bold text-muted" dir="rtl">{t('madeBy')}</p>
    </div>
  )

  return (
    <div className="flex min-h-screen">
      {/* desktop sidebar */}
      <aside className="sticky top-0 hidden h-screen w-60 shrink-0 flex-col border-e border-line bg-panel/70 backdrop-blur-xl md:flex">
        <div className="px-4 py-5">
          <Logo />
        </div>
        {nav}
        {footer}
      </aside>

      {/* mobile sidebar */}
      {mobileOpen && (
        <div className="fixed inset-0 z-40 md:hidden">
          <div className="absolute inset-0 bg-black/70 backdrop-blur-sm" onClick={() => setMobileOpen(false)} />
          <aside className="fade-in absolute inset-y-0 start-0 flex w-64 flex-col border-e border-line bg-panel">
            <div className="flex items-center justify-between px-4 py-4">
              <Logo />
              <button className="btn-icon btn-ghost" onClick={() => setMobileOpen(false)}>
                <X className="h-4 w-4" />
              </button>
            </div>
            {nav}
            {footer}
          </aside>
        </div>
      )}

      {/* main column */}
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-30 flex items-center justify-between gap-3 border-b border-line bg-base/80 px-4 py-3 backdrop-blur-xl md:px-6">
          <div className="flex items-center gap-3">
            <button className="btn-icon btn-ghost md:hidden" onClick={() => setMobileOpen(true)}>
              <Menu className="h-4.5 w-4.5" />
            </button>
            <div className="md:hidden">
              <Logo compact />
            </div>
          </div>
          <div className="flex items-center gap-2">
            <Button
              variant="ghost"
              className="!px-3"
              onClick={() => setLang(lang === 'fa' ? 'en' : 'fa')}
              title="Language / زبان"
            >
              <Languages className="h-4 w-4" />
              <span className="text-xs font-bold">{lang === 'fa' ? 'EN' : 'فا'}</span>
            </Button>
            <div className="hidden items-center gap-2 rounded-xl border border-line bg-white/[0.04] px-3 py-1.5 sm:flex">
              <span className="h-2 w-2 rounded-full bg-emerald-400 pulse-dot" />
              <span className="text-xs font-bold">{admin?.username ?? ''}</span>
            </div>
            <Button variant="ghost" className="!px-3" onClick={logout} title={t('logout')}>
              <LogOut className="h-4 w-4" />
            </Button>
          </div>
        </header>

        <main className="fade-in mx-auto w-full max-w-7xl flex-1 px-4 py-6 md:px-6">
          <Outlet />
        </main>

        <footer className="border-t border-line px-4 py-3 text-center">
          <p className="text-xs font-bold text-muted" dir="rtl">{t('madeBy')}</p>
        </footer>
      </div>
    </div>
  )
}
