import React, { createContext, useContext, useEffect, useRef, useState } from 'react'
import { X, Loader2, Inbox, AlertTriangle } from 'lucide-react'
import { useI18n } from '../i18n'

// --- primitives -----------------------------------------------------------

export function Card({ children, className = '' }: { children: React.ReactNode; className?: string }) {
  return <div className={`glass p-5 ${className}`}>{children}</div>
}

export function SectionTitle({ children, right }: { children: React.ReactNode; right?: React.ReactNode }) {
  return (
    <div className="mb-4 flex items-center justify-between gap-3">
      <h2 className="text-lg font-bold">{children}</h2>
      {right}
    </div>
  )
}

type BtnVariant = 'primary' | 'ghost' | 'danger' | 'warn'
export function Button({
  variant = 'ghost', children, onClick, disabled, type = 'button', className = '', title,
}: {
  variant?: BtnVariant
  children: React.ReactNode
  onClick?: (e: React.MouseEvent) => void
  disabled?: boolean
  type?: 'button' | 'submit'
  className?: string
  title?: string
}) {
  const cls = { primary: 'btn-primary', ghost: 'btn-ghost', danger: 'btn-danger', warn: 'btn-warn' }[variant]
  return (
    <button type={type} onClick={onClick} disabled={disabled} title={title} className={`${cls} ${className}`}>
      {children}
    </button>
  )
}

export function Field({ label, children, hint }: { label: string; children: React.ReactNode; hint?: string }) {
  return (
    <div>
      <label className="lbl">{label}</label>
      {children}
      {hint && <p className="mt-1 text-[11px] text-muted/80">{hint}</p>}
    </div>
  )
}

export function Input(props: React.InputHTMLAttributes<HTMLInputElement>) {
  return <input {...props} className={`inp ${props.className ?? ''}`} />
}

export function Select(props: React.SelectHTMLAttributes<HTMLSelectElement>) {
  return (
    <select {...props} className={`inp appearance-none ${props.className ?? ''}`}>
      {props.children}
    </select>
  )
}

export function Textarea(props: React.TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return <textarea {...props} className={`inp direction-ltr font-mono ${props.className ?? ''}`} />
}

export function Switch({ checked, onChange, label }: { checked: boolean; onChange: (v: boolean) => void; label?: string }) {
  return (
    <button
      type="button"
      onClick={() => onChange(!checked)}
      className="flex items-center gap-2.5 cursor-pointer select-none"
    >
      <span
        className={`relative h-6 w-11 rounded-full transition-colors duration-200 ${
          checked ? 'bg-gradient-to-l from-blue-600 to-sky-500 shadow-glow' : 'bg-white/10'
        }`}
      >
        <span
          className={`absolute top-0.5 h-5 w-5 rounded-full bg-white transition-all duration-200 ${
            checked ? 'start-[1.4rem]' : 'start-0.5'
          }`}
        />
      </span>
      {label && <span className="text-sm text-muted">{label}</span>}
    </button>
  )
}

const badgeColors: Record<string, string> = {
  active: 'bg-emerald-500/15 text-emerald-300 border-emerald-500/30',
  online: 'bg-emerald-500/15 text-emerald-300 border-emerald-500/30',
  expiring: 'bg-amber-500/15 text-amber-300 border-amber-500/30',
  warn: 'bg-amber-500/15 text-amber-300 border-amber-500/30',
  expired: 'bg-red-500/15 text-red-300 border-red-500/30',
  offline: 'bg-red-500/15 text-red-300 border-red-500/30',
  quota: 'bg-orange-500/15 text-orange-300 border-orange-500/30',
  disabled: 'bg-slate-500/15 text-slate-300 border-slate-500/30',
  unknown: 'bg-slate-500/15 text-slate-400 border-slate-500/30',
  info: 'bg-blue-500/15 text-sky-300 border-blue-500/30',
}

