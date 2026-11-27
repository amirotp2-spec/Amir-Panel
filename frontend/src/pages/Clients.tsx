import React, { useCallback, useEffect, useMemo, useState } from 'react'
import { Plus, Pencil, Trash2, Play, Pause, RotateCcw, CalendarPlus, FileCode2, QrCode, Copy } from 'lucide-react'
import { api } from '../api/client'
import type { Client, Inbound, Node, ClientConfig } from '../api/types'
import { useI18n, fmtBytes, fmtDate, fmtRemaining } from '../i18n'
import { Badge, Button, Card, Field, Input, Modal, Select, Switch, SectionTitle, Textarea, UsageBar, CopyButton } from '../ui/kit'
import { DataTable, type Column } from '../ui/table'
import { useToast } from '../ui/toast'
import { useConfirm } from '../ui/kit'
import { useNodeFilter } from '../ui/layout'
import { QRView } from '../ui/qr'

const emptyForm = {
  id: 0, inbound_id: 0, name: '', email: '', uuid: '', flow: '',
  traffic_limit: 0, expires_at: '', enabled: true, notes: '',
}

const statusMeta: Record<string, { tone: string; key: string }> = {
  active: { tone: 'active', key: 'active' },
  expiring: { tone: 'warn', key: 'expiringSoon' },
  expired: { tone: 'expired', key: 'expired' },
  quota: { tone: 'quota', key: 'quotaReached' },
  disabled: { tone: 'disabled', key: 'disabledLabel' },
}

