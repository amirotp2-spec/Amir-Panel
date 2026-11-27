import React, { useCallback, useEffect, useState } from 'react'
import { Plus, Download, Trash2, Undo2 } from 'lucide-react'
import { api } from '../api/client'
import type { Backup } from '../api/types'
import { useI18n, fmtBytes, fmtDate } from '../i18n'
import { Badge, Button, Card, Field, Input, Modal, SectionTitle } from '../ui/kit'
import { DataTable, type Column } from '../ui/table'
import { useToast } from '../ui/toast'
import { useConfirm } from '../ui/kit'

export default function Backups() {
  const { t, lang } = useI18n()
  const toast = useToast()
  const confirm = useConfirm()
  const [backups, setBackups] = useState<Backup[] | null>(null)
  const [modal, setModal] = useState(false)
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)

  const load = useCallback(() => {
    api.get<Backup[]>('/api/backups').then(setBackups).catch((e) => toast.error(e.message))
  }, [toast])

  useEffect(() => {
    load()
  }, [load])

  const create = async () => {
    setBusy(true)
    try {
      await api.post('/api/backups', { note })
      setModal(false)
      setNote('')
      load()
      toast.success(t('success'))
    } catch (e) {
      toast.error(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  const restore = (b: Backup) =>
    confirm({
      title: t('restore'), message: t('restoreConfirm'), danger: true,
      onConfirm: async () => {
        try {
          await api.post(`/api/backups/${b.id}/restore`)
          toast.success(t('success'))
          load()
        } catch (e) {
          toast.error(e instanceof Error ? e.message : String(e))
        }
      },
    })

  const del = (b: Backup) =>
    confirm({
      title: t('delete'), message: t('deleteBackupConfirm'), danger: true,
      onConfirm: async () => { await api.del(`/api/backups/${b.id}`); load() },
    })

  const columns: Column<Backup>[] = [
    {
      key: 'filename', header: t('name'),
      render: (b) => (
        <div>
          <p className="font-semibold" dir="ltr">{b.filename}</p>
          {b.note && <p className="text-[11px] text-muted">{b.note}</p>}
        </div>
      ),
    },
    { key: 'size', header: t('size'), render: (b) => fmtBytes(b.size_bytes) },
    { key: 'schema', header: 'schema', render: (b) => <Badge tone="info">{b.schema_version}</Badge> },
    { key: 'created', header: t('createdAt'), render: (b) => <span className="text-xs text-muted">{fmtDate(b.created_at, lang)}</span> },
    {
      key: 'actions', header: t('actions'), className: 'text-end',
      render: (b) => (
        <div className="flex justify-end gap-1.5" dir="ltr">
          <Button
            variant="ghost" className="!p-0 btn-icon" title={t('download')}
            onClick={() => api.download(`/api/backups/${b.id}/download`, b.filename).catch((e) => toast.error(e.message))}
          >
            <Download className="h-4 w-4" />
          </Button>
          <Button variant="warn" className="!p-0 btn-icon" title={t('restore')} onClick={() => restore(b)}>
            <Undo2 className="h-4 w-4" />
          </Button>
          <Button variant="danger" className="!p-0 btn-icon" title={t('delete')} onClick={() => del(b)}>
            <Trash2 className="h-4 w-4" />
          </Button>
        </div>
      ),
    },
  ]

  return (
    <div className="space-y-5">
      <SectionTitle
        right={<Button variant="primary" onClick={() => setModal(true)}><Plus className="h-4 w-4" />{t('createBackup')}</Button>}
      >
        {t('nav_backups')}
      </SectionTitle>
      <p className="text-xs text-muted">{t('includesHint')}</p>

      <Card className="!p-0">
        <DataTable
          columns={columns}
          rows={backups}
          loading={backups === null}
          empty={t('noBackups')}
          emptyAction={
            <Button variant="primary" onClick={() => setModal(true)}><Plus className="h-4 w-4" />{t('createBackup')}</Button>
          }
        />
      </Card>

      <Modal open={modal} onClose={() => setModal(false)} title={t('createBackup')}>
        <div className="space-y-4">
          <Field label={t('backupNote')}>
            <Input value={note} onChange={(e) => setNote(e.target.value)} />
          </Field>
          <div className="flex justify-end gap-2">
            <Button onClick={() => setModal(false)}>{t('cancel')}</Button>
            <Button variant="primary" onClick={create} disabled={busy}>{busy ? t('loading') : t('createBackup')}</Button>
          </div>
        </div>
      </Modal>
    </div>
  )
}
