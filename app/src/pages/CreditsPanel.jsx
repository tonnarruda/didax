import { useEffect, useState } from 'react'
import { request } from '../api/client.js'
import { Banner } from '../components/ui.jsx'
import { canManageCredits, creditModeLabel } from '../lib/credits.js'

export default function CreditsPanel({ role, support }) {
  const manage = canManageCredits(role, support)
  const [view, setView] = useState(null)
  const [teacherId, setTeacherId] = useState('')
  const [cap, setCap] = useState('10')
  const [fromId, setFromId] = useState('')
  const [toId, setToId] = useState('')
  const [amount, setAmount] = useState('1')
  const [error, setError] = useState('')

  async function load() {
    try {
      setView(await request('/v1/ai/credits'))
      setError('')
    } catch (err) {
      setError(err.message)
    }
  }

  useEffect(() => { load() }, [])

  if (error) return <Banner tone="error">{error}</Banner>
  if (!view) return <p>Carregando o consumo…</p>

  return (
    <section className="card module-card">
      <h2 className="settings-group__title">Créditos de IA</h2>
      <p>Franquia {view.quota} · usados {view.used} · modo {creditModeLabel(view.mode)}</p>
      <ul>
        {[...new Set([...Object.keys(view.teachers ?? {}), ...Object.keys(view.caps ?? {})])].map((id) => (
          <li key={id}>{id} · {view.teachers?.[id] ?? 0} usados · teto {view.caps?.[id] ?? 'sem teto'}</li>
        ))}
      </ul>
      {manage ? (
        <div className="pl-filters">
          <input value={teacherId} onChange={(event) => setTeacherId(event.target.value)} placeholder="ID do professor" aria-label="ID do professor" />
          <input value={cap} onChange={(event) => setCap(event.target.value)} placeholder="Teto" aria-label="Teto do professor" />
          <button type="button" className="pe-btn pe-btn--primary" onClick={async () => {
            await request(`/v1/ai/credits/teachers/${teacherId}/cap`, { method: 'PUT', body: { cap: Number(cap) } })
            await load()
          }}>Definir teto</button>
        </div>
      ) : <p>A direção acompanha o consumo. A gestão de crédito da direção continua pendente.</p>}
      {manage ? (
        <div className="pl-filters">
          <input value={fromId} onChange={(event) => setFromId(event.target.value)} placeholder="De (professor)" aria-label="Professor de origem" />
          <input value={toId} onChange={(event) => setToId(event.target.value)} placeholder="Para (professor)" aria-label="Professor de destino" />
          <input value={amount} onChange={(event) => setAmount(event.target.value)} placeholder="Quantidade" aria-label="Quantidade transferida" />
          <button type="button" className="pe-btn" onClick={async () => {
            await request('/v1/ai/credits/transfers', { method: 'POST', body: { from: fromId, to: toId, amount: Number(amount) } })
            await load()
          }}>Transferir</button>
        </div>
      ) : null}
    </section>
  )
}
