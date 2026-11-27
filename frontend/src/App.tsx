import React, { createContext, useContext, useEffect, useState } from 'react'
import { BrowserRouter, Routes, Route, Navigate, useNavigate } from 'react-router-dom'
import { api, setCsrf, setUnauthorizedHandler } from './api/client'
import type { Admin } from './api/types'
import { LangProvider } from './i18n'
import { ConfirmProvider } from './ui/kit'
import { ToastProvider } from './ui/toast'
import { AppLayout, NodeFilterProvider } from './ui/layout'

import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import Nodes from './pages/Nodes'
import Inbounds from './pages/Inbounds'
import Clients from './pages/Clients'
import Configurations from './pages/Configurations'
import Subscriptions from './pages/Subscriptions'
import Traffic from './pages/Traffic'
import Routing from './pages/Routing'
import Outbounds from './pages/Outbounds'
import QRGenerator from './pages/QRGenerator'
import Backups from './pages/Backups'
import Logs from './pages/Logs'
import SettingsPage from './pages/Settings'

interface AuthCtx {
  admin: Admin | null
  loading: boolean
  login: (username: string, password: string) => Promise<void>
  setup: (username: string, password: string) => Promise<void>
  refresh: () => Promise<void>
}
const AuthContext = createContext<AuthCtx>({
  admin: null, loading: true, login: async () => {}, setup: async () => {}, refresh: async () => {},
})
export function useAuth() {
  return useContext(AuthContext)
}

function AuthProvider({ children }: { children: React.ReactNode }) {
  const [admin, setAdmin] = useState<Admin | null>(null)
  const [loading, setLoading] = useState(true)

  const refresh = async () => {
    try {
      const me = await api.get<{ needs_setup: boolean; admin: Admin | null; csrf: string }>('/api/me')
      setAdmin(me.admin)
      setCsrf(me.csrf ?? '')
    } catch {
      setAdmin(null)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    refresh()
  }, [])

  const login = async (username: string, password: string) => {
    const res = await api.post<{ admin: Admin; csrf: string }>('/api/login', { username, password })
    setAdmin(res.admin)
    setCsrf(res.csrf)
  }

  const setup = async (username: string, password: string) => {
    const res = await api.post<{ admin: Admin; csrf: string }>('/api/setup', { username, password })
    setAdmin(res.admin)
    setCsrf(res.csrf)
  }

  return <AuthContext.Provider value={{ admin, loading, login, setup, refresh }}>{children}</AuthContext.Provider>
}

function AuthShell() {
  const { admin, loading } = useAuth()
  const navigate = useNavigate()

  useEffect(() => {
    setUnauthorizedHandler(() => {
      navigate('/login')
    })
  }, [navigate])

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="h-10 w-10 animate-spin rounded-full border-2 border-accent border-t-transparent" />
      </div>
    )
  }

  if (!admin) {
    return (
      <Routes>
        <Route path="/login" element={<Login mode="login" />} />
        <Route path="/setup" element={<Login mode="setup" />} />
        <Route path="*" element={<Navigate to="/login" replace />} />
      </Routes>
    )
  }

  return (
    <Routes>
      <Route element={<AppLayout admin={admin} />}>
        <Route path="/" element={<Dashboard />} />
        <Route path="/nodes" element={<Nodes />} />
        <Route path="/inbounds" element={<Inbounds />} />
        <Route path="/clients" element={<Clients />} />
        <Route path="/configurations" element={<Configurations />} />
        <Route path="/subscriptions" element={<Subscriptions />} />
        <Route path="/traffic" element={<Traffic />} />
        <Route path="/routing" element={<Routing />} />
        <Route path="/outbounds" element={<Outbounds />} />
        <Route path="/qr" element={<QRGenerator />} />
        <Route path="/backups" element={<Backups />} />
        <Route path="/logs" element={<Logs />} />
        <Route path="/settings" element={<SettingsPage />} />
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}

export default function App() {
  return (
    <LangProvider>
      <ToastProvider>
        <ConfirmProvider>
          <BrowserRouter>
            <AuthProvider>
              <NodeFilterProvider>
                <AuthShell />
              </NodeFilterProvider>
            </AuthProvider>
          </BrowserRouter>
        </ConfirmProvider>
      </ToastProvider>
    </LangProvider>
  )
}
