import { useState } from 'react'
import { contractOpsApi, type PriceTable } from '@/api/contractOps'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Async, Button, Card, Field, FormGrid, Modal, useToast } from '@/ui'
import { formatCents, formatDateTime, formatNumber } from '@/utils/format'
import { centsToInput, parseMoney } from '../finance/money'
import { LETRAMENTO_LABEL, PACKAGES } from './labels'

/**
 * Tabela de preços das propostas (por professor/mês). Mudar a tabela não
 * altera contratos nem propostas enviadas: eles guardam o preço da época.
 */
export function PriceTableCard() {
  const state = useAsync(() => contractOpsApi.priceTable(), [])
  const canEdit = useCan('contratos.editar')
  const [editing, setEditing] = useState(false)
  return (
    <Card
      title="Tabela de preços das propostas"
      subtitle="Preço por professor, por mês. Vale para propostas novas."
      actions={
        canEdit &&
        state.data && (
          <Button size="sm" onClick={() => setEditing(true)}>
            Editar tabela
          </Button>
        )
      }
    >
      <Async state={state}>
        {(t) => (
          <>
            <dl className="dl">
              {PACKAGES.map((p) => (
                <FragmentRow key={p.id} label={p.label} value={formatCents(t.levels[p.id] ?? 0)} />
              ))}
              <FragmentRow label={`${LETRAMENTO_LABEL} (adicional)`} value={formatCents(t.letramento)} />
              <FragmentRow label="Créditos de IA por professor/mês" value={formatNumber(t.credits_per_teacher)} />
              <FragmentRow label="Câmbio (R$ por US$)" value={formatCents(t.brl_per_usd_cents)} />
            </dl>
            {t.updated_at && (
              <p className="muted small">
                Atualizada em {formatDateTime(t.updated_at)} · versão {t.version}
              </p>
            )}
            {editing && (
              <PriceTableForm
                table={t}
                onClose={() => setEditing(false)}
                onSaved={(nt) => {
                  state.setData(nt)
                  setEditing(false)
                }}
              />
            )}
          </>
        )}
      </Async>
    </Card>
  )
}

function FragmentRow({ label, value }: { label: string; value: string }) {
  return (
    <>
      <dt>{label}</dt>
      <dd>{value}</dd>
    </>
  )
}

function PriceTableForm({ table, onClose, onSaved }: { table: PriceTable; onClose: () => void; onSaved: (t: PriceTable) => void }) {
  const toast = useToast()
  const [levels, setLevels] = useState<Record<string, string>>(() => Object.fromEntries(PACKAGES.map((p) => [p.id, centsToInput(table.levels[p.id])])))
  const [letramento, setLetramento] = useState(centsToInput(table.letramento))
  const [credits, setCredits] = useState(String(table.credits_per_teacher ?? 0))
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)

  async function submit() {
    const e: Record<string, string> = {}
    const parsed: Record<string, number> = {}
    for (const p of PACKAGES) {
      const v = levels[p.id]?.trim() ? parseMoney(levels[p.id]) : 0
      if (!Number.isFinite(v)) e[`level_${p.id}`] = 'Use um valor como 80,00.'
      parsed[p.id] = v
    }
    const let_ = letramento.trim() ? parseMoney(letramento) : 0
    if (!Number.isFinite(let_)) e.letramento = 'Use um valor como 20,00.'
    const cr = Number(credits)
    if (!/^\d+$/.test(credits) || cr > 10000) e.credits = 'De 0 a 10.000 créditos.'
    setErrors(e)
    if (Object.keys(e).length) return
    setBusy(true)
    try {
      const t = await contractOpsApi.savePriceTable({ version: table.version, levels: parsed, letramento: let_, credits_per_teacher: cr, brl_per_usd_cents: table.brl_per_usd_cents })
      toast.success('Tabela de preços salva.')
      onSaved(t)
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Editar tabela de preços"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void submit()}>
            Salvar tabela
          </Button>
        </>
      }
    >
      <div className="stack">
        <p className="notice">Alterar um preço vale para propostas e contratos novos. Contratos existentes e propostas já enviadas continuam com o preço da época.</p>
        <FormGrid>
          {PACKAGES.map((p) => (
            <Field key={p.id} label={`${p.label} por professor/mês (R$)`} error={errors[`level_${p.id}`]} hint={p.description}>
              <input className="input" inputMode="decimal" placeholder="0,00" value={levels[p.id] ?? ''} onChange={(ev) => setLevels((l) => ({ ...l, [p.id]: ev.target.value }))} />
            </Field>
          ))}
          <Field label={`${LETRAMENTO_LABEL} por professor/mês (R$)`} error={errors.letramento} hint="Somado ao preço do nível.">
            <input className="input" inputMode="decimal" placeholder="0,00" value={letramento} onChange={(ev) => setLetramento(ev.target.value)} />
          </Field>
          <Field label="Créditos de IA por professor/mês" error={errors.credits} hint="Sugestão para propostas novas.">
            <input className="input" inputMode="numeric" value={credits} onChange={(ev) => setCredits(ev.target.value.replace(/\D/g, ''))} />
          </Field>
          <Field label="Câmbio (R$ por US$)" hint="Vem de Financeiro › Câmbio; altere por lá.">
            <input className="input" value={centsToInput(table.brl_per_usd_cents)} readOnly aria-readonly />
          </Field>
        </FormGrid>
      </div>
    </Modal>
  )
}
