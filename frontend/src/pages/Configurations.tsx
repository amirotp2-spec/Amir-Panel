import React, { useEffect, useMemo, useState } from 'react'
import { api } from '../api/client'
import type { Client, ClientConfig } from '../api/types'
import { useI18n } from '../i18n'
import { Button, Card, CopyButton, Field, SectionTitle, Select, EmptyState } from '../ui/kit'
import { QRView } from '../ui/qr'

export default function Configurations() {
  const { t } = useI18n()
  const [clients, setClients] = useState<Client[]>([])
  const [clientId, setClientId] = useState(0)
  const [config, setConfig] = useState<ClientConfig | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api.get<Client[]>('/api/clients').then(setClients).catch(() => {})
  }, [])

  useEffect(() => {
    if (!clientId) {
      setConfig(null)
      return
    }
    setError('')
    api.get<ClientConfig>(`/api/clients/${clientId}/config`)
      .then(setConfig)
      .catch((e) => {
        setConfig(null)
        setError(e instanceof Error ? e.message : String(e))
      })
  }, [clientId])

  const sorted = useMemo(
    () => [...clients].sort((a, b) => a.name.localeCompare(b.name)),
    [clients],
  )

  return (
    <div className="space-y-5">
      <SectionTitle
        right={
          <Select value={clientId} onChange={(e) => setClientId(parseInt(e.target.value, 10))} className="!w-56">
            <option value={0}>{t('selectClient')}</option>
            {sorted.map((c) => (
              <option key={c.id} value={c.id}>{c.name} ({c.email})</option>
            ))}
          </Select>
        }
      >
        {t('nav_configurations')}
      </SectionTitle>

      <Card>
        {clients.length === 0 ? (
          <EmptyState title={t('noClients')} />
        ) : !clientId ? (
          <EmptyState title={t('selectClient')} />
        ) : error ? (
          <p className="rounded-xl border border-red-500/30 bg-red-500/10 px-3 py-2.5 text-sm text-red-300">{error}</p>
        ) : !config ? (
          <p className="text-sm text-muted">{t('loading')}</p>
        ) : (
          <div className="space-y-5">
            <p className="text-xs text-muted">{t('configHint')}</p>
            <div className="grid gap-3 rounded-xl border border-line bg-white/[0.02] p-4 text-sm sm:grid-cols-3">
              <div><p className="lbl">{t('node')}</p>{config.node}</div>
              <div><p className="lbl">{t('inbound')}</p>{config.inbound}</div>
              <div><p className="lbl">{t('protocol')}</p>{config.protocol.toUpperCase()}</div>
              <div><p className="lbl">{t('address')}</p><span className="code !py-0.5">{config.address}:{config.port}</span></div>
              <div><p className="lbl">{t('network')}</p>{config.network}</div>
              <div><p className="lbl">{t('security')}</p>{config.security}</div>
              <div className="sm:col-span-3"><p className="lbl">UUID</p><span className="code !py-0.5">{config.uuid}</span></div>
            </div>

            <Field label={t('uri')}>
              <div className="code p-3">{config.uri}</div>
            </Field>

            {config.vmess_json && (
              <Field label={t('vmessJson')}>
                <pre className="code max-h-44 overflow-auto whitespace-pre-wrap p-3">{config.vmess_json}</pre>
              </Field>
            )}

            <div className="flex flex-col items-center gap-5 sm:flex-row sm:items-start">
              <QRView text={config.uri} size={190} />
              <div className="flex flex-wrap gap-2">
                <CopyButton text={config.uri}>{t('copy')}</CopyButton>
                <Button
                  onClick={() => {
                    const blob = new Blob([config.uri], { type: 'text/plain' })
                    const a = document.createElement('a')
                    a.href = URL.createObjectURL(blob)
                    a.download = `${config.email}-${config.protocol}.txt`
                    a.click()
                  }}
                >
                  {t('download')}
                </Button>
              </div>
            </div>
          </div>
        )}
      </Card>
    </div>
  )
}