export default function Clients() {
  const { t, lang } = useI18n()
  const toast = useToast()
  const confirm = useConfirm()
  const { selected } = useNodeFilter()
  const [clients, setClients] = useState<Client[] | null>(null)
  const [inbounds, setInbounds] = useState<Inbound[]>([])
  const [nodes, setNodes] = useState<Node[]>([])
  const [search, setSearch] = useState('')
  const [modal, setModal] = useState(false)
  const [form, setForm] = useState(emptyForm)
  const [busy, setBusy] = useState(false)
  const [config, setConfig] = useState<ClientConfig | null>(null)

  const loadInbounds = useCallback(() => {
    api.get<Inbound[]>(`/api/inbounds${selected ? `?node_id=${selected}` : ''}`).then(setInbounds).catch(() => {})
    api.get<Node[]>('/api/nodes').then(setNodes).catch(() => {})
  }, [selected])

  const load = useCallback(() => {
    const params = new URLSearchParams()
    if (selected) params.set('node_id', String(selected))
    if (search) params.set('search', search)
    api.get<Client[]>(`/api/clients?${params}`).then(setClients).catch((e) => toast.error(e.message))
  }, [selected, search, toast])

  useEffect(() => { loadInbounds() }, [loadInbounds])
  useEffect(() => { load() }, [load])

  const inboundById = useMemo(() => {
    const m = new Map<number, Inbound>()
    inbounds.forEach((i) => m.set(i.id, i))
    return m
  }, [inbounds])
  const nodeById = useMemo(() => {
    const m = new Map<number, Node>()
    nodes.forEach((n) => m.set(n.id, n))
    return m
  }, [nodes])

  const openNew = () => {
    setForm({ ...emptyForm, inbound_id: inbounds[0]?.id ?? 0 })
    setModal(true)
  }
  const openEdit = (c: Client) => {
    setForm({
      ...emptyForm, ...c,
      expires_at: c.expires_at ? new Date(c.expires_at).toISOString().slice(0, 10) : '',
    })
    setModal(true)
  }

  const save = async () => {
    setBusy(true)
    try {
      const payload = {
        ...form,
        expires_at: form.expires_at ? new Date(form.expires_at + 'T00:00:00Z').toISOString() : null,
      }
      if (form.id) {
        await api.put(`/api/clients/${form.id}`, payload)
      } else {
        await api.post('/api/clients', payload)
      }
      setModal(false)
      load()
      toast.success(t('success'))
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const genUuid = () => {
    const u = 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
      const r = (Math.random() * 16) | 0
      return (c === 'x' ? r : (r & 0x3) | 0x8).toString(16)
    })
    setForm({ ...form, uuid: u })
  }

  const del = (c: Client) =>
    confirm({
      title: t('delete'), message: t('deleteClientConfirm'), danger: true,
      onConfirm: async () => { await api.del(`/api/clients/${c.id}`); load() },
    })

  const toggle = async (c: Client) => {
    await api.post(`/api/clients/${c.id}/${c.enabled ? 'disable' : 'enable'}`)
    load()
  }

  const resetTraffic = (c: Client) =>
    confirm({
      title: t('resetTraffic'), message: t('resetTrafficConfirm'), danger: true,
      onConfirm: async () => { await api.post(`/api/clients/${c.id}/reset-traffic`); load() },
    })

  const extend = (c: Client) => {
    const days = window.prompt(t('extendDays'), '30')
    const n = parseInt(days ?? '', 10)
    if (!n || n <= 0) return
    api.post(`/api/clients/${c.id}/extend`, { days: n }).then(load).catch((e) => toast.error(e.message))
  }

  const showConfig = async (c: Client) => {
    try {
      const res = await api.get<ClientConfig>(`/api/clients/${c.id}/config`)
      setConfig(res)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  const copySub = async (c: Client) => {
    try {
      const res = await api.get<{ url: string }>(`/api/clients/${c.id}/subscription`)
      await navigator.clipboard.writeText(res.url)
      toast.success(t('copied'))
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  const columns: Column<Client>[] = [
    {
      key: 'name', header: t('name'),
      render: (c) => (
        <div>
          <p className="font-bold">{c.name}</p>
          <p className="text-[11px] text-muted">{c.email}</p>
        </div>
      ),
    },
    {
      key: 'inbound', header: t('inbound'),
      render: (c) => {
        const inb = inboundById.get(c.inbound_id)
        if (!inb) return '—'
        const n = nodeById.get(inb.node_id)
        return (
          <div>
            <p className="text-xs font-semibold">{inb.name}</p>
            <p className="text-[11px] text-muted">{n?.name ?? ''} · {inb.protocol.toUpperCase()}</p>
          </div>
        )
      },
    },
    {
      key: 'usage', header: t('usedTraffic'),
      render: (c) => (
        <div className="min-w-[9rem]">
          <div className="flex items-center gap-3">
            <span className="text-xs font-semibold">{fmtBytes(c.used_up + c.used_down)}</span>
            <UsageBar used={c.used_up + c.used_down} limit={c.traffic_limit} />
          </div>
          <p className="mt-0.5 text-[10px] text-muted" dir="ltr">
            ↑{fmtBytes(c.used_up)} ↓{fmtBytes(c.used_down)}
            {c.traffic_limit > 0 && ` / ${fmtBytes(c.traffic_limit)}`}
          </p>
        </div>
      ),
    },
    {
      key: 'expiry', header: t('expiresAt'),
      render: (c) => (
        <div>
          <p className="text-xs">{c.expires_at ? fmtDate(c.expires_at, lang) : t('unlimited')}</p>
          <p className="text-[10px] text-muted">{fmtRemaining(c.expires_at, lang)}</p>
        </div>
      ),
    },
    {
      key: 'status', header: t('status'),
      render: (c) => {
        const meta = statusMeta[clientStatus(c)]
        return <Badge dot tone={meta.tone}>{t(meta.key)}</Badge>
      },
    },
    {
      key: 'actions', header: t('actions'), className: 'text-end',
      render: (c) => (
        <div className="flex justify-end gap-1.5" dir="ltr">
          <Button variant="ghost" className="!p-0 btn-icon" title={t('nav_configurations')} onClick={() => showConfig(c)}>
            <FileCode2 className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('subUrl')} onClick={() => copySub(c)}>
            <Copy className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('resetTraffic')} onClick={() => resetTraffic(c)}>
            <RotateCcw className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('extend')} onClick={() => extend(c)}>
            <CalendarPlus className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={c.enabled ? t('disable') : t('enable')} onClick={() => toggle(c)}>
            {c.enabled ? <Pause className="h-4 w-4" /> : <Play className="h-4 w-4" />}
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('edit')} onClick={() => openEdit(c)}>
            <Pencil className="h-4 w-4" />
          </Button>
          <Button variant="danger" className="!p-0 btn-icon" title={t('delete')} onClick={() => del(c)}>
            <Trash2 className="h-4 w-4" />
          </Button>
        </div>
      ),
    },
  ]

  return (
    <div className="space-y-5">
      <SectionTitle
        right={
          <div className="flex items-center gap-2">
            <Input
              placeholder={t('search')} value={search} onChange={(e) => setSearch(e.target.value)}
              className="!w-44" dir="ltr"
            />
            <Button variant="primary" onClick={openNew} disabled={inbounds.length === 0}>
              <Plus className="h-4 w-4" />{t('addClient')}
            </Button>
          </div>
        }
      >
        {t('nav_clients')}
      </SectionTitle>

      <Card className="!p-0">
        <DataTable
          columns={columns}
          rows={clients}
          loading={clients === null}
          empty={inbounds.length === 0 ? t('noInbounds') : t('noClients')}
          emptyAction={
            inbounds.length > 0 && (
              <Button variant="primary" onClick={openNew}><Plus className="h-4 w-4" />{t('addClient')}</Button>
            )
          }
        />
      </Card>

      <Modal open={modal} onClose={() => setModal(false)} title={form.id ? t('editClient') : t('addClient')} wide>
        <div className="space-y-4">
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label={t('clientName')}>
              <Input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
            </Field>
            <Field label={t('selectInbound')}>
              <Select
                value={form.inbound_id || (inbounds[0]?.id ?? 0)}
                onChange={(e) => setForm({ ...form, inbound_id: parseInt(e.target.value, 10) })}
                disabled={!!form.id}
              >
                {inbounds.map((i) => (
                  <option key={i.id} value={i.id}>{i.name} ({i.protocol}:{i.port})</option>
                ))}
              </Select>
            </Field>
            <Field label={t('email')} hint={t('emailHint')}>
              <Input value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} dir="ltr" />
            </Field>
            <Field label={t('uuid')}>
              <div className="flex gap-2">
                <Input value={form.uuid} onChange={(e) => setForm({ ...form, uuid: e.target.value })} dir="ltr" />
                <Button onClick={genUuid} title={t('generateUuid')}>⟳</Button>
              </div>
            </Field>
            <Field label={t('trafficLimit')} hint="bytes — 0 = ∞">
              <Input
                type="number" min={0} value={form.traffic_limit}
                onChange={(e) => setForm({ ...form, traffic_limit: parseInt(e.target.value, 10) || 0 })}
                dir="ltr"
              />
            </Field>
            <Field label={t('expiresAt')} hint={t('expiresHint')}>
              <Input type="date" value={form.expires_at} onChange={(e) => setForm({ ...form, expires_at: e.target.value })} dir="ltr" />
            </Field>
          </div>
          <Field label={t('notes')}>
            <Textarea rows={2} value={form.notes} onChange={(e) => setForm({ ...form, notes: e.target.value })} />
          </Field>
          <Switch checked={form.enabled} onChange={(v) => setForm({ ...form, enabled: v })} label={t('enabled')} />
          <div className="flex justify-end gap-2 pt-2">
            <Button onClick={() => setModal(false)}>{t('cancel')}</Button>
            <Button variant="primary" onClick={save} disabled={busy}>{busy ? t('loading') : t('save')}</Button>
          </div>
        </div>
      </Modal>

      {/* real generated configuration */}
      <Modal open={!!config} onClose={() => setConfig(null)} title={t('configFor')} wide>
        {config && (
          <div className="space-y-4">
            <div className="grid gap-3 rounded-xl border border-line bg-white/[0.02] p-4 text-sm sm:grid-cols-3">
              <div><p className="lbl">{t('node')}</p>{config.node}</div>
              <div><p className="lbl">{t('inbound')}</p>{config.inbound}</div>
              <div><p className="lbl">{t('protocol')}</p>{config.protocol.toUpperCase()}</div>
              <div><p className="lbl">{t('address')}</p><span className="code !py-0.5">{config.address}:{config.port}</span></div>
              <div><p className="lbl">{t('network')}</p>{config.network}</div>
              <div><p className="lbl">{t('security')}</p>{config.security}</div>
            </div>
            <Field label={t('uri')}>
              <div className="code p-3">{config.uri}</div>
            </Field>
            {config.vmess_json && (
              <Field label={t('vmessJson')}>
                <pre className="code max-h-40 overflow-auto whitespace-pre-wrap p-3">{config.vmess_json}</pre>
              </Field>
            )}
            <div className="flex flex-col items-center gap-4 sm:flex-row sm:items-start">
              <QRView text={config.uri} size={180} />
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
      </Modal>
    </div>
  )
}

// local client status calculation matching the backend rules
export function clientStatus(c: Client): string {
  if (!c.enabled) return 'disabled'
  if (c.expires_at && new Date(c.expires_at).getTime() < Date.now()) return 'expired'
  if (c.traffic_limit > 0 && c.used_up + c.used_down >= c.traffic_limit) return 'quota'
  if (c.expires_at && new Date(c.expires_at).getTime() - Date.now() < 7 * 86400000) return 'expiring'
  return 'active'
}
