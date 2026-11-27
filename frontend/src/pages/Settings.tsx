import React, { useCallback, useEffect, useState } from 'react'
import { api } from '../api/client'
import type { SystemInfo } from '../api/types'
import { useI18n, fmtUptime } from '../i18n'
import { Badge, Button, Card, Field, Input, SectionTitle, Select, useConfirm } from '../ui/kit'
import { useToast } from '../ui/toast'
import { useAuth } from '../App'

export default function SettingsPage() {
  const { t, lang, setLang } = useI18n()
  const toast = useToast()
  const confirm = useConfirm()
  const { admin } = useAuth()
  const [values, setValues] = useState<Record<string, string>>({})
  const [sys, setSys] = useState<SystemInfo | null>(null)
  const [currentPw, setCurrentPw] = useState('')
  const [newPw, setNewPw] = useState('')
  const [busy, setBusy] = useState(false)

  const load = useCallback(() => {
    api.get<Record<string, string>>('/api/settings').then(setValues).catch(() => {})
    api.get<SystemInfo>('/api/system').then(setSys).catch(() => {})
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const set = (k: string, v: string) => setValues((prev) => ({ ...prev, [k]: v }))

  const save = async () => {
    setBusy(true)
    try {
      await api.put('/api/settings', values)
      toast.success(t('settingsSaved'))
      if (values.language && (values.language === 'fa' || values.language === 'en')) {
        setLang(values.language as 'fa' | 'en')
      }
      load()
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const changePassword = async () => {
    if (newPw.length < 8) {
      toast.error(t('passwordMin'))
      return
    }
    try {
      await api.post('/api/change-password', { current: currentPw, new: newPw })
      toast.success(t('passwordChanged'))
      setCurrentPw('')
      setNewPw('')
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    }
  }

  const restartXray = () =>
    confirm({
      title: t('restartXray'), message: t('applyConfirm'),
      onConfirm: async () => {
        try {
          await api.post('/api/xray/restart')
          toast.success(t('success'))
          load()
        } catch (e) {
          toast.error(e instanceof Error ? e.message : String(e))
        }
      },
    })

  return (
    <div className="space-y-6">
      <SectionTitle
        right={<Button variant="primary" onClick={save} disabled={busy}>{busy ? t('loading') : t('save')}</Button>}
      >
        {t('nav_settings')}
      </SectionTitle>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <h3 className="mb-4 text-sm font-bold text-sky-300">{t('general')}</h3>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label={t('language')}>
              <Select value={values.language ?? 'fa'} onChange={(e) => { set('language', e.target.value); setLang(e.target.value as 'fa' | 'en') }}>
                <option value="fa">فارسی</option>
                <option value="en">English</option>
              </Select>
            </Field>
            <Field label={t('theme')}>
              <Select value={values.theme ?? 'dark'} onChange={(e) => set('theme', e.target.value)}>
                <option value="dark">{t('dark')}</option>
              </Select>
            </Field>
          </div>
        </Card>

        <Card>
          <h3 className="mb-4 text-sm font-bold text-sky-300">{t('sessionSettings')}</h3>
          <Field label={t('sessionTtl')}>
            <Input
              type="number" min={1} max={720} dir="ltr"
              value={values.session_ttl_hours ?? '24'}
              onChange={(e) => set('session_ttl_hours', e.target.value)}
            />
          </Field>
          <div className="mt-4">
            <h3 className="mb-3 text-sm font-bold text-sky-300">{t('adminSecurity')}</h3>
            <p className="mb-3 text-xs text-muted">{admin?.username} · Argon2id</p>
            <div className="grid gap-3 sm:grid-cols-2">
              <Field label={t('currentPassword')}>
                <Input type="password" value={currentPw} onChange={(e) => setCurrentPw(e.target.value)} autoComplete="current-password" />
              </Field>
              <Field label={t('newPassword')}>
                <Input type="password" value={newPw} onChange={(e) => setNewPw(e.target.value)} autoComplete="new-password" />
              </Field>
            </div>
            <Button onClick={changePassword} className="mt-2">{t('changePassword')}</Button>
          </div>
        </Card>

        <Card>
          <h3 className="mb-4 text-sm font-bold text-sky-300">{t('subscriptionSettings')}</h3>
          <Field label={t('subBaseUrl')} hint={t('subBaseUrlHint')}>
            <Input
              dir="ltr" placeholder="https://sub.example.com"
              value={values.subscription_base_url ?? ''}
              onChange={(e) => set('subscription_base_url', e.target.value)}
            />
          </Field>
        </Card>

        <Card>
          <h3 className="mb-4 text-sm font-bold text-sky-300">{t('trafficSettings')}</h3>
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label={t('collectInterval')}>
              <Input
                type="number" min={5} dir="ltr"
                value={values.traffic_interval_seconds ?? '30'}
                onChange={(e) => set('traffic_interval_seconds', e.target.value)}
              />
            </Field>
            <Field label={t('quotaPolicy')}>
              <Select value={values.quota_policy ?? 'disable_client'} onChange={(e) => set('quota_policy', e.target.value)}>
                <option value="disable_client">{t('disableClient')}</option>
                <option value="notify_only">{t('notifyOnly')}</option>
              </Select>
            </Field>
            <Field label={t('expirePolicy')}>
              <Select value={values.expire_policy ?? 'disable_client'} onChange={(e) => set('expire_policy', e.target.value)}>
                <option value="disable_client">{t('disableClient')}</option>
                <option value="notify_only">{t('notifyOnly')}</option>
              </Select>
            </Field>
            <Field label={t('backupSettings')}>
              <Input
                type="number" min={1} dir="ltr"
                value={values.backup_retention ?? '20'}
                onChange={(e) => set('backup_retention', e.target.value)}
              />
            </Field>
          </div>
        </Card>

        <Card>
          <h3 className="mb-4 text-sm font-bold text-sky-300">{t('xraySettings')}</h3>
          <Field label={t('xrayLoglevel')}>
            <Select value={values.xray_loglevel ?? 'warning'} onChange={(e) => set('xray_loglevel', e.target.value)}>
              <option value="debug">debug</option>
              <option value="info">info</option>
              <option value="warning">warning</option>
              <option value="error">error</option>
            </Select>
          </Field>
          {sys && (
            <div className="mt-4 flex items-center justify-between rounded-xl border border-line bg-white/[0.03] px-3.5 py-3">
              <div className="flex items-center gap-2">
                <Badge dot tone={sys.xray.running ? 'active' : 'offline'}>
                  {sys.xray.running ? t('xrayRunning') : t('xrayStopped')}
                </Badge>
                <span className="text-[11px] text-muted" dir="ltr">{sys.xray.version}</span>
              </div>
              <Button variant="warn" onClick={restartXray}>{t('restartXray')}</Button>
            </div>
          )}
        </Card>

        <Card>
          <h3 className="mb-4 text-sm font-bold text-sky-300">{t('systemInfo')}</h3>
          {!sys ? (
            <p className="text-sm text-muted">{t('loading')}</p>
          ) : (
            <div className="grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
              <div><p className="lbl">{t('appVersion')}</p><span className="code !py-0.5">{sys.app_version}</span></div>
              <div><p className="lbl">{t('goVersion')}</p><span className="code !py-0.5">{sys.go_version}</span></div>
              <div><p className="lbl">{t('os')}</p>{sys.os || '—'}</div>
              <div><p className="lbl">{t('arch')}</p>{sys.arch || '—'}</div>
              <div><p className="lbl">{t('dbType')}</p>{sys.db_driver}</div>
              <div><p className="lbl">{t('panelUptime')}</p>{fmtUptime(sys.panel_uptime)}</div>
              <div><p className="lbl">{t('manageMode')}</p><Badge tone="info">{sys.xray.manage_mode}</Badge></div>
              <div><p className="lbl">API port</p><span className="code !py-0.5">{sys.xray.api_port}</span></div>
              <div className="col-span-2"><p className="lbl">config</p><span className="code !py-0.5">{sys.xray.config_path}</span></div>
              <div className="col-span-2"><p className="lbl">{t('language')} · {t('theme')}</p><span className="text-xs text-muted">{lang} · {t('dark')}</span></div>
            </div>
          )}
        </Card>
      </div>
    </div>
  )
}
