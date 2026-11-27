import React, { useCallback, useEffect, useState } from 'react'
import { RotateCw, Ban, Copy, QrCode } from 'lucide-react'
import { api } from '../api/client'
import type { SubscriptionRow } from '../api/types'
import { useI18n, fmtBytes, fmtDate } from '../i18n'
import { Badge, Button, Card, SectionTitle, useConfirm } from '../ui/kit'
import { DataTable, type Column } from '../ui/table'
import { useToast } from '../ui/toast'
import { QRModal } from '../ui/qr'

export default function Subscriptions() {
  const { t, lang } = useI18n()
  const toast = useToast()
  const confirm = useConfirm()
  const [subs, setSubs] = useState<SubscriptionRow[] | null>(null)
  const [qr, setQr] = useState<{ url: string; title: string } | null>(null)

  const load = useCallback(() => {
    api.get<SubscriptionRow[]>('/api/subscriptions').then(setSubs).catch((e) => toast.error(e.message))
  }, [toast])

  useEffect(() => {
    load()
  }, [load])

  const copy = async (url: string) => {
    try {
      await navigator.clipboard.writeText(url)
      toast.success(t('copied'))
    } catch {
      toast.error('clipboard unavailable')
    }
  }

  const rotate = (s: SubscriptionRow) =>
    confirm({
      title: t('rotate'), message: t('rotateConfirm'),
      onConfirm: async () => {
        await api.post(`/api/subscriptions/${s.id}/rotate`)
        load()
        toast.success(t('success'))
      },
    })

  const revoke = (s: SubscriptionRow) =>
    confirm({
      title: t('revoke'), message: t('revokeConfirm'), danger: true,
      onConfirm: async () => {
        await api.post(`/api/subscriptions/${s.id}/revoke`)
        load()
      },
    })

  const columns: Column<SubscriptionRow>[] = [
    {
      key: 'client', header: t('client'),
      render: (s) => (
        <div>
          <p className="font-bold">{s.client_name}</p>
          <p className="text-[11px] text-muted">{s.email}</p>
        </div>
      ),
    },
    {
      key: 'status', header: t('status'),
      render: (s) =>
        s.revoked ? (
          <Badge tone="expired">{t('revokedLabel')}</Badge>
        ) : !s.client_enabled ? (
          <Badge tone="disabled">{t('disabledLabel')}</Badge>
        ) : s.traffic_limit > 0 && s.used_up + s.used_down >= s.traffic_limit ? (
          <Badge tone="quota">{t('quotaReached')}</Badge>
        ) : (
          <Badge dot tone="active">{t('active')}</Badge>
        ),
    },
    {
      key: 'url', header: t('subUrl'),
      render: (s) => <span className="code !py-1 max-w-[18rem] truncate inline-block">{s.url}</span>,
    },
    {
      key: 'traffic', header: t('usedTraffic'),
      render: (s) => (
        <span className="text-xs text-muted">
          {fmtBytes(s.used_up + s.used_down)}{s.traffic_limit > 0 ? ` / ${fmtBytes(s.traffic_limit)}` : ''}
        </span>
      ),
    },
    { key: 'created', header: t('createdAt'), render: (s) => <span className="text-xs text-muted">{fmtDate(s.created_at, lang)}</span> },
    {
      key: 'actions', header: t('actions'), className: 'text-end',
      render: (s) => (
        <div className="flex justify-end gap-1.5" dir="ltr">
          <Button variant="ghost" className="!p-0 btn-icon" title={t('copy')} onClick={() => copy(s.url)}>
            <Copy className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('qrCode')} onClick={() => setQr({ url: s.url, title: s.client_name })}>
            <QrCode className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('rotate')} onClick={() => rotate(s)}>
            <RotateCw className="h-4 w-4" />
          </Button>
          <Button variant="danger" className="!p-0 btn-icon" title={t('revoke')} onClick={() => revoke(s)}>
            <Ban className="h-4 w-4" />
          </Button>
        </div>
      ),
    },
  ]

  return (
    <div className="space-y-5">
      <SectionTitle>{t('nav_subscriptions')}</SectionTitle>
      <p className="text-xs text-muted">{t('subHint')}</p>

      <Card className="!p-0">
        <DataTable
          columns={columns}
          rows={subs}
          loading={subs === null}
          empty={t('noSubs')}
        />
      </Card>

      <QRModal
        open={!!qr}
        onClose={() => setQr(null)}
        text={qr?.url ?? ''}
        title={`${t('subUrl')} — ${qr?.title ?? ''}`}
      />
    </div>
  )
}
