import React, { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import {
  Server, Users, Wifi, WifiOff, Upload, Download, Activity, Clock, ShieldAlert, Cpu, MemoryStick,
} from 'lucide-react'
import { api } from '../api/client'
import type { Dashboard as DashboardData } from '../api/types'
import { useI18n, fmtBytes, fmtDate, fmtUptime, fmtRemaining } from '../i18n'
import { useNodeFilter } from '../ui/layout'
import { Badge, Card, EmptyState, SectionTitle, StatCard, Button, Spinner } from '../ui/kit'
import { TrafficArea } from '../ui/charts'

const statusTone: Record<string, string> = {
  active: 'active', expiring: 'warn', expired: 'expired', quota: 'quota', disabled: 'disabled',
  online: 'active', offline: 'expired', unknown: 'unknown',
}
const statusKey: Record<string, string> = {
  active: 'active', expiring: 'expiringSoon', expired: 'expired', quota: 'quotaReached', disabled: 'disabledLabel',
  online: 'online', offline: 'offline', unknown: 'unknown',
}

export default function Dashboard() {
  const { t, lang } = useI18n()
  const { selected } = useNodeFilter()
  const [data, setData] = useState<DashboardData | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let alive = true
    setLoading(true)
    api.get<DashboardData>(`/api/dashboard?node_id=${selected}`)
      .then((d) => alive && setData(d))
      .catch(() => {})
      .finally(() => alive && setLoading(false))
    return () => {
      alive = false
    }
  }, [selected])

  if (loading && !data) return <div className="flex justify-center py-20"><Spinner className="h-8 w-8" /></div>
  if (!data) return null

  const series = data.series ?? []
  const hasNodes = data.nodes_total > 0

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-6">
        <StatCard label={t('totalNodes')} value={data.nodes_total} tone="info"
          icon={<Server className="h-5 w-5" />}
          sub={hasNodes ? `${data.nodes_online} ${t('online')} · ${data.nodes_offline} ${t('offline')}` : undefined} />
        <StatCard label={t('onlineNodes')} value={data.nodes_online} tone="ok" icon={<Wifi className="h-5 w-5" />} />
        <StatCard label={t('offlineNodes')} value={data.nodes_offline} tone="err" icon={<WifiOff className="h-5 w-5" />} />
        <StatCard label={t('totalClients')} value={data.clients_total} tone="info" icon={<Users className="h-5 w-5" />} />
        <StatCard label={t('activeClients')} value={data.clients_active} tone="ok" icon={<Users className="h-5 w-5" />} />
        <StatCard label={t('expiredClients')} value={data.clients_expired} tone="warn" icon={<Clock className="h-5 w-5" />} />
        <StatCard label={t('uploadTraffic')} value={fmtBytes(data.total_up)} tone="ok" icon={<Upload className="h-5 w-5" />}
          sub={`${t('today')}: ${fmtBytes(data.today_up)}`} />
        <StatCard label={t('downloadTraffic')} value={fmtBytes(data.total_down)} tone="info" icon={<Download className="h-5 w-5" />}
          sub={`${t('today')}: ${fmtBytes(data.today_down)}`} />
        <StatCard label={t('totalTraffic')} value={fmtBytes(data.total_up + data.total_down)} tone="warn"
          icon={<Activity className="h-5 w-5" />} />
        <StatCard
          label={t('activeConnections')}
          value={data.conns_known ? data.active_connections : '—'}
          tone="info"
          icon={<Activity className="h-5 w-5" />}
          sub={data.conns_known ? undefined : t('connectionsUnavailable')}
        />
        <StatCard label={t('cpuUsage')} value={data.cpu_percent != null ? `${Math.round(data.cpu_percent)}%` : '—'}
          tone="info" icon={<Cpu className="h-5 w-5" />} />
        <StatCard label={t('ramUsage')} value={data.ram_percent != null ? `${Math.round(data.ram_percent)}%` : '—'}
          tone="info" icon={<MemoryStick className="h-5 w-5" />} />
      </div>

      <Card>
        <SectionTitle>{t('trafficChart14')}</SectionTitle>
        {series.length === 0 ? (
          <EmptyState title={t('noTraffic')} />
        ) : (
          <TrafficArea data={series} />
        )}
      </Card>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <SectionTitle right={<Link to="/nodes" className="text-xs font-bold text-sky-400">{t('view')} →</Link>}>
            {t('nodeHealth')}
          </SectionTitle>
          {!hasNodes ? (
            <EmptyState
              title={t('noNodesYet')}
              action={<Link to="/nodes"><Button variant="primary">{t('addNode')}</Button></Link>}
            />
          ) : (
            <div className="space-y-2.5">
              {(data.node_health ?? []).map((n) => (
                <div key={n.id} className="flex items-center justify-between gap-3 rounded-xl border border-line bg-white/[0.02] px-3.5 py-2.5">
                  <div className="min-w-0">
                    <p className="truncate text-sm font-bold">{n.name}</p>
                    <p className="truncate text-[11px] text-muted">{n.address}{n.xray_version ? ` · ${n.xray_version}` : ''}</p>
                  </div>
                  <div className="flex shrink-0 items-center gap-2">
                    {n.latency_ms != null && n.status === 'online' && (
                      <span className="text-[11px] text-muted">{n.latency_ms} ms</span>
                    )}
                    <Badge dot tone={n.status}>{statusKey[n.status] ? t(statusKey[n.status]) : n.status}</Badge>
                  </div>
                </div>
              ))}
            </div>
          )}
        </Card>

        <Card>
          <SectionTitle right={<Link to="/clients" className="text-xs font-bold text-sky-400">{t('view')} →</Link>}>
            {t('expirationOverview')}
          </SectionTitle>
          {(data.expiring_soon ?? []).length === 0 ? (
            <EmptyState title={t('noExpiring')} icon={<Clock className="h-7 w-7" />} />
          ) : (
            <div className="space-y-2.5">
              {(data.expiring_soon ?? []).map((c) => (
                <div key={c.id} className="flex items-center justify-between gap-3 rounded-xl border border-line bg-white/[0.02] px-3.5 py-2.5">
                  <div className="min-w-0">
                    <p className="truncate text-sm font-bold">{c.name}</p>
                    <p className="truncate text-[11px] text-muted">{c.email}</p>
                  </div>
                  <Badge tone={c.expires_at && new Date(c.expires_at).getTime() < Date.now() ? 'expired' : 'warn'}>
                    {fmtRemaining(c.expires_at, lang)}
                  </Badge>
                </div>
              ))}
            </div>
          )}
        </Card>
      </div>

      <Card>
        <SectionTitle>{t('recentActivity')}</SectionTitle>
        {(data.recent_activity ?? []).length === 0 ? (
          <EmptyState title={t('noActivity')} icon={<ShieldAlert className="h-7 w-7" />} />
        ) : (
          <div className="space-y-1.5">
            {(data.recent_activity ?? []).map((a) => (
              <div key={a.id} className="flex items-center justify-between gap-3 rounded-lg px-3 py-2 text-sm hover:bg-white/[0.03]">
                <div className="min-w-0">
                  <span className="font-semibold text-sky-300">{a.action}</span>
                  <span className="mx-2 text-muted">·</span>
                  <span className="truncate text-muted">{a.detail || a.target}</span>
                </div>
                <span className="shrink-0 text-[11px] text-muted">{fmtDate(a.ts, lang)}</span>
              </div>
            ))}
          </div>
        )}
      </Card>
    </div>
  )
}
