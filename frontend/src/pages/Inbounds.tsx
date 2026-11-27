import React, { useCallback, useEffect, useMemo, useState } from 'react'
import { Plus, Pencil, Trash2, Copy, Play, Pause, ShieldCheck, Activity, FileJson } from 'lucide-react'
import { api } from '../api/client'
import type { Inbound, Node } from '../api/types'
import { useI18n } from '../i18n'
import { Badge, Button, Card, Field, Input, Modal, Select, Switch, SectionTitle, Textarea } from '../ui/kit'
import { DataTable, type Column } from '../ui/table'
import { useToast } from '../ui/toast'
import { useConfirm } from '../ui/kit'
import { useNodeFilter } from '../ui/layout'

const emptyForm = {
  id: 0, node_id: 0, name: '', tag: '', protocol: 'vless', listen: '0.0.0.0', port: 443,
  network: 'tcp', security: 'none', sni: '', host_header: '', path: '', service_name: '',
  flow: '', cert_file: '', key_file: '', reality_dest: 'www.microsoft.com:443',
  reality_private: '', reality_short: '', sniffing: true, enabled: true,
  settings_json: '{}', stream_json: '{}',
}

export default function Inbounds() {
  const { t, lang } = useI18n()
  const toast = useToast()
  const confirm = useConfirm()
  const { selected, setSelected } = useNodeFilter()
  const [nodes, setNodes] = useState<Node[]>([])
  const [inbounds, setInbounds] = useState<Inbound[] | null>(null)
  const [modal, setModal] = useState(false)
  const [form, setForm] = useState(emptyForm)
  const [busy, setBusy] = useState(false)
  const [validateResult, setValidateResult] = useState<{ structural: string[]; binary?: boolean; binary_message?: string; render?: string[] } | null>(null)

  useEffect(() => {
    api.get<Node[]>('/api/nodes').then((ns) => {
      setNodes(ns.filter((n) => n.enabled))
      if (ns.length > 0 && selected === 0) setSelected(ns.find((n) => n.is_local)?.id ?? ns[0].id)
    }).catch((e) => toast.error(e.message))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const load = useCallback(() => {
    if (selected === 0) {
      setInbounds([])
      return
    }
    api.get<Inbound[]>(`/api/inbounds?node_id=${selected}`).then(setInbounds).catch((e) => toast.error(e.message))
  }, [selected, toast])

  useEffect(() => {
    load()
  }, [load])

  const openNew = () => {
    setForm({ ...emptyForm, node_id: selected })
    setValidateResult(null)
    setModal(true)
  }
  const openEdit = (i: Inbound) => {
    setForm({ ...emptyForm, ...i, settings_json: i.settings_json || '{}', stream_json: i.stream_json || '{}' })
    setValidateResult(null)
    setModal(true)
  }

  const save = async () => {
    setBusy(true)
    try {
      if (form.id) {
        await api.put(`/api/inbounds/${form.id}`, form)
      } else {
        await api.post('/api/inbounds', form)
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

  const del = (i: Inbound) =>
    confirm({
      title: t('delete'), message: t('deleteInboundConfirm'), danger: true,
      onConfirm: async () => { await api.del(`/api/inbounds/${i.id}`); load() },
    })

  const duplicate = async (i: Inbound) => {
    try {
      await api.post(`/api/inbounds/${i.id}/duplicate`)
      load()
      toast.success(t('success'))
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  const toggle = async (i: Inbound) => {
    await api.post(`/api/inbounds/${i.id}/${i.enabled ? 'disable' : 'enable'}`)
    load()
  }

  const validate = async (i: Inbound) => {
    try {
      const res = await api.post<{ structural: string[]; binary?: boolean; binary_message?: string; render?: string[] }>(
        `/api/inbounds/${i.id}/validate`,
      )
      setValidateResult(res)
      setModal(true)
      setForm({ ...emptyForm, ...i })
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  const applyAll = (i: Inbound) =>
    confirm({
      title: t('applyConfig'), message: t('applyConfirm'),
      onConfirm: async () => {
        try {
          await api.post(`/api/inbounds/${i.id}/apply`)
          toast.success(t('success'))
          load()
        } catch (e) {
          toast.error(e instanceof Error ? e.message : String(e))
        }
      },
    })

  const genKeypair = async () => {
    try {
      const res = await api.post<{ public_key: string; private_key: string }>(
        `/api/inbounds/${form.id || 0}/reality-keypair`,
      )
      setForm({ ...form, reality_private: res.private_key })
      toast.success(`${t('generateKeypair')}: ${res.public_key.slice(0, 12)}…`)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  const columns: Column<Inbound>[] = [
    {
      key: 'name', header: t('name'),
      render: (i) => (
        <div>
          <p className="font-bold">{i.name}</p>
          <p className="text-[11px] text-muted">{i.tag}</p>
        </div>
      ),
    },
    { key: 'protocol', header: t('protocol'), render: (i) => <Badge tone="info">{i.protocol.toUpperCase()}</Badge> },
    {
      key: 'endpoint', header: `${t('address')}:${t('port')}`,
      render: (i) => <span className="code !py-1">{i.listen}:{i.port}</span>,
    },
    {
      key: 'net', header: `${t('network')} / ${t('security')}`,
      render: (i) => (
        <div className="flex flex-wrap gap-1">
          <Badge tone="info">{i.network}</Badge>
          <Badge tone={i.security === 'none' ? 'unknown' : 'active'}>{i.security}</Badge>
        </div>
      ),
    },
    {
      key: 'enabled', header: t('status'),
      render: (i) => <Badge dot tone={i.enabled ? 'active' : 'disabled'}>{i.enabled ? t('enabled') : t('disabled')}</Badge>,
    },
    {
      key: 'actions', header: t('actions'), className: 'text-end',
      render: (i) => (
        <div className="flex justify-end gap-1.5" dir="ltr">
          <Button variant="ghost" className="!p-0 btn-icon" title={t('validate')} onClick={() => validate(i)}>
            <ShieldCheck className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('apply')} onClick={() => applyAll(i)}>
            <Activity className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('duplicate')} onClick={() => duplicate(i)}>
            <Copy className="h-4 w-4" />
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={i.enabled ? t('disable') : t('enable')} onClick={() => toggle(i)}>
            {i.enabled ? <Pause className="h-4 w-4" /> : <Play className="h-4 w-4" />}
          </Button>
          <Button variant="ghost" className="!p-0 btn-icon" title={t('edit')} onClick={() => openEdit(i)}>
            <Pencil className="h-4 w-4" />
          </Button>
          <Button variant="danger" className="!p-0 btn-icon" title={t('delete')} onClick={() => del(i)}>
            <Trash2 className="h-4 w-4" />
          </Button>
        </div>
      ),
    },
  ]

  const nodeOptions = useMemo(
    () => nodes.map((n) => (
      <option key={n.id} value={n.id}>{n.name}{n.is_local ? ' (local)' : ''}</option>
    )),
    [nodes],
  )

  return (
    <div className="space-y-5">
      <SectionTitle
        right={
          <div className="flex items-center gap-2">
            <Select value={selected} onChange={(e) => setSelected(parseInt(e.target.value, 10))} className="!w-auto">
              {nodeOptions}
            </Select>
            <Button variant="primary" onClick={openNew} disabled={nodes.length === 0}>
              <Plus className="h-4 w-4" />{t('addInbound')}
            </Button>
          </div>
        }
      >
        {t('nav_inbounds')}
      </SectionTitle>

      <Card className="!p-0">
        <DataTable
          columns={columns}
          rows={inbounds}
          loading={inbounds === null}
          empty={t('noInbounds')}
          emptyAction={
            nodes.length > 0 && (
              <Button variant="primary" onClick={openNew}><Plus className="h-4 w-4" />{t('addInbound')}</Button>
            )
          }
        />
      </Card>

      <Modal open={modal} onClose={() => setModal(false)} title={form.id ? t('editInbound') : t('addInbound')} wide>
        <div className="space-y-4">
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label={t('inboundName')}>
              <Input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
            </Field>
            <Field label={t('tag')}>
              <Input value={form.tag} onChange={(e) => setForm({ ...form, tag: e.target.value })} dir="ltr" />
            </Field>
            <Field label={t('protocol')}>
              <Select value={form.protocol} onChange={(e) => setForm({ ...form, protocol: e.target.value })}>
                <option value="vless">VLESS</option>
                <option value="vmess">VMess</option>
                <option value="trojan">Trojan</option>
              </Select>
            </Field>
            <Field label={t('port')}>
              <Input
                type="number" min={1} max={65535} value={form.port}
                onChange={(e) => setForm({ ...form, port: parseInt(e.target.value, 10) || 0 })}
                dir="ltr"
              />
            </Field>
            <Field label={t('listen')}>
              <Input value={form.listen} onChange={(e) => setForm({ ...form, listen: e.target.value })} dir="ltr" />
            </Field>
            <Field label={t('network')}>
              <Select value={form.network} onChange={(e) => setForm({ ...form, network: e.target.value })}>
                <option value="tcp">TCP</option>
                <option value="ws">WebSocket</option>
                <option value="grpc">gRPC</option>
                <option value="http">HTTP/2</option>
                <option value="kcp">mKCP</option>
                <option value="httpupgrade">HTTPUpgrade</option>
              </Select>
            </Field>
            <Field label={t('security')}>
              <Select value={form.security} onChange={(e) => setForm({ ...form, security: e.target.value })}>
                <option value="none">none</option>
                <option value="tls">TLS</option>
                <option value="reality">Reality</option>
              </Select>
            </Field>
            <Field label={t('flow')} hint={t('protocol')}>
              <Select value={form.flow} onChange={(e) => setForm({ ...form, flow: e.target.value })}>
                <option value="">—</option>
                <option value="xtls-rprx-vision">xtls-rprx-vision</option>
              </Select>
            </Field>
          </div>

          {form.network === 'ws' || form.network === 'http' || form.network === 'httpupgrade' ? (
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label={t('path')}>
                <Input value={form.path} onChange={(e) => setForm({ ...form, path: e.target.value })} dir="ltr" />
              </Field>
              <Field label={t('hostHeader')}>
                <Input value={form.host_header} onChange={(e) => setForm({ ...form, host_header: e.target.value })} dir="ltr" />
              </Field>
            </div>
          ) : null}

          {form.network === 'grpc' && (
            <Field label={t('serviceName')}>
              <Input value={form.service_name} onChange={(e) => setForm({ ...form, service_name: e.target.value })} dir="ltr" />
            </Field>
          )}

          {form.security === 'tls' && (
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label={t('sni')}>
                <Input value={form.sni} onChange={(e) => setForm({ ...form, sni: e.target.value })} dir="ltr" />
              </Field>
              <Field label={t('certFile')}>
                <Input value={form.cert_file} onChange={(e) => setForm({ ...form, cert_file: e.target.value })} dir="ltr" />
              </Field>
              <Field label={t('keyFile')}>
                <Input value={form.key_file} onChange={(e) => setForm({ ...form, key_file: e.target.value })} dir="ltr" />
              </Field>
            </div>
          )}

          {form.security === 'reality' && (
            <div className="grid gap-4 rounded-xl border border-line bg-white/[0.02] p-4 sm:grid-cols-2">
              <Field label={t('sni')}>
                <Input value={form.sni} onChange={(e) => setForm({ ...form, sni: e.target.value })} dir="ltr" />
              </Field>
              <Field label={t('realityDest')}>
                <Input value={form.reality_dest} onChange={(e) => setForm({ ...form, reality_dest: e.target.value })} dir="ltr" />
              </Field>
              <Field label={t('realityPrivate')}>
                <Input value={form.reality_private} onChange={(e) => setForm({ ...form, reality_private: e.target.value })} dir="ltr" />
              </Field>
              <Field label={t('realityShort')}>
                <Input value={form.reality_short} onChange={(e) => setForm({ ...form, reality_short: e.target.value })} dir="ltr" />
              </Field>
              <div className="sm:col-span-2">
                <Button onClick={genKeypair} disabled={!form.id}>
                  <FileJson className="h-4 w-4" />{t('generateKeypair')}
                </Button>
                {!form.id && (
                  <span className="ms-2 text-[11px] text-muted">{t('notAvailable')} ({lang === 'fa' ? 'ذخیره کنید' : 'save first'})</span>
                )}
              </div>
            </div>
          )}

          <div className="flex items-center justify-between rounded-xl border border-line bg-white/[0.03] px-3.5 py-3">
            <Switch checked={form.sniffing} onChange={(v) => setForm({ ...form, sniffing: v })} label={t('sniffing')} />
            <Switch checked={form.enabled} onChange={(v) => setForm({ ...form, enabled: v })} label={t('enabled')} />
          </div>

          <details className="rounded-xl border border-line bg-white/[0.02] p-4">
            <summary className="cursor-pointer text-sm font-bold text-muted">{t('advanced')}</summary>
            <div className="mt-3 grid gap-4">
              <Field label={t('settingsJson')} hint={t('advanced')}>
                <Textarea rows={3} value={form.settings_json} onChange={(e) => setForm({ ...form, settings_json: e.target.value })} />
              </Field>
              <Field label={t('streamJson')} hint={t('advanced')}>
                <Textarea rows={3} value={form.stream_json} onChange={(e) => setForm({ ...form, stream_json: e.target.value })} />
              </Field>
            </div>
          </details>

          <div className="flex justify-end gap-2 pt-2">
            <Button onClick={() => setModal(false)}>{t('cancel')}</Button>
            <Button variant="primary" onClick={save} disabled={busy}>{busy ? t('loading') : t('save')}</Button>
          </div>
        </div>
      </Modal>

      <Modal open={!!validateResult} onClose={() => setValidateResult(null)} title={t('validateResult')}>
        {validateResult && (
          <div className="space-y-3 text-sm">
            {(validateResult.structural?.length ?? 0) === 0 && (validateResult.render?.length ?? 0) === 0 ? (
              <p className="text-emerald-300">✓ {t('noProblems')}</p>
            ) : (
              <ul className="list-disc space-y-1 ps-5 text-red-300">
                {[...(validateResult.structural ?? []), ...(validateResult.render ?? [])].map((p, i) => (
                  <li key={i}>{p}</li>
                ))}
              </ul>
            )}
            {validateResult.binary_message && (
              <p className="text-xs text-muted">{validateResult.binary_message}</p>
            )}
          </div>
        )}
      </Modal>
    </div>
  )
}
