import React, { useCallback, useEffect, useState } from 'react'
import { api } from '../api/client'
import type { AuditLog } from '../api/types'
import { useI18n, fmtDate } from '../i18n'
import { Card, SectionTitle, Select, Badge, EmptyState } from '../ui/kit'
import { DataTable, type Column } from '../ui/table'

const eventTone: Record<string, string> = {
  'auth.login.success': 'active',
  'auth.login.failure': 'expired',
  'auth.logout': 'info',
  'auth.setup': 'info',
  'backup.create': 'info',
  'backup.restore': 'warn',
  'xray.restart': 'warn',
}

export default function Logs() {
  const { t, lang } = useI18n()
  const [logs, setLogs] = useState<AuditLog[] | null>(null)
  const [action, setAction] = useState('')
  const [xrayLog, setXrayLog] = useState<string[]>([])
  const [xrayAvail, setXrayAvail] = useState(false)

  const load = useCallback(() => {
    api.get<AuditLog[]>(`/api/logs?limit=300${action ? `&action=${encodeURIComponent(action)}` : ''}`)
      .then(setLogs)
      .catch(() => {})
    api.get<{ lines: string[]; available: boolean }>('/api/logs/xray')
      .then((r) => {
        setXrayLog(r.lines ?? [])
        setXrayAvail(r.available)
      })
      .catch(() => {})
  }, [action])

  useEffect(() => {
    load()
  }, [load])

  const actions = [
    '', 'auth.login.success', 'auth.login.failure', 'auth.setup', 'auth.logout',
    'node.create', 'node.update', 'node.delete', 'node.test',
    'inbound.create', 'inbound.update', 'inbound.delete', 'inbound.apply',
    'client.create', 'client.update', 'client.delete',
    'subscription.rotate', 'subscription.revoke',
    'backup.create', 'backup.restore', 'backup.delete',
    'settings.save', 'xray.restart', 'routing.save', 'outbound.save',
  ]

  const columns: Column<AuditLog>[] = [
    { key: 'time', header: t('time'), render: (l) => <span className="text-xs text-muted">{fmtDate(l.ts, lang)}</span> },
    {
      key: 'action', header: t('action'),
      render: (l) => <Badge tone={eventTone[l.action] ?? 'info'}>{l.action}</Badge>,
    },
    { key: 'target', header: t('target'), render: (l) => <span className="text-xs">{l.target}</span> },
    { key: 'detail', header: t('detail'), render: (l) => <span className="text-xs text-muted">{l.detail}</span> },
    { key: 'user', header: t('username'), render: (l) => <span className="text-xs">{l.username}</span> },
    { key: 'ip', header: t('ip'), render: (l) => <span className="text-xs text-muted" dir="ltr">{l.ip || '—'}</span> },
  ]

  return (
    <div className="space-y-5">
      <SectionTitle
        right={
          <Select value={action} onChange={(e) => setAction(e.target.value)} className="!w-56">
            {actions.map((a) => (
              <option key={a} value={a}>{a || t('filterAll')}</option>
            ))}
          </Select>
        }
      >
        {t('auditLogs')}
      </SectionTitle>

      <Card className="!p-0">
        <DataTable columns={columns} rows={logs} loading={logs === null} empty={t('noLogs')} />
      </Card>

      <SectionTitle>{t('xrayLogs')}</SectionTitle>
      <Card>
        {xrayLog.length === 0 ? (
          <EmptyState title={t('xrayLogHint')} />
        ) : (
          <pre className="max-h-80 overflow-auto rounded-xl bg-black/50 p-4 text-[11px] leading-5 text-emerald-300/90 direction-ltr" dir="ltr">
            {xrayLog.join('\n')}
          </pre>
        )}
      </Card>
    </div>
  )
}
