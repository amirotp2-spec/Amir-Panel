import React, { useEffect, useState } from 'react'
import { api } from '../api/client'
import type { TrafficResponse } from '../api/types'
import { useI18n, fmtBytes } from '../i18n'
import { useNodeFilter } from '../ui/layout'
import { Card, SectionTitle, Select, StatCard, EmptyState } from '../ui/kit'
import { DataTable, type Column } from '../ui/table'
import { TrafficArea, TopClientsBar } from '../ui/charts'
import { Upload, Download, Activity } from 'lucide-react'

export default function Traffic() {
  const { t } = useI18n()
  const { selected } = useNodeFilter()
  const [range, setRange] = useState('daily')
  const [data, setData] = useState<TrafficResponse | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let alive = true
    setLoading(true)
    api.get<TrafficResponse>(`/api/traffic?range=${range}&node_id=${selected}`)
      .then((d) => alive && setData(d))
      .catch(() => {})
      .finally(() => alive && setLoading(false))
    return () => {
      alive = false
    }
  }, [range, selected])

  const topRows = (data?.top_clients ?? []).map((c, i) => ({ ...c, id: c.id ?? i, total: c.up + c.down }))
  const topData = topRows.map((r) => ({ email: r.email, total: r.total }))

  const inboundCols: Column<{ id: number; name: string; tag: string; protocol: string; up: number; down: number }>[] = [
    { key: 'name', header: t('inbound'), render: (r) => <div><p className="font-bold">{r.name}</p><p className="text-[11px] text-muted">{r.tag}</p></div> },
    { key: 'protocol', header: t('protocol'), render: (r) => r.protocol.toUpperCase() },
    { key: 'up', header: t('uploadTraffic'), render: (r) => fmtBytes(r.up) },
    { key: 'down', header: t('downloadTraffic'), render: (r) => fmtBytes(r.down) },
    { key: 'total', header: t('total'), render: (r) => <span className="font-bold">{fmtBytes(r.up + r.down)}</span> },
  ]

  const topCols: Column<{ id: number; email: string; up: number; down: number; total: number }>[] = [
    { key: 'email', header: t('email'), render: (r) => <span className="font-semibold">{r.email}</span> },
    { key: 'up', header: t('uploadTraffic'), render: (r) => fmtBytes(r.up) },
    { key: 'down', header: t('downloadTraffic'), render: (r) => fmtBytes(r.down) },
    { key: 'total', header: t('total'), render: (r) => <span className="font-bold">{fmtBytes(r.total)}</span> },
  ]

  const hasTraffic = (data?.total_up ?? 0) + (data?.total_down ?? 0) > 0 || (data?.series ?? []).length > 0

  return (
    <div className="space-y-5">
      <SectionTitle
        right={
          <Select value={range} onChange={(e) => setRange(e.target.value)} className="!w-auto">
            <option value="daily">{t('daily')}</option>
            <option value="weekly">{t('weekly')}</option>
            <option value="monthly">{t('monthly')}</option>
          </Select>
        }
      >
        {t('nav_traffic')}
      </SectionTitle>

      <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <StatCard label={t('totalTraffic')} value={fmtBytes((data?.total_up ?? 0) + (data?.total_down ?? 0))} tone="warn" icon={<Activity className="h-5 w-5" />} />
        <StatCard label={t('uploadTraffic')} value={fmtBytes(data?.total_up ?? 0)} tone="ok" icon={<Upload className="h-5 w-5" />} />
        <StatCard label={t('downloadTraffic')} value={fmtBytes(data?.total_down ?? 0)} tone="info" icon={<Download className="h-5 w-5" />} />
        <StatCard label={t('today')} value={fmtBytes((data?.today_up ?? 0) + (data?.today_down ?? 0))} tone="info" />
      </div>

      <Card>
        <SectionTitle>{t('nav_traffic')}</SectionTitle>
        {loading ? (
          <p className="py-8 text-center text-sm text-muted">{t('loading')}</p>
        ) : !hasTraffic ? (
          <EmptyState title={t('noTraffic')} />
        ) : (
          <TrafficArea data={data?.series ?? []} height={280} />
        )}
      </Card>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <SectionTitle>{t('topClients')}</SectionTitle>
          {topData.length === 0 ? (
            <EmptyState title={t('noTraffic')} />
          ) : (
            <>
              <TopClientsBar data={topData} height={240} />
              <div className="mt-4">
                <DataTable columns={topCols} rows={topRows} />
              </div>
            </>
          )}
        </Card>

        <Card>
          <SectionTitle>{t('inboundTotals')}</SectionTitle>
          {(data?.input_totals ?? []).length === 0 ? (
            <EmptyState title={t('noTraffic')} />
          ) : (
            <DataTable columns={inboundCols} rows={data?.input_totals ?? []} />
          )}
        </Card>
      </div>
    </div>
  )
}