export function Badge({ tone = 'info', children, dot }: { tone?: string; children: React.ReactNode; dot?: boolean }) {
  const c = badgeColors[tone] ?? badgeColors.info
  return (
    <span className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-[11px] font-bold ${c}`}>
      {dot && <span className={`h-1.5 w-1.5 rounded-full bg-current ${tone === 'online' || tone === 'active' ? 'pulse-dot' : ''}`} />}
      {children}
    </span>
  )
}

export function Spinner({ className = '' }: { className?: string }) {
  return <Loader2 className={`h-5 w-5 animate-spin text-accent-bright ${className}`} />
}

export function EmptyState({ title, action, icon }: { title: string; action?: React.ReactNode; icon?: React.ReactNode }) {
  return (
    <div className="flex flex-col items-center justify-center gap-3 py-14 text-center">
      <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-accent-soft text-accent-bright">
        {icon ?? <Inbox className="h-7 w-7" />}
      </div>
      <p className="text-sm text-muted">{title}</p>
      {action}
    </div>
  )
}

export function StatCard({ label, value, sub, icon, tone = 'info' }: {
  label: string
  value: React.ReactNode
  sub?: React.ReactNode
  icon?: React.ReactNode
  tone?: 'info' | 'ok' | 'err' | 'warn'
}) {
  const toneCls = {
    info: 'from-blue-600/20 to-sky-500/10 text-sky-300',
    ok: 'from-emerald-600/20 to-emerald-500/10 text-emerald-300',
    err: 'from-red-600/20 to-red-500/10 text-red-300',
    warn: 'from-amber-600/20 to-amber-500/10 text-amber-300',
  }[tone]
  return (
    <div className="glass glass-hover relative overflow-hidden p-4">
      <div className={`absolute inset-0 bg-gradient-to-br ${toneCls} opacity-60 pointer-events-none`} />
      <div className="relative flex items-start justify-between gap-2">
        <div>
          <p className="text-xs font-semibold text-muted">{label}</p>
          <p className="mt-1.5 text-2xl font-bold tracking-tight">{value}</p>
          {sub && <p className="mt-1 text-[11px] text-muted">{sub}</p>}
        </div>
        {icon && <div className={`rounded-xl bg-white/5 p-2.5 ${toneCls.split(' ').pop()}`}>{icon}</div>}
      </div>
    </div>
  )
}

export function UsageBar({ used, limit }: { used: number; limit: number }) {
  if (limit <= 0) return <span className="text-xs text-muted">—</span>
  const pct = Math.min(100, Math.round((used / limit) * 100))
  const color = pct >= 100 ? 'bg-red-500' : pct >= 80 ? 'bg-amber-500' : 'bg-gradient-to-l from-blue-600 to-sky-400'
  return (
    <div className="min-w-[7rem]">
      <div className="h-1.5 w-full overflow-hidden rounded-full bg-white/10">
        <div className={`h-full rounded-full ${color}`} style={{ width: `${pct}%` }} />
      </div>
      <p className="mt-1 text-[10px] text-muted">{pct}%</p>
    </div>
  )
}

// --- modal ---------------------------------------------------------------

export function Modal({ open, onClose, title, children, wide }: {
  open: boolean
  onClose: () => void
  title: React.ReactNode
  children: React.ReactNode
  wide?: boolean
}) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onClose()
    if (open) window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [open, onClose])

  if (!open) return null
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div className="absolute inset-0 bg-black/70 backdrop-blur-sm" onClick={onClose} />
      <div className={`glass fade-in relative z-10 max-h-[90vh] w-full overflow-y-auto p-6 ${wide ? 'max-w-3xl' : 'max-w-xl'}`}>
        <div className="mb-5 flex items-center justify-between">
          <h3 className="text-base font-bold">{title}</h3>
          <button onClick={onClose} className="btn-icon btn-ghost" aria-label="close">
            <X className="h-4 w-4" />
          </button>
        </div>
        {children}
      </div>
    </div>
  )
}

// --- confirm dialog --------------------------------------------------------

const ConfirmCtx = createContext<(opts: {
  title: string
  message: string
  danger?: boolean
  onConfirm: () => void
}) => void>(() => {})

export function ConfirmProvider({ children }: { children: React.ReactNode }) {
  const { t } = useI18n()
  const [state, setState] = useState<{
    title: string
    message: string
    danger?: boolean
    onConfirm: () => void
  } | null>(null)

  return (
    <ConfirmCtx.Provider
      value={(opts) => setState(opts)}
    >
      {children}
      <Modal open={!!state} onClose={() => setState(null)} title={state?.title ?? ''}>
        <div className="space-y-4">
          <div className="flex items-start gap-3">
            <AlertTriangle className={`mt-0.5 h-5 w-5 shrink-0 ${state?.danger ? 'text-red-400' : 'text-amber-400'}`} />
            <p className="text-sm leading-6 text-muted">{state?.message}</p>
          </div>
          <div className="flex justify-end gap-2">
            <Button onClick={() => setState(null)}>{t('cancel')}</Button>
            <Button
              variant={state?.danger ? 'danger' : 'primary'}
              onClick={() => {
                state?.onConfirm()
                setState(null)
              }}
            >
              {t('confirm')}
            </Button>
          </div>
        </div>
      </Modal>
    </ConfirmCtx.Provider>
  )
}

export function useConfirm() {
  return useContext(ConfirmCtx)
}

// copy button helper -------------------------------------------------------

export function CopyButton({ text, children, className = '' }: { text: string; children?: React.ReactNode; className?: string }) {
  const [done, setDone] = useState(false)
  const timer = useRef<number | null>(null)
  useEffect(() => () => { if (timer.current) window.clearTimeout(timer.current) }, [])
  return (
    <Button
      variant="ghost"
      className={className}
      onClick={async () => {
        try {
          await navigator.clipboard.writeText(text)
        } catch {
          const ta = document.createElement('textarea')
          ta.value = text
          document.body.appendChild(ta)
          ta.select()
          document.execCommand('copy')
          ta.remove()
        }
        setDone(true)
        timer.current = window.setTimeout(() => setDone(false), 1500)
      }}
    >
      {done ? '✓' : children ?? 'copy'}
    </Button>
  )
}
