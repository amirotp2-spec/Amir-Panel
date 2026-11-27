import React from 'react'
import {
  ResponsiveContainer, AreaChart, Area, XAxis, YAxis, Tooltip, CartesianGrid, BarChart, Bar,
} from 'recharts'
import { fmtBytes } from '../i18n'
import type { TrafficPoint } from '../api/types'

const tooltipStyle = {
  backgroundColor: 'rgba(10,14,26,0.95)',
  border: '1px solid rgba(148,163,184,0.2)',
  borderRadius: 12,
  fontSize: 12,
  color: '#e6ebf4',
  direction: 'ltr' as const,
}

export function TrafficArea({ data, height = 260 }: { data: TrafficPoint[]; height?: number }) {
  return (
    <ResponsiveContainer width="100%" height={height}>
      <AreaChart data={data} margin={{ top: 8, right: 8, left: 8, bottom: 0 }}>
        <defs>
          <linearGradient id="gUp" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#38bdf8" stopOpacity={0.45} />
            <stop offset="100%" stopColor="#38bdf8" stopOpacity={0.03} />
          </linearGradient>
          <linearGradient id="gDown" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#3b82f6" stopOpacity={0.45} />
            <stop offset="100%" stopColor="#3b82f6" stopOpacity={0.03} />
          </linearGradient>
        </defs>
        <CartesianGrid stroke="rgba(148,163,184,0.08)" vertical={false} />
        <XAxis dataKey="bucket" tick={{ fill: '#8b98ad', fontSize: 10 }} tickLine={false} axisLine={false} />
        <YAxis
          tick={{ fill: '#8b98ad', fontSize: 10 }}
          tickLine={false}
          axisLine={false}
          tickFormatter={(v: number) => fmtBytes(v)}
          width={64}
        />
        <Tooltip contentStyle={tooltipStyle} formatter={(v) => fmtBytes(Number(v))} />
        <Area type="monotone" dataKey="up" stroke="#38bdf8" strokeWidth={2} fill="url(#gUp)" name="↑" />
        <Area type="monotone" dataKey="down" stroke="#3b82f6" strokeWidth={2} fill="url(#gDown)" name="↓" />
      </AreaChart>
    </ResponsiveContainer>
  )
}

export function TopClientsBar({ data, height = 260 }: {
  data: { email: string; total: number }[]
  height?: number
}) {
  return (
    <ResponsiveContainer width="100%" height={height}>
      <BarChart data={data} layout="vertical" margin={{ top: 4, right: 16, left: 8, bottom: 4 }}>
        <CartesianGrid stroke="rgba(148,163,184,0.08)" horizontal={false} />
        <XAxis type="number" tick={{ fill: '#8b98ad', fontSize: 10 }} tickLine={false} axisLine={false} tickFormatter={(v: number) => fmtBytes(v)} />
        <YAxis type="category" dataKey="email" tick={{ fill: '#8b98ad', fontSize: 11 }} tickLine={false} axisLine={false} width={110} />
        <Tooltip contentStyle={tooltipStyle} formatter={(v) => fmtBytes(Number(v))} cursor={{ fill: 'rgba(255,255,255,0.04)' }} />
        <Bar dataKey="total" fill="url(#gBar)" radius={[0, 8, 8, 0]} barSize={16} />
        <defs>
          <linearGradient id="gBar" x1="0" y1="0" x2="1" y2="0">
            <stop offset="0%" stopColor="#3b82f6" />
            <stop offset="100%" stopColor="#38bdf8" />
          </linearGradient>
        </defs>
      </BarChart>
    </ResponsiveContainer>
  )
}
