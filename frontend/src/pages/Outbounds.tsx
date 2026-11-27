import React, { useState } from 'react'
import { Navigate } from 'react-router-dom'
import { Lock } from 'lucide-react'
import { Card } from '../ui/kit'
import { useI18n } from '../i18n'

export default function Outbounds() {
  const { t } = useI18n()
  const [navigated] = useState(false)

  // Outbounds live inside the Routing page (rules + outbounds per node).
  if (navigated) return <Navigate to="/routing" replace />

  return (
    <div className="space-y-5">
      <h2 className="text-lg font-bold">{t('nav_outbounds')}</h2>
      <Card className="flex items-center gap-4">
        <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-accent-soft text-accent-bright">
          <Lock className="h-5 w-5" />
        </div>
        <div>
          <p className="text-sm font-bold">{t('nav_outbounds')}</p>
          <p className="mt-0.5 text-xs text-muted">{t('builtinsHint')}</p>
        </div>
        <a href="/routing" className="btn-primary ms-auto">
          {t('nav_routing')} →
        </a>
      </Card>
    </div>
  )
}
