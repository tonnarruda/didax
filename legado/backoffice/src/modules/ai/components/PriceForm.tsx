import { useMemo, useState } from 'react'
import { Button, ConfirmDialog, FormField } from '@/components'
import { useMutation } from '@/hooks/useMutation'
import { aiApi } from '../services/api'
import type { NewPriceRequest, PriceRates, PricesResponse } from '../types'
import { formatDay, formatPrice, parseDecimal, todayBRT } from '../utils/format'
import { providerLabel } from '../utils/labels'

type RateKey = keyof PriceRates
const RATES: { key: RateKey; label: string }[] = [
  { key: 'input', label: 'Entrada' },
  { key: 'output', label: 'Saída' },
  { key: 'cache_read', label: 'Leitura em cache' },
  { key: 'cache_write', label: 'Escrita em cache' },
]
const MAX_RATE = 1000
const emptyRates = (): Record<RateKey, string> => ({ input: '', output: '', cache_read: '', cache_write: '' })

type Errors = Partial<Record<string, string>>

/** Valida um bloco de 4 taxas (mesmas regras do servidor). */
function checkRates(raw: Record<RateKey, string>, prefix: string, errors: Errors): PriceRates | undefined {
  const out = {} as PriceRates
  for (const { key } of RATES) {
    const v = parseDecimal(raw[key] || (key === 'cache_read' || key === 'cache_write' ? '0' : ''))
    if (v === undefined) errors[prefix + key] = 'Informe um número (aceita vírgula).'
    else if (v > MAX_RATE) errors[prefix + key] = `No máximo US$ ${MAX_RATE}.`
    else if ((key === 'input' || key === 'output') && v <= 0) errors[prefix + key] = 'Precisa ser maior que zero.'
    else out[key] = v
  }
  return RATES.every(({ key }) => !errors[prefix + key]) ? out : undefined
}

/**
 * Cadastro de uma versão de preço (DIDAX-RF-001). O preço não altera custos
 * já gravados: cada chamada grava o custo na hora, pelo preço em vigor.
 */
