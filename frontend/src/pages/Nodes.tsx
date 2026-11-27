import React, { useCallback, useEffect, useState } from 'react'
import { Plus, Pencil, Trash2, Play, Pause, Activity, Download, RefreshCw, PlugZap } from 'lucide-react'
import { api } from '../api/client'
import type { Node } from '../api/types'
import { useI18n, fmtDate, fmtUptime, fmtBytes } from '../i18n'
import { Badge, Button, Card, Field, Input, Modal, Switch, SectionTitle } from '../ui/kit'
import { DataTable, type Column } from '../ui/table'
import { useToast } from '../ui/toast'
import { useConfirm } from '../ui/kit'
import { useNodeFilter } from '../ui/layout'

const emptyForm = {
  id: 0,
  name: '',
  address: '',
  public_addr: '',
  api_port: 0,
  api_secure: false,
  enabled: true,
}

export default function Nodes() {
  const { t, lang } = useI18n()
  const toast = useToast()
  const confirm = useConfirm()
  const { selected } = useNodeFilter()
  const [nodes, setNodes] = useState<Node[] | null>(null)
  const [modal, setModal] = useState(false)
  const [form, setForm] = useState(emptyForm)
  const [busy, setBusy] = useState(false)
  const [testResult, setTestResult] = useState<string>('')

  const load = useCallback(() => {
    api.get<Node[]>('/api/nodes').then(setNodes).catch((e) => toast.error(e.message))
  }, [toast])

  useEffect(() => {
    load()
  }, [load])

  const openNew = () => {
    setForm(emptyForm)
    setTestResult('')
    setModal(true)
  }
  const openEdit = (n: Node) => {
    setForm({
      id: n.id, name: n.name, address: n.address, public_addr: n.public_addr,
      api_port: n.api_port, api_secure: n.api_secure, enabled: n.enabled,
    })
    setTestResult('')
    setModal(true)
  }

  const save = async () => {
    setBusy(true)
    try {
      if (form.id) {
        await api.put(`/api/nodes/${form.id}`, form)
      } else {
        await api.post('/api/nodes', form)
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

  const del = (n: Node) =>
    confirm({
      title: t('delete'),
      message: t('deleteNodeConfirm'),
      danger: true,
      onConfirm: async () => {
        await api.del(`/api/nodes/${n.id}`)
        load()
      },
    })

  const toggle = async (n: Node) => {
    await api.post(`/api/nodes/${n.id}/${n.enabled ? 'disable' : 'enable'}`)
    load()
  }

  const test = async (n: Node) => {
    try {
      const res = await api.post<{ ok: boolean; latency_ms?: number; error?: string }>(`/api/nodes/${n.id}/test`)
      if (res.ok) {
        toast.success(`${t('latency')}: ${res.latency_ms} ms`)
      } else {
        toast.error(`${t('connTestFailed')}: ${res.error}`)
      }
      load()
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  const refreshInfo = async (n: Node) => {
    try {
      const res = await api.post<{ ok: boolean; error?: string }>(`/api/nodes/${n.id}/refresh`)
      if (!res.ok && res.error) toast.error(res.error)
      load()
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  const applyConfig = (n: Node) =>
    confirm({
      title: t('applyConfig'),
      message: t('applyConfirm'),
      onConfirm: async () => {
        try {
          await api.post(`/api/nodes/${n.id}/apply`)
          toast.success(t('success'))
          load()
        } catch (e) {
          toast.error(e instanceof Error ? e.message : String(e))
        }
      },
    })

  const statusTone = (s: string) => ({ online: 'active', offline: 'expired', unknown: 'unknown', disabled: 'disabled' }[s] ?? 'unknown')
  const statusLabel = (s: string) => t(({ online: 'online', offline: 'offline', unknown: 'unknown', disabled: 'disabledStatus' } as Record<string, string>)[s] ?? s)

  const columns: Column<Node>[] = [
    {
      key: 'name', header: t('name'),
      render: (n) => (
        <div>
          <p className="font-bold">{n.name}</p>
          <p className="text-[11px] text-muted">
            {n.address}{n.public_addr ? ` → ${n.public_addr}` : ''} {n.is_local && <Badge tone="info">local</Badge>}
          </p>
        </div>
      ),
    },
    {
      key: 'status', header: t('status'),
      render: (n) => <Badge dot tone={statusTone(n.status)}>{statusLabel(n.status)}</Badge>,
    },
    {
      key: 'latency', header: t('latency'),
      render: (n) => (n.latency_ms != null && n.status === 'online' ? `${n.latency_ms} ms` : '—'),
    },
    {
      key: 'metrics', header: `${t('cpu')} / ${t('ram')}`,
      render: (n) => (
        <span className="text-xs text-muted">
          {n.cpu_percent != null ? `${Math.round(n.cpu_percent)}%` : '—'} /{' '}
          {n.ram_percent != null ? `${Math.round(n.ram_percent)}%` : '—'}
        </span>
      ),
    },
    {
      key: 'uptime', header: t('uptime'),
      render: (n) => <span className="text-xs text-muted">{fmtUptime(n.uptime_seconds)}</span>,
    },
    {
      key: 'xray', header: t('xrayVersion'),
      render: (n) => <span className="text-xs text-muted">{n.xray_version || '—'}</span>,
    },
    {
      key: 'last_check', header: t('lastCheck'),
      render: (n) => <span className="text-xs text-muted">{fmtDate(n.last_check, lang)}</span>,
    },
    {
      key: 'actions', header: t('actions'), className: 'text-end',
      render: (n) => (
        <div className="flex justify-end gap-1.5" dir="ltr">
          <Button variant="ghost" className="!p-0 btn-icon" title={t('testConnection')} onClick={() => test(n)}>
            <PlugZap className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('refreshInfo')} onClick={() => refreshInfo(n)}>
            <RefreshCw className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('applyConfig')} onClick={() => applyConfig(n)}>
            <Activity className="h-4 w-4" />
          </Button>
          <Button
            variant="ghost" className="!p-0 btn-icon" title={t('downloadConfig')}
            onClick={() => api.download(`/api/nodes/${n.id}/config.json`, `config-node-${n.id}.json`).catch((e) => toast.error(e.message))}
          >
            <Download className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={n.enabled ? t('disable') : t('enable')} onClick={() => toggle(n)}>
            {n.enabled ? <Pause className="h-4 w-4" /> : <Play className="h-4 w-4" />}
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('edit')} onClick={() => openEdit(n)}>
            <Pencil className="h-4 w-4" />
          </Button>
          <Button variant="danger" className="!p-0 btn-icon" title={t('delete')} onClick={() => del(n)}>
            <Trash2 className="h-4 w-4" />
          </Button>
        </div>
      ),
    },
  ]

  const filtered = nodes === null ? null : selected > 0 ? nodes.filter((n) => n.id === selected) : nodes

  return (
    <div className="space-y-5">
      <SectionTitle
        right={<Button variant="primary" onClick={openNew}><Plus className="h-4 w-4" />{t('addNode')}</Button>}
      >
        {t('nav_nodes')}
      </SectionTitle>

      <Card className="!p-0">
        <DataTable
          columns={columns}
          rows={filtered}
          loading={nodes === null}
          empty={t('noNodes')}
          emptyAction={<Button variant="primary" onClick={openNew}><Plus className="h-4 w-4" />{t('addNode')}</Button>}
        />
      </Card>

      <Modal open={modal} onClose={() => setModal(false)} title={form.id ? t('editNode') : t('addNode')}>
        <div className="space-y-4">
          <Field label={t('nodeName')}>
            <Input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          </Field>
          <Field label={t('nodeAddress')}>
            <Input value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} dir="ltr" />
          </Field>
          <Field label={t('publicAddress')} hint={t('publicAddrHint')}>
            <Input value={form.public_addr} onChange={(e) => setForm({ ...form, public_addr: e.target.value })} dir="ltr" />
          </Field>
          <Field label={t('apiPort')} hint={t('apiPortHint')}>
            <Input
              type="number" min={0} max={65535} value={form.api_port}
              onChange={(e) => setForm({ ...form, api_port: parseInt(e.target.value, 10) || 0 })}
              dir="ltr"
            />
          </Field>
          <div className="flex items-center justify-between rounded-xl border border-line bg-white/[0.03] px-3.5 py-3">
            <Switch checked={form.api_secure} onChange={(v) => setForm({ ...form, api_secure: v })} label={t('apiSecure')} />
            <Switch checked={form.enabled} onChange={(v) => setForm({ ...form, enabled: v })} label={t('enabled')} />
          </div>
          {testResult && <p className="text-xs text-muted">{testResult}</p>}
          <div className="flex justify-end gap-2 pt-2">
            <Button onClick={() => setModal(false)}>{t('cancel')}</Button>
            <Button variant="primary" onClick={save} disabled={busy}>{busy ? t('loading') : t('save')}</Button>
          </div>
        </div>
      </Modal>
    </div>
  )
}
