import React, { createContext, useCallback, useContext, useState } from 'react'
import { CheckCircle2, XCircle, Info } from 'lucide-react'

type ToastKind = 'success' | 'error' | 'info'
interface Toast {
  id: number
  kind: ToastKind
  text: string
}

const Ctx = createContext<(kind: ToastKind, text: string) => void>(() => {})

export function ToastProvider({ children }: { children: React.ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([])

  const push = useCallback((kind: ToastKind, text: string) => {
    const id = Date.now() + Math.random()
    setToasts((ts) => [...ts, { id, kind, text }])
    window.setTimeout(() => {
      setToasts((ts) => ts.filter((t) => t.id !== id))
    }, 4200)
  }, [])

  return (
    <Ctx.Provider value={push}>
      {children}
      <div className="pointer-events-none fixed bottom-4 start-4 z-[60] flex w-80 flex-col gap-2">
        {toasts.map((t) => (
          <div
            key={t.id}
            className={`glass fade-in pointer-events-auto flex items-center gap-2.5 border p-3 text-sm ${
              t.kind === 'success'
                ? 'border-emerald-500/30 text-emerald-200'
                : t.kind === 'error'
                  ? 'border-red-500/30 text-red-200'
                  : 'border-blue-500/30 text-sky-200'
            }`}
          >
            {t.kind === 'success' ? (
              <CheckCircle2 className="h-4.5 w-4.5 shrink-0" />
            ) : t.kind === 'error' ? (
              <XCircle className="h-4.5 w-4.5 shrink-0" />
            ) : (
              <Info className="h-4.5 w-4.5 shrink-0" />
            )}
            <span className="leading-5">{t.text}</span>
          </div>
        ))}
      </div>
    </Ctx.Provider>
  )
}

export function useToast() {
  const push = useContext(Ctx)
  return {
    success: (text: string) => push('success', text),
    error: (text: string) => push('error', text),
    info: (text: string) => push('info', text),
  }
}
