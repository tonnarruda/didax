import { useCallback, useState, type FormEvent } from 'react'
import { useAuth } from '@/auth/AuthProvider'
import { Button, Card, ConfirmDialog, ErrorState, FormField, LoadingState, PageHeader, PendingFeature } from '@/components'
import { useAsync } from '@/hooks/useAsync'
import { useMutation } from '@/hooks/useMutation'
import { can } from '@/permissions/permissions'
import { formatUSD } from '@/utils/format'
import { administrationApi } from '../services/api'
import { parseThreshold } from '../validations/threshold'

/**
 * Configurações críticas (§3.7, Super Admin). Hoje a única com API é o limite
 * de alerta de uso justo de IA; o resto fica sinalizado como pendente.
 */
export function SettingsPage() {
  const { operator } = useAuth()
  const canFinance = can(operator, 'financeiro')
  return (
    <>
      <PageHeader title="Configurações" subtitle="Configurações críticas da plataforma. Toda alteração fica registrada na auditoria." />
      {canFinance ? (
        <FairUseThresholdCard />
      ) : (
        <ErrorState title="Sem acesso" message="O limite de uso justo exige a permissão de Financeiro e custos." />
      )}
      <PendingFeature
        title="Demais configurações críticas"
        reason="Não há API no backend para configurações gerais da plataforma (parâmetros globais, políticas de sessão e de senha). Provedores, modelos e credenciais de IA ficam na área de Inteligência Artificial."
        phase="Fase 6 — Administração e suporte"
      />
    </>
  )
}

function FairUseThresholdCard() {
  const state = useAsync(() => administrationApi.getFairUse(), [])
  const [raw, setRaw] = useState('')
  const [error, setError] = useState<string>()
  const [pending, setPending] = useState<number | null>(null)
  const save = useMutation(useCallback((v: number) => administrationApi.setFairUseThreshold(v), []), { success: 'Limite de uso justo atualizado.' })

  const current = state.data ? state.data.threshold_micro_usd / 1e6 : undefined

  function submit(e: FormEvent) {
    e.preventDefault()
    const r = parseThreshold(raw)
    setError(r.error)
    if (r.value === undefined) return
    if (r.value === current) {
      setError('O valor é igual ao atual.')
      return
    }
    setPending(r.value)
  }

  async function confirm() {
    if (pending === null) return
    const res = await save.run(pending)
    setPending(null)
    if (res) {
      state.setData(res)
      setRaw('')
    }
  }

  return (
    <Card title="Limite de alerta de uso justo de IA">
      {state.loading && !state.data ? (
        <LoadingState />
      ) : state.error ? (
        <ErrorState message={state.error} onRetry={state.reload} />
      ) : (
        <>
          <p>
            Custo de IA por pessoa, por mês, a partir do qual a pessoa aparece como acima do uso justo no relatório financeiro. É um alerta: não
            bloqueia o uso.
          </p>
          <dl className="dl">
            <div>
              <dt>Limite atual</dt>
              <dd data-testid="fair-use-current">{formatUSD(current)} por mês</dd>
            </div>
          </dl>
          <form onSubmit={submit} noValidate aria-label="Alterar limite de uso justo" style={{ marginTop: 16 }}>
            <div className="form-grid">
              <FormField label="Novo limite (US$ por mês)" error={error} required>
                <input className="input" inputMode="decimal" value={raw} onChange={(e) => setRaw(e.target.value)} placeholder="ex.: 15,00" />
              </FormField>
            </div>
            <div className="form-actions">
              <Button type="submit" variant="primary" disabled={!raw.trim()}>
                Salvar limite
              </Button>
            </div>
          </form>
        </>
      )}
      <ConfirmDialog
        open={pending !== null}
        title="Alterar limite de uso justo"
        message={
          <p>
            O limite passa de <strong>{formatUSD(current)}</strong> para <strong>{formatUSD(pending)}</strong> por pessoa, por mês, e vale para todas
            as escolas.
          </p>
        }
        confirmLabel="Alterar limite"
        busy={save.busy}
        onConfirm={() => void confirm()}
        onCancel={() => setPending(null)}
      />
    </Card>
  )
}
