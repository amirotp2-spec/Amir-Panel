import React, { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { ShieldCheck, Languages } from 'lucide-react'
import { useAuth } from '../App'
import { useI18n } from '../i18n'
import { Button, Field, Input } from '../ui/kit'
import { api } from '../api/client'

export default function Login({ mode }: { mode: 'login' | 'setup' }) {
  const { t, lang, setLang } = useI18n()
  const { login, setup } = useAuth()
  const navigate = useNavigate()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [confirmPw, setConfirmPw] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  // if the admin already exists, /setup should show the login screen
  useEffect(() => {
    if (mode === 'setup') {
      api.get<{ needs_setup: boolean }>('/api/me').then((me) => {
        if (!me.needs_setup) navigate('/login', { replace: true })
      }).catch(() => {})
    }
  }, [mode, navigate])

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    if (mode === 'setup') {
      if (username.trim().length < 3) return setError(t('usernameReq'))
      if (password.length < 8) return setError(t('passwordMin'))
      if (password !== confirmPw) {
        return setError(lang === 'fa' ? 'گذرواژه‌ها یکسان نیستند' : 'Passwords do not match')
      }
    }
    setBusy(true)
    try {
      if (mode === 'setup') {
        await setup(username.trim(), password)
      } else {
        await login(username.trim(), password)
      }
      navigate('/', { replace: true })
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="relative flex min-h-screen items-center justify-center p-4">
      <button
        className="btn-ghost btn absolute end-4 top-4 !px-3"
        onClick={() => setLang(lang === 'fa' ? 'en' : 'fa')}
        title="Language / زبان"
      >
        <Languages className="h-4 w-4" />
        <span className="text-xs font-bold">{lang === 'fa' ? 'EN' : 'فا'}</span>
      </button>

      <div className="glass fade-in w-full max-w-md p-8">
        <div className="mb-8 flex flex-col items-center gap-3 text-center">
          <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-gradient-to-br from-blue-600 to-sky-500 shadow-glow">
            <ShieldCheck className="h-7 w-7 text-white" />
          </div>
          <h1 className="text-2xl font-extrabold tracking-tight">Amir Panel</h1>
          <p className="text-sm text-muted">{mode === 'setup' ? t('setupSubtitle') : t('loginSubtitle')}</p>
        </div>

        <form onSubmit={submit} className="space-y-4">
          <Field label={t('username')}>
            <Input
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              autoComplete="username"
              autoFocus
              required
              minLength={3}
              maxLength={64}
            />
          </Field>
          <Field label={t('password')}>
            <Input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete={mode === 'setup' ? 'new-password' : 'current-password'}
              required
              minLength={mode === 'setup' ? 8 : 1}
            />
          </Field>
          {mode === 'setup' && (
            <Field label={t('newPassword')}>
              <Input
                type="password"
                value={confirmPw}
                onChange={(e) => setConfirmPw(e.target.value)}
                autoComplete="new-password"
                required
                minLength={8}
              />
            </Field>
          )}

          {error && (
            <div className="rounded-xl border border-red-500/30 bg-red-500/10 px-3 py-2.5 text-sm text-red-300">
              {error}
            </div>
          )}

          <Button type="submit" variant="primary" className="w-full" disabled={busy}>
            {busy ? t('loading') : mode === 'setup' ? t('setupTitle') : t('login')}
          </Button>
        </form>

        <p className="mt-8 text-center text-xs font-bold text-muted" dir="rtl">
          {t('madeBy')}
        </p>
      </div>
    </div>
  )
}
