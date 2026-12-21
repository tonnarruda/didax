import { useMemo, useState } from 'react'
import type { NewPriceRequest, PriceRates, PricesResponse } from '@/api/aiOps'
import { Button, ConfirmDialog, Field, FormGrid, Modal } from '@/ui'
import { formatDay, formatPrice, parseDecimal, providerLabel, todayBRT } from '../ai/aiFormat'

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

/** Valida as 4 taxas (mesmas regras do servidor). */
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

function RateFields({ prefix, value, onChange, errors }: { prefix: string; value: Record<RateKey, string>; onChange: (v: Record<RateKey, string>) => void; errors: Errors }) {
  return (
    <div className="price-rates">
      {RATES.map(({ key, label }) => (
        <Field key={key} label={label} required={key === 'input' || key === 'output'} error={errors[prefix + key]}>
          <input className="input" inputMode="decimal" value={value[key]} onChange={(e) => onChange({ ...value, [key]: e.target.value })} placeholder={key.startsWith('cache') ? '0' : undefined} />
        </Field>
      ))}
    </div>
  )
}

/**
 * Nova versão de preço de um modelo. Não altera custos já gravados: cada
 * chamada grava o custo na hora, pelo preço em vigor. Vigência só de hoje em diante.
 */
export function PriceForm({ data, initial, onClose, onSave, busy }: { data: PricesResponse; initial?: { provider: string; model: string }; onClose: () => void; onSave: (req: NewPriceRequest) => void; busy?: boolean }) {
  const today = todayBRT()
  const [provider, setProvider] = useState(initial?.provider ?? data.providers[0] ?? '')
  const [model, setModel] = useState(initial?.model ?? '')
  const [rates, setRates] = useState(emptyRates)
  const [long, setLong] = useState(false)
  const [longAbove, setLongAbove] = useState('')
  const [longRates, setLongRates] = useState(emptyRates)
  const [validFrom, setValidFrom] = useState(today)
  const [note, setNote] = useState('')
  const [errors, setErrors] = useState<Errors>({})
  const [pending, setPending] = useState<NewPriceRequest>()

  const known = useMemo(() => [...new Set(data.history.filter((p) => p.provider === provider).map((p) => p.model))].sort(), [data.history, provider])
  const existing = data.current.find((p) => p.provider === provider && p.model === model.trim())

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
    if (!/^\d{4}-\d{2}-\d{2}$/.test(validFrom)) e.valid_from = 'Informe a data.'
    else if (validFrom < today) e.valid_from = 'A vigência não pode ser no passado: o histórico não muda.'
    if (!note.trim()) e.note = 'Informe o motivo ou a fonte do preço.'
    setErrors(e)
    if (Object.keys(e).length || !r) return
    setPending({ provider, model: model.trim(), rates: r, ...(long && above && lr ? { long_prompt_above: above, long_prompt: lr } : {}), valid_from: validFrom, note: note.trim() })
  }

  return (
    <>
      <Modal
        title="Nova versão de preço"
        onClose={onClose}
        wide
        footer={
          <>
            <Button variant="ghost" onClick={onClose}>
              Cancelar
            </Button>
            <Button variant="primary" onClick={review}>
              Revisar
            </Button>
          </>
        }
      >
        <form
          noValidate
          onSubmit={(e) => {
            e.preventDefault()
            review()
          }}
        >
          <FormGrid>
            <Field label="Provedor" required error={errors.provider}>
              <select className="input" value={provider} onChange={(e) => setProvider(e.target.value)}>
                {!data.providers.length && <option value="">Nenhum provedor configurado</option>}
                {data.providers.map((p) => (
                  <option key={p} value={p}>
                    {providerLabel(p)}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Modelo" required error={errors.model} hint={existing ? `Preço vigente desde ${formatDay(existing.valid_from)}: entrada ${formatPrice(existing.rates.input)}, saída ${formatPrice(existing.rates.output)}.` : 'Identificador exato da API do provedor.'}>
              <input className="input mono" list="price-models" value={model} onChange={(e) => setModel(e.target.value)} />
            </Field>
            <datalist id="price-models">
              {known.map((m) => (
                <option key={m} value={m} />
              ))}
            </datalist>
            <span className="form-section">US$ por milhão de tokens</span>
            <RateFields prefix="" value={rates} onChange={setRates} errors={errors} />
            <label className="check field--wide">
              <input type="checkbox" checked={long} onChange={(e) => setLong(e.target.checked)} />
              Preço diferente para prompt longo
            </label>
            {long && (
              <>
                <Field label="Acima de (tokens de entrada)" required error={errors.long_above} wide>
                  <input className="input" inputMode="numeric" value={longAbove} onChange={(e) => setLongAbove(e.target.value)} />
                </Field>
                <RateFields prefix="long_" value={longRates} onChange={setLongRates} errors={errors} />
              </>
            )}
            <Field label="Vale a partir de" required error={errors.valid_from} hint="Horário de Brasília. Não pode ser no passado.">
              <input className="input" type="date" min={today} value={validFrom} onChange={(e) => setValidFrom(e.target.value)} />
            </Field>
            <Field label="Motivo ou fonte" required error={errors.note}>
              <input className="input" value={note} onChange={(e) => setNote(e.target.value)} maxLength={300} />
            </Field>
          </FormGrid>
        </form>
      </Modal>
      {pending && (
        <ConfirmDialog
          title="Cadastrar preço"
          message={
            <>
              <p>
                <strong className="mono">{pending.model}</strong> ({providerLabel(pending.provider)}) passa a custar {formatPrice(pending.rates.input)} na entrada e {formatPrice(pending.rates.output)} na
                saída, por milhão de tokens, a partir de {formatDay(pending.valid_from)}.
              </p>
              <p>Custos já gravados não mudam.</p>
            </>
          }
          confirmLabel="Cadastrar preço"
          busy={busy}
          onClose={() => setPending(undefined)}
          onConfirm={() => onSave(pending)}
        />
      )}
    </>
  )
}
