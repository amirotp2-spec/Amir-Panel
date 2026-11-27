import React, { useEffect, useState } from 'react'
import QRCode from 'qrcode'
import { CopyButton, Button, Modal } from './kit'
import { useI18n } from '../i18n'

export function QRView({ text, size = 220 }: { text: string; size?: number }) {
  const [url, setUrl] = useState('')
  const { t } = useI18n()
  useEffect(() => {
    let alive = true
    QRCode.toDataURL(text, {
      width: size * 2,
      margin: 1,
      color: { dark: '#04060c', light: '#f8fafc' },
      errorCorrectionLevel: 'M',
    })
      .then((u) => alive && setUrl(u))
      .catch(() => alive && setUrl(''))
    return () => {
      alive = false
    }
  }, [text, size])

  if (!url) return <div className="h-[220px] w-[220px] animate-pulse rounded-xl bg-white/10" />
  return (
    <div className="flex flex-col items-center gap-3">
      <img src={url} alt="QR" className="rounded-xl border-4 border-white/90 shadow-glow" width={size} height={size} />
      <a href={url} download="amir-panel-qr.png">
        <Button variant="ghost">{t('download')} PNG</Button>
      </a>
    </div>
  )
}

export function QRModal({ open, onClose, text, title }: {
  open: boolean
  onClose: () => void
  text: string
  title: string
}) {
  const { t } = useI18n()
  if (!open) return null
  return (
    <Modal open={open} onClose={onClose} title={title}>
      <div className="flex flex-col items-center gap-4">
        <QRView text={text} />
        <div className="code max-w-full">{text}</div>
        <CopyButton text={text}>{t('copy')}</CopyButton>
      </div>
    </Modal>
  )
}
