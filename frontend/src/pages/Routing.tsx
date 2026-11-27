import React, { useCallback, useEffect, useState } from 'react'
import { Plus, Pencil, Trash2, Play, Pause, ShieldCheck } from 'lucide-react'
import { api } from '../api/client'
import type { Outbound, RoutingRule } from '../api/types'
import { useI18n } from '../i18n'
import { Badge, Button, Card, Field, Input, Modal, SectionTitle, Select, Switch, Textarea } from '../ui/kit'
import { DataTable, type Column } from '../ui/table'
import { useToast } from '../ui/toast'
import { useConfirm } from '../ui/kit'
import { useNodeFilter } from '../ui/layout'

const emptyRule = {
  id: 0, node_id: 0, priority: 0, outbound_tag: 'direct',
  domains_json: '[]', ips_json: '[]', protocol_json: '[]',
  inbound_tag: '', port: '', network: '', enabled: true,
}

const emptyOutbound = {
  id: 0, node_id: 0, tag: '', protocol: 'freedom',
  settings_json: '{}', stream_json: '{}', enabled: true, sort: 0,
}

export default function Routing() {
  const { t } = useI18n()
  const toast = useToast()
  const confirm = useConfirm()
  const { selected } = useNodeFilter()
  const [rules, setRules] = useState<RoutingRule[] | null>(null)
  const [outbounds, setOutbounds] = useState<Outbound[]>([])
  const [ruleModal, setRuleModal] = useState(false)
  const [obModal, setObModal] = useState(false)
  const [ruleForm, setRuleForm] = useState(emptyRule)
  const [obForm, setObForm] = useState(emptyOutbound)
  const [busy, setBusy] = useState(false)

  const load = useCallback(() => {
    if (selected === 0) {
      setRules([])
      setOutbounds([])
      return
    }
    api.get<RoutingRule[]>(`/api/routing?node_id=${selected}`).then(setRules).catch((e) => toast.error(e.message))
    api.get<Outbound[]>(`/api/outbounds?node_id=${selected}`).then(setOutbounds).catch(() => {})
  }, [selected, toast])

  useEffect(() => {
    load()
  }, [load])

  // --- rules ---
  const saveRule = async () => {
    setBusy(true)
    try {
      if (ruleForm.id) {
        await api.put(`/api/routing/${ruleForm.id}`, ruleForm)
      } else {
        await api.post('/api/routing', { ...ruleForm, node_id: selected })
      }
      setRuleModal(false)
      load()
      toast.success(t('success'))
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const delRule = (r: RoutingRule) =>
    confirm({
      title: t('delete'), message: t('deleteRuleConfirm'), danger: true,
      onConfirm: async () => { await api.del(`/api/routing/${r.id}`); load() },
    })

  const toggleRule = async (r: RoutingRule) => {
    await api.post(`/api/routing/${r.id}/${r.enabled ? 'disable' : 'enable'}`)
    load()
  }

  // --- outbounds ---
  const saveOutbound = async () => {
    setBusy(true)
    try {
      if (obForm.id) {
        await api.put(`/api/outbounds/${obForm.id}`, obForm)
      } else {
        await api.post('/api/outbounds', { ...obForm, node_id: selected })
      }
      setObModal(false)
      load()
      toast.success(t('success'))
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const delOutbound = (o: Outbound) =>
    confirm({
      title: t('delete'), message: t('deleteOutboundConfirm'), danger: true,
      onConfirm: async () => { await api.del(`/api/outbounds/${o.id}`); load() },
    })

  const ruleCols: Column<RoutingRule>[] = [
    { key: 'priority', header: t('priority'), render: (r) => <span className="text-muted">{r.priority}</span> },
    { key: 'target', header: t('outboundTag'), render: (r) => <Badge tone={r.outbound_tag === 'blocked' ? 'expired' : 'info'}>{r.outbound_tag}</Badge> },
    {
      key: 'matchers', header: t('details'),
      render: (r) => {
        const parts: string[] = []
        const parse = (raw: string) => {
          try {
            const arr = JSON.parse(raw)
            return Array.isArray(arr) && arr.length ? arr.join(', ') : ''
          } catch {
            return ''
          }
        }
        const d = parse(r.domains_json)
        const ips = parse(r.ips_json)
        const pr = parse(r.protocol_json)
        if (d) parts.push(`domain: ${d}`)
        if (ips) parts.push(`ip: ${ips}`)
        if (pr) parts.push(`protocol: ${pr}`)
        if (r.inbound_tag) parts.push(`inbound: ${r.inbound_tag}`)
        if (r.port) parts.push(`port: ${r.port}`)
        if (r.network) parts.push(`net: ${r.network}`)
        return <span className="text-xs text-muted">{parts.join(' · ') || '—'}</span>
      },
    },
    {
      key: 'enabled', header: t('status'),
      render: (r) => <Badge dot tone={r.enabled ? 'active' : 'disabled'}>{r.enabled ? t('enabled') : t('disabled')}</Badge>,
    },
    {
      key: 'actions', header: t('actions'), className: 'text-end',
      render: (r) => (
        <div className="flex justify-end gap-1.5" dir="ltr">
          <Button variant="ghost" className="!p-0 btn-icon" title={r.enabled ? t('disable') : t('enable')} onClick={() => toggleRule(r)}>
            {r.enabled ? <Pause className="h-4 w-4" /> : <Play className="h-4 w-4" />}
          </Button>
          <Button
            variant="ghost" className="!p-0 btn-icon" title={t('edit')}
            onClick={() => { setRuleForm({ ...emptyRule, ...r }); setRuleModal(true) }}
          >
            <Pencil className="h-4 w-4" />
          </Button>
          <Button variant="danger" className="!p-0 btn-icon" title={t('delete')} onClick={() => delRule(r)}>
            <Trash2 className="h-4 w-4" />
          </Button>
        </div>
      ),
    },
  ]

  const obCols: Column<Outbound>[] = [
    { key: 'tag', header: t('tag'), render: (o) => <span className="font-bold">{o.tag}</span> },
    { key: 'protocol', header: t('protocol'), render: (o) => <Badge tone="info">{o.protocol}</Badge> },
    {
      key: 'enabled', header: t('status'),
      render: (o) => <Badge dot tone={o.enabled ? 'active' : 'disabled'}>{o.enabled ? t('enabled') : t('disabled')}</Badge>,
    },
    {
      key: 'actions', header: t('actions'), className: 'text-end',
      render: (o) => (
        <div className="flex justify-end gap-1.5" dir="ltr">
          <Button
            variant="ghost" className="!p-0 btn-icon" title={o.enabled ? t('disable') : t('enable')}
            onClick={async () => { await api.post(`/api/outbounds/${o.id}/${o.enabled ? 'disable' : 'enable'}`); load() }}
          >
            {o.enabled ? <Pause className="h-4 w-4" /> : <Play className="h-4 w-4" />}
          </Button>
          <Button
            variant="ghost" className="!p-0 btn-icon" title={t('edit')}
            onClick={() => { setObForm({ ...emptyOutbound, ...o }); setObModal(true) }}
          >
            <Pencil className="h-4 w-4" />
          </Button>
          <Button variant="danger" className="!p-0 btn-icon" title={t('delete')} onClick={() => delOutbound(o)}>
            <Trash2 className="h-4 w-4" />
          </Button>
        </div>
      ),
    },
  ]

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-bold">{t('nav_routing')}</h2>
        <Button
          variant="primary" disabled={selected === 0}
          onClick={() => { setRuleForm({ ...emptyRule, node_id: selected }); setRuleModal(true) }}
        >
          <Plus className="h-4 w-4" />{t('addRule')}
        </Button>
      </div>

      <Card className="!p-0">
        <DataTable columns={ruleCols} rows={rules} loading={rules === null} empty={t('noRules')} />
      </Card>

      <div className="flex items-center justify-between">
        <h2 className="text-lg font-bold">{t('nav_outbounds')}</h2>
        <Button
          variant="primary" disabled={selected === 0}
          onClick={() => { setObForm({ ...emptyOutbound, node_id: selected }); setObModal(true) }}
        >
          <Plus className="h-4 w-4" />{t('addOutbound')}
        </Button>
      </div>
      <p className="text-xs text-muted">{t('builtinsHint')}</p>

      <Card className="!p-0">
        <DataTable columns={obCols} rows={outbounds} loading={false} empty={t('noOutbounds')} />
      </Card>

      {/* rule modal */}
      <Modal open={ruleModal} onClose={() => setRuleModal(false)} title={ruleForm.id ? t('editRule') : t('addRule')} wide>
        <div className="space-y-4">
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label={t('outboundTag')}>
              <Select value={ruleForm.outbound_tag} onChange={(e) => setRuleForm({ ...ruleForm, outbound_tag: e.target.value })}>
                <option value="direct">direct</option>
                <option value="blocked">blocked</option>
                {outbounds.filter((o) => o.enabled).map((o) => (
                  <option key={o.id} value={o.tag}>{o.tag}</option>
                ))}
              </Select>
            </Field>
            <Field label={t('priority')}>
              <Input
                type="number" value={ruleForm.priority}
                onChange={(e) => setRuleForm({ ...ruleForm, priority: parseInt(e.target.value, 10) || 0 })}
                dir="ltr"
              />
            </Field>
            <Field label={t('domains')} hint='["geosite:ads", "domain:example.com"]'>
              <Textarea rows={2} value={ruleForm.domains_json} onChange={(e) => setRuleForm({ ...ruleForm, domains_json: e.target.value })} />
            </Field>
            <Field label={t('ips')} hint='["10.0.0.0/8", "geoip:ir"]'>
              <Textarea rows={2} value={ruleForm.ips_json} onChange={(e) => setRuleForm({ ...ruleForm, ips_json: e.target.value })} />
            </Field>
            <Field label={t('inboundTag')}>
              <Input value={ruleForm.inbound_tag} onChange={(e) => setRuleForm({ ...ruleForm, inbound_tag: e.target.value })} dir="ltr" />
            </Field>
            <Field label={t('ports')}>
              <Input value={ruleForm.port} onChange={(e) => setRuleForm({ ...ruleForm, port: e.target.value })} dir="ltr" />
            </Field>
            <Field label={t('networkLabel')}>
              <Select value={ruleForm.network} onChange={(e) => setRuleForm({ ...ruleForm, network: e.target.value })}>
                <option value="">—</option>
                <option value="tcp">tcp</option>
                <option value="udp">udp</option>
                <option value="tcp,udp">tcp,udp</option>
              </Select>
            </Field>
          </div>
          <Switch checked={ruleForm.enabled} onChange={(v) => setRuleForm({ ...ruleForm, enabled: v })} label={t('enabled')} />
          <div className="flex justify-end gap-2 pt-2">
            <Button onClick={() => setRuleModal(false)}>{t('cancel')}</Button>
            <Button variant="primary" onClick={saveRule} disabled={busy}>
              <ShieldCheck className="h-4 w-4" />{busy ? t('loading') : t('validate') + ' + ' + t('save')}
            </Button>
          </div>
        </div>
      </Modal>

      {/* outbound modal */}
      <Modal open={obModal} onClose={() => setObModal(false)} title={obForm.id ? t('editOutbound') : t('addOutbound')} wide>
        <div className="space-y-4">
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label={t('tag')}>
              <Input value={obForm.tag} onChange={(e) => setObForm({ ...obForm, tag: e.target.value })} dir="ltr" />
            </Field>
            <Field label={t('protocol')}>
              <Select value={obForm.protocol} onChange={(e) => setObForm({ ...obForm, protocol: e.target.value })}>
                <option value="freedom">freedom</option>
                <option value="blackhole">blackhole</option>
                <option value="socks">socks</option>
                <option value="http">http</option>
                <option value="vmess">vmess</option>
                <option value="vless">vless</option>
              </Select>
            </Field>
          </div>
          <Field label={t('settingsJsonLabel')} hint={t('advanced')}>
            <Textarea rows={4} value={obForm.settings_json} onChange={(e) => setObForm({ ...obForm, settings_json: e.target.value })} />
          </Field>
          <Field label="streamSettings (JSON)" hint={t('optional')}>
            <Textarea rows={3} value={obForm.stream_json} onChange={(e) => setObForm({ ...obForm, stream_json: e.target.value })} />
          </Field>
          <Switch checked={obForm.enabled} onChange={(v) => setObForm({ ...obForm, enabled: v })} label={t('enabled')} />
          <div className="flex justify-end gap-2 pt-2">
            <Button onClick={() => setObModal(false)}>{t('cancel')}</Button>
            <Button variant="primary" onClick={saveOutbound} disabled={busy}>{busy ? t('loading') : t('save')}</Button>
          </div>
        </div>
      </Modal>
    </div>
  )
}