export function PriceForm({ data, onSaved }: { data: PricesResponse; onSaved: () => void }) {
  const today = todayBRT()
  const [provider, setProvider] = useState(data.providers[0] ?? '')
  const [model, setModel] = useState('')
  const [rates, setRates] = useState(emptyRates)
  const [long, setLong] = useState(false)
  const [longAbove, setLongAbove] = useState('')
  const [longRates, setLongRates] = useState(emptyRates)
  const [validFrom, setValidFrom] = useState(today)
  const [note, setNote] = useState('')
  const [errors, setErrors] = useState<Errors>({})
  const [pending, setPending] = useState<NewPriceRequest>()

  // Sugestões: os modelos que já têm preço neste provedor.
  const known = useMemo(() => [...new Set(data.history.filter((p) => p.provider === provider).map((p) => p.model))].sort(), [data.history, provider])
  const existing = data.current.find((p) => p.provider === provider && p.model === model.trim())

  const save = useMutation((req: NewPriceRequest) => aiApi.addPrice(req), {
    success: 'Preço cadastrado.',
    onDone: () => {
      setPending(undefined)
      setModel('')
      setRates(emptyRates())
      setLong(false)
      setLongAbove('')
      setLongRates(emptyRates())
      setValidFrom(todayBRT())
      setNote('')
      onSaved()
    },
  })

  function review() {
    const e: Errors = {}
    if (!provider) e.provider = 'Escolha o provedor.'
    if (!model.trim()) e.model = 'Informe o identificador do modelo, como a API do provedor espera.'
    const r = checkRates(rates, '', e)
    let above: number | undefined
    let lr: PriceRates | undefined
    if (long) {
      above = /^\d+$/.test(longAbove.trim()) ? Number(longAbove.trim()) : undefined
      if (!above) e.long_above = 'Informe o limite em tokens (inteiro maior que zero).'
      lr = checkRates(longRates, 'long_', e)
    }
    if (!/^\d{4}-\d{2}-\d{2}$/.test(validFrom)) e.valid_from = 'Informe a data de início.'
    else if (validFrom < today) e.valid_from = 'A vigência não pode começar no passado: use hoje ou uma data futura.'
    setErrors(e)
    if (Object.keys(e).length || !r) return
    const req: NewPriceRequest = { provider, model: model.trim(), rates: r, valid_from: validFrom, note: note.trim() }
    if (long && above && lr) {
      req.long_prompt_above = above
      req.long_prompt = lr
    }
    setPending(req)
  }

  const rateFields = (values: Record<RateKey, string>, set: (v: Record<RateKey, string>) => void, prefix: string, what: string) =>
    RATES.map(({ key, label }) => (
      <FormField
        key={prefix + key}
        label={`${label}${what} (US$ / 1M tokens)`}
        required={key === 'input' || key === 'output'}
        error={errors[prefix + key]}
        hint={key === 'cache_read' || key === 'cache_write' ? 'Vazio conta como zero.' : undefined}
      >
        <input className="input num" inputMode="decimal" value={values[key]} onChange={(e) => set({ ...values, [key]: e.target.value })} placeholder="0,00" />
      </FormField>
    ))

  return (
    <>
      <form
        className="form-grid"
        aria-label="Novo preço"
        noValidate
        onSubmit={(e) => {
          e.preventDefault()
          review()
        }}
      >
        <FormField label="Provedor" required error={errors.provider} hint="Só os provedores configurados no servidor.">
          <select className="input" value={provider} onChange={(e) => setProvider(e.target.value)}>
            {data.providers.length === 0 && <option value="">Nenhum provedor configurado</option>}
            {data.providers.map((p) => (
              <option key={p} value={p}>
                {providerLabel(p)}
              </option>
            ))}
          </select>
        </FormField>
        <FormField
          label="Modelo"
          required
          error={errors.model}
          hint={existing ? `Já tem preço vigente desde ${formatDay(existing.valid_from)}: este cadastro cria uma versão nova.` : 'Modelo novo passa a poder ser escolhido nas funcionalidades.'}
        >
          <input className="input" list="ai-price-models" value={model} onChange={(e) => setModel(e.target.value)} autoComplete="off" />
        </FormField>
        <datalist id="ai-price-models">
          {known.map((m) => (
            <option key={m} value={m} />
          ))}
        </datalist>
        {rateFields(rates, setRates, '', '')}
        <label className="check-filter" style={{ gridColumn: '1 / -1' }}>
          <input type="checkbox" checked={long} onChange={(e) => setLong(e.target.checked)} />
          Preço diferente para prompt longo (faixa longa)
        </label>
        {long && (
          <>
            <FormField label="Faixa longa acima de (tokens de entrada)" required error={errors.long_above} hint="Ex.: 200000. Acima disso valem as taxas da faixa longa.">
              <input className="input num" inputMode="numeric" value={longAbove} onChange={(e) => setLongAbove(e.target.value)} />
            </FormField>
            {rateFields(longRates, setLongRates, 'long_', ' na faixa longa')}
          </>
        )}
        <FormField label="Início da vigência" required error={errors.valid_from} hint="Hoje ou uma data futura (horário de Brasília).">
          <input className="input" type="date" min={today} value={validFrom} onChange={(e) => setValidFrom(e.target.value)} />
        </FormField>
        <FormField label="Observação" hint="Ex.: fonte do preço (página de preços do provedor, data da consulta).">
          <input className="input" value={note} onChange={(e) => setNote(e.target.value)} maxLength={300} />
        </FormField>
        <div className="form-actions" style={{ gridColumn: '1 / -1' }}>
          <Button variant="primary" type="submit" disabled={!data.providers.length}>
            Cadastrar preço
          </Button>
        </div>
      </form>
      <ConfirmDialog
        open={!!pending}
        title="Cadastrar preço"
        message={
          pending && (
            <>
              <p>
                <strong>{providerLabel(pending.provider)}</strong> · <code>{pending.model}</code>, a partir de <strong>{formatDay(pending.valid_from)}</strong>.
              </p>
              <ul>
                {RATES.map(({ key, label }) => (
                  <li key={key}>
                    {label}: {formatPrice(pending.rates[key])} por 1M tokens
                  </li>
                ))}
              </ul>
              {pending.long_prompt && (
                <p>
                  Acima de {pending.long_prompt_above?.toLocaleString('pt-BR')} tokens: entrada {formatPrice(pending.long_prompt.input)}, saída {formatPrice(pending.long_prompt.output)}.
                </p>
              )}
              <p>Custos já gravados não mudam: o preço vale só para chamadas da vigência em diante.</p>
            </>
          )
        }
        confirmLabel="Cadastrar"
        busy={save.busy}
        onCancel={() => setPending(undefined)}
        onConfirm={() => pending && void save.run(pending)}
      />
    </>
  )
}
