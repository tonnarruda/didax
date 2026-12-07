import { useEffect, useState } from 'react'
import QR from 'qrcode'

/**
 * QR Code do link de entrada (QZ-21), gerado no navegador. Sai como data URL
 * de SVG: nítido no projetor e aceito pela CSP (img-src data:).
 */
export default function QRCode({ value, size = 240, label }) {
  const [src, setSrc] = useState('')
  useEffect(() => {
    let alive = true
    QR.toString(value, { type: 'svg', margin: 1, errorCorrectionLevel: 'M', color: { dark: '#101738', light: '#ffffff' } })
      .then((svg) => alive && setSrc(`data:image/svg+xml;utf8,${encodeURIComponent(svg)}`))
      .catch(() => alive && setSrc(''))
    return () => {
      alive = false
    }
  }, [value])
  if (!src) return <div className="quiz-qr quiz-qr--empty" style={{ width: size, height: size }} />
  return <img className="quiz-qr" src={src} width={size} height={size} alt={label ?? `QR Code para entrar: ${value}`} />
}
