import React from 'react'
import { EmptyState, Spinner } from './kit'

export interface Column<T> {
  key: string
  header: React.ReactNode
  render: (row: T) => React.ReactNode
  className?: string
}

export function DataTable<T extends { id?: number }>({ columns, rows, loading, empty, emptyAction }: {
  columns: Column<T>[]
  rows: T[] | null
  loading?: boolean
  empty?: string
  emptyAction?: React.ReactNode
}) {
  if (loading) {
    return (
      <div className="flex items-center justify-center py-14">
        <Spinner />
      </div>
    )
  }
  if (!rows || rows.length === 0) {
    return <EmptyState title={empty ?? ''} action={emptyAction} />
  }
  return (
    <div className="overflow-x-auto">
      <table className="w-full min-w-[42rem] text-sm">
        <thead>
          <tr className="border-b border-line text-start">
            {columns.map((c) => (
              <th key={c.key} className={`px-3 py-2.5 text-start text-xs font-bold text-muted ${c.className ?? ''}`}>
                {c.header}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row, i) => (
            <tr key={row.id ?? i} className="border-b border-line/60 transition-colors hover:bg-white/[0.03]">
              {columns.map((c) => (
                <td key={c.key} className={`px-3 py-2.5 align-middle ${c.className ?? ''}`}>
                  {c.render(row)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
