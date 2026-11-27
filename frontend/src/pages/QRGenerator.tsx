import React, { useEffect, useMemo, useState } from 'react'
import { api } from '../api/client'
import type { Client, ClientConfig, SubscriptionRow } from '../api/types'
import { useI18n } from '../i18n'
import { Card, EmptyState, Field, SectionTitle, Select } from '../ui/kit'
import { QRView } from '../ui/qr'
import { CopyButton } from '../ui/kit'

export default function QRGenerator() {
  const { t } = useI18n()
  const [clients, setClients] = useState<Client[]>([])
  const [subs, setSubs] = useState<SubscriptionRow[]>([])
  const [clientId, setClientId] = useState(0)
  const [subId, setSubId] = useState(0)
  const [config, setConfig] = useState<ClientConfig | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api.get<Client[]>('/api/clients').then(setClients).catch(() => {})
    api.get<SubscriptionRow[]>('/api/subscriptions').then(setSubs).catch(() => {})
  }, [])

  useEffect(() => {
    if (!clientId) {
      setConfig(null)
      return
    }
    setError('')
    api.get<ClientConfig>(`/api/clients/${clientId}/config`)
      .then(setConfig)
      .catch((e) => setError(e instanceof Error ? e.message : String(e)))
  }, [clientId])

  const activeSub = useMemo(() => subs.find((s) => s.id === subId), [subs, subId])

  return (
    <div className="space-y-5">
      <SectionTitle>{t('qrTitle')}</SectionTitle>
      <p className="text-xs text-muted">{t('configHint')}</p>

      <div className="grid gap-5 lg:grid-cols-2">
        <Card>
          <h3 className="mb-3 text-sm font-bold text-sky-300">{t('configQRLabel')}</h3>
          <Field label={t('selectClient')}>
            <Select value={clientId} onChange={(e) => setClientId(parseInt(e.target.value, 10))}>
              <option value={0}>{t('selectClient')}</option>
              {clients.map((c) => (
                <option key={c.id} value={c.id}>{c.name} ({c.email})</option>
              ))}
            </Select>
          </Field>
          {error && <p className="mt-3 rounded-xl border border-red-500/30 bg-red-500/10 px-3 py-2 text-sm text-red-300">{error}</p>}
          {clientId === 0 ? (
            <EmptyState title={t('noClientSelected')} />
          ) : config ? (
            <div className="mt-4 flex flex-col items-center gap-4">
              <QRView text={config.uri} size={210} />
              <div className="code max-w-full">{config.uri}</div>
              <CopyButton text={config.uri}>{t('copy')}</CopyButton>
            </div>
          ) : (
            <p className="mt-4 text-sm text-muted">{t('loading')}</p>
          )}
        </Card>

        <Card>
          <h3 className="mb-3 text-sm font-bold text-sky-300">{t('subscriptionQRLabel')}</h3>
          <Field label={t('selectSub')}>
            <Select value={subId} onChange={(e) => setSubId(parseInt(e.target.value, 10))}>
              <option value={0}>{t('selectSub')}</option>
              {subs.filter((s) => !s.revoked).map((s) => (
                <option key={s.id} value={s.id}>{s.client_name} ({s.email})</option>
              ))}
            </Select>
          </Field>
          {!activeSub ? (
            <EmptyState title={t('noSubs')} />
          ) : (
            <div className="mt-4 flex flex-col items-center gap-4">
              <QRView text={activeSub.url} size={210} />
              <div className="code max-w-full">{activeSub.url}</div>
              <CopyButton text={activeSub.url}>{t('copy')}</CopyButton>
            </div>
          )}
        </Card>
      </div>
    </div>
  )
}
