import { useEffect, useState } from 'react'
import { Button, Card, ErrorState, FormField, LoadingState } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { formatDateTime } from '@/utils/format'
import { STALE_MESSAGE, useVersionedAction } from '../hooks/useContractAction'
import { commercialApi } from '../services/api'
import { LETRAMENTO_LABEL, PACKAGES } from '../utils/labels'
import { priceFormFrom, validatePriceTable, type PriceForm } from '../validations/proposal'
import type { Errors } from '../validations/contract'

const IDS = PACKAGES.map((p) => p.id)

/**
 * Tabela de preços (GET/PUT /proposals/prices), por professor por mês. Mudar
 * a tabela não altera contratos nem propostas enviadas: eles guardam o preço
 * da época (regra do backend).
 */
export function PriceTableForm() {
  const { data, error, loading, reload, setData } = useAsync(() => commercialApi.priceTable(), [])
  const { run, busy, stale } = useVersionedAction(reload)
  const [form, setForm] = useState<PriceForm | null>(null)
  const [errors, setErrors] = useState<Errors>({})

  useEffect(() => {
    if (data) setForm(priceFormFrom(data, IDS))
  }, [data])

  if (loading && !data) return <LoadingState />
  if (error && !data) return <ErrorState message={error} onRetry={reload} />
  if (!data || !form) return null

  async function submit(e: React.FormEvent) {
    e.preventDefault()
    if (!data || !form) return
    const r = validatePriceTable(form, data.version)
    setErrors(r.errors)
    if (!r.body) return
    const body = r.body
    const next = await run(() => commercialApi.savePriceTable(body), 'Tabela de preços salva.')
    if (next) setData(next)
  }

  const setLevel = (id: string, v: string) => setForm((f) => (f ? { ...f, levels: { ...f.levels, [id]: v } } : f))

  return (
    <Card title="Tabela de preços">
      <form onSubmit={submit} noValidate aria-label="Tabela de preços">
        <p className="notice" role="note">
          Alterar um preço vale para propostas e contratos novos. Contratos existentes e propostas já enviadas continuam com o preço da época.
        </p>
        {stale && (
          <p className="notice" role="alert">
            {STALE_MESSAGE}
          </p>
        )}
        <h3 className="section-title">Preço por professor, por mês</h3>
        <div className="form-grid">
          {PACKAGES.map((p) => (
            <FormField key={p.id} label={`${p.label} (R$)`} error={errors[`level_${p.id}`]} hint={p.description}>
              <input className="input" inputMode="decimal" placeholder="0,00" value={form.levels[p.id] ?? ''} onChange={(e) => setLevel(p.id, e.target.value)} />
            </FormField>
          ))}
          <FormField label={`${LETRAMENTO_LABEL} – módulo adicional (R$)`} error={errors.letramento} hint="Somado ao preço do nível, por professor.">
            <input className="input" inputMode="decimal" placeholder="0,00" value={form.letramento} onChange={(e) => setForm({ ...form, letramento: e.target.value })} />
          </FormField>
        </div>
        <h3 className="section-title">Franquia de IA</h3>
        <div className="form-grid">
          <FormField label="Créditos por professor, por mês" error={errors.credits} hint="Sugestão para propostas novas.">
            <input className="input" inputMode="numeric" value={form.credits} onChange={(e) => setForm({ ...form, credits: e.target.value.replace(/\D/g, '') })} />
          </FormField>
          <FormField label="Câmbio em vigor (R$ por US$)" hint="Vem do cadastro de câmbio (Financeiro › Câmbio). Altere por lá: aqui é só leitura.">
            <input className="input" value={form.rate} readOnly aria-readonly />
          </FormField>
        </div>
        <div className="form-actions">
          {data.updated_at && <span className="muted">Atualizada em {formatDateTime(data.updated_at)} · versão {data.version}</span>}
          <Button variant="primary" type="submit" busy={busy}>
            Salvar tabela
          </Button>
        </div>
      </form>
    </Card>
  )
}
