import { useState } from 'react'
import { literacyApi, type LiteracyPack, type SchoolPacks } from '@/api/literacy'
import type { School } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Async, Badge, Button, Card, DataTable, Field, FormGrid, Kpi, KpiGrid, Meter, Modal, useToast, type Column } from '@/ui'
import { formatCents, formatDate, formatNumber } from '@/utils/format'
import { parseMoney } from '../../finance/money'
import { CHARGED_PARTS, offerPrice, scopeText } from '../../contracts/letramento'
import '@/components/modules.css'


/** Válido, esgotado ou vencido. */
export function packState(p: Pick<LiteracyPack, 'expired' | 'remaining'>): { label: string; tone: 'ok' | 'warn' | 'danger' | 'neutral' } {
  if (p.expired) return { label: 'Vencido', tone: 'neutral' }
  if (p.remaining <= 0) return { label: 'Esgotado', tone: 'danger' }
  return { label: 'Válido', tone: 'ok' }
}

/** Saldo baixo: até 10% das correções dos pacotes válidos. */
export function lowBalance(d: SchoolPacks): boolean {
  const total = d.packs.filter((p) => !p.expired).reduce((s, p) => s + p.corrections, 0)
  return total > 0 && d.remaining <= total * 0.1
}

const columns: Column<LiteracyPack>[] = [
  {
    key: 'name', header: 'Pacote', primary: true, sort: (p) => p.starts_at, csv: (p) => p.name,
    render: (p) => (
      <>
        <span className="cell-title">{p.name}</span>
        {p.note && <span className="cell-sub">{p.note}</span>}
      </>
    ),
  },
  {
    key: 'use', header: 'Uso', sort: (p) => p.used, csv: (p) => `${p.used}/${p.corrections}`,
    render: (p) => {
      const pct = p.corrections ? Math.round((p.used / p.corrections) * 100) : 0
      return (
        <div className="stack stack--sm">
          <Meter value={pct} label={`Uso de ${p.name}: ${pct}%`} tone={p.remaining <= 0 ? 'danger' : pct >= 90 ? 'warn' : 'ok'} />
          <span className="small">
            {formatNumber(p.used)} de {formatNumber(p.corrections)}
          </span>
        </div>
      )
    },
  },
  { key: 'scope', header: 'Cobre', csv: (p) => scopeText(p.scope), render: (p) => scopeText(p.scope), hideOnMobile: true },
  { key: 'remaining', header: 'Restantes', align: 'right', sort: (p) => p.remaining, csv: (p) => p.remaining, render: (p) => formatNumber(p.remaining) },
  { key: 'price', header: 'Preço', align: 'right', sort: (p) => p.price_cents, csv: (p) => (p.price_cents / 100).toFixed(2), render: (p) => offerPrice(p.price_cents), hideOnMobile: true },
  { key: 'period', header: 'Validade', sort: (p) => p.expires_at, csv: (p) => `${p.starts_at} a ${p.expires_at}`, render: (p) => `${formatDate(p.starts_at)} a ${formatDate(p.expires_at)}` },
  { key: 'state', header: 'Situação', sort: (p) => packState(p).label, csv: (p) => packState(p).label, render: (p) => <Badge tone={packState(p).tone}>{packState(p).label}</Badge> },
  { key: 'by', header: 'Lançado por', csv: (p) => p.created_by, render: (p) => <span className="cell-sub">{p.created_by || '—'}</span>, hideOnMobile: true },
]

/**
 * Aba Letramento: pacotes de correções da escola (DIDAX-COM-002). Sem pacote
 * válido a correção do Letramento espera na fila. Na escola, só a gestão vê
 * o saldo; o professor nunca vê número.
 */
export function LiteracyTab({ school }: { school: School }) {
  const state = useAsync(() => literacyApi.schoolPacks(school.id), [school.id])
  const canEdit = useCan('contratos.editar')
  const [granting, setGranting] = useState(false)
  const enabled = school.modules?.some((m) => CHARGED_PARTS.some((p) => p.key === m))
  return (
    <Async state={state}>
      {(d) => {
        const low = lowBalance(d)
        const valid = d.packs.filter((p) => !p.expired && p.remaining > 0).length
        return (
          <div className="stack">
            {!enabled && <p className="notice">A escola não tem produção textual nem Redação ENEM (aba Módulos). Pacotes lançados só são usados com a parte ligada.</p>}
            {enabled && d.remaining <= 0 && (
              <p className="notice notice--danger" role="alert">
                Sem correções disponíveis: as correções do Letramento ficam na fila até um pacote novo ser lançado.
              </p>
            )}
            {enabled && d.remaining > 0 && low && (
              <p className="notice notice--warn" role="alert">
                Restam {formatNumber(d.remaining)} correções (10% ou menos dos pacotes válidos).
              </p>
            )}
            <KpiGrid>
              <Kpi label="Correções disponíveis" value={formatNumber(d.remaining)} tone={d.remaining <= 0 ? 'danger' : low ? 'warn' : 'ok'} hint={`${formatNumber(valid)} pacote(s) válido(s)`} />
              {d.by_part &&
                CHARGED_PARTS.filter((p) => school.modules?.includes(p.key)).map((p) => (
                  <Kpi key={p.key} label={`Saldo · ${p.label}`} value={formatNumber(d.by_part?.[p.key] ?? 0)} tone={(d.by_part?.[p.key] ?? 0) <= 0 ? 'danger' : 'ok'} />
                ))}
              <Kpi label="Usadas no mês" value={formatNumber(d.used_this_month)} />
              <Kpi
                label="Próximo vencimento"
                value={d.next_expiry ? formatDate(d.next_expiry) : '—'}
                hint={d.next_expiry ? `${formatNumber(d.next_expiry_remaining)} correções vencem nessa data` : 'Nenhum pacote válido'}
              />
            </KpiGrid>
            <Card
              title="Pacotes de correções"
              subtitle="1 correção = 1 texto de aluno corrigido pela IA, transcrição inclusa. Gerar tema não consome."
              actions={
                canEdit && (
                  <Button variant="primary" onClick={() => setGranting(true)}>
                    Liberar correções extras
                  </Button>
                )
              }
            >
              <DataTable
                columns={columns}
                rows={[...d.packs].sort((a, b) => b.starts_at.localeCompare(a.starts_at))}
                rowKey={(p) => p.id}
                exportName={`pacotes-letramento-${school.id}`}
                emptyTitle="Nenhum pacote lançado"
                emptyMessage={canEdit ? 'A franquia do contrato aparece aqui mês a mês. Para liberar mais, use "Liberar correções extras".' : undefined}
              />
            </Card>
            {granting && (
              <ExtraCorrectionsForm
                school={school}
                onClose={() => setGranting(false)}
                onGranted={() => {
                  setGranting(false)
                  state.reload()
                }}
              />
            )}
          </div>
        )
      }}
    </Async>
  )
}

/**
 * Correções extras (2026-12-23): quando a franquia do mês acaba, a operação
 * libera mais, com quantidade, preço por correção e partes digitados. Valem
 * até o fim do contrato vigente, como a franquia.
 */
function ExtraCorrectionsForm({ school, onClose, onGranted }: { school: School; onClose: () => void; onGranted: () => void }) {
  const toast = useToast()
  const parts = CHARGED_PARTS.filter((p) => !school.modules || school.modules.includes(p.key))
  const [corrections, setCorrections] = useState('')
  const [price, setPrice] = useState('')
  const [scope, setScope] = useState<string[]>(parts.map((p) => p.key))
  const [note, setNote] = useState('')
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [confirming, setConfirming] = useState(false)
  const [busy, setBusy] = useState(false)
  const n = Number(corrections || 0)
  const cents = price.trim() ? parseMoney(price) : 0

  function review() {
    const e: Record<string, string> = {}
    if (!(n >= 1)) e.corrections = 'Informe quantas correções liberar.'
    if (!(cents >= 0)) e.price = 'Use um valor como 0,50, ou deixe vazio para cortesia.'
    if (!scope.length) e.scope = 'Escolha ao menos uma parte.'
    setErrors(e)
    if (!Object.keys(e).length) setConfirming(true)
  }

  async function save() {
    setBusy(true)
    try {
      await literacyApi.grantExtra(school.id, { corrections: n, price_per_correction_cents: cents, scope, note: note.trim() })
      toast.success('Correções extras liberadas.')
      onGranted()
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Liberar correções extras"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={confirming ? () => setConfirming(false) : onClose}>
            {confirming ? 'Voltar' : 'Cancelar'}
          </Button>
          {confirming ? (
            <Button variant="primary" busy={busy} onClick={() => void save()}>
              Liberar
            </Button>
          ) : (
            <Button variant="primary" onClick={review}>
              Revisar
            </Button>
          )}
        </>
      }
    >
      {confirming ? (
        <p className="notice">
          Liberar {formatNumber(n)} correções para {school.name} ({scopeText(scope)}), {cents > 0 ? `a ${formatCents(cents)} cada: ${formatCents(n * cents)}` : 'sem cobrança'}.
          Valem a partir de hoje até o fim do contrato vigente. A ação fica na auditoria.
        </p>
      ) : (
        <FormGrid>
          <Field label="Correções" required error={errors.corrections} hint="1 correção = 1 texto de aluno corrigido pela IA.">
            <input className="input" inputMode="numeric" value={corrections} onChange={(e) => setCorrections(e.target.value.replace(/\D/g, ''))} />
          </Field>
          <Field label="Preço por correção (R$)" error={errors.price} hint="Vazio = cortesia.">
            <input className="input" inputMode="decimal" placeholder="0,00" value={price} onChange={(e) => setPrice(e.target.value)} />
          </Field>
          <fieldset className="field field--wide fieldset-plain">
            <legend className="field__label">Cobre</legend>
            {parts.length > 1 && <span className="field__hint">Marque as duas para um saldo único entre elas.</span>}
            {parts.map((p) => (
              <label key={p.key} className="check">
                <input type="checkbox" checked={scope.includes(p.key)} onChange={(e) => setScope((x) => (e.target.checked ? [...x, p.key] : x.filter((k) => k !== p.key)))} />
                <span>{p.label}</span>
              </label>
            ))}
            {errors.scope && (
              <span className="field__error" role="alert">
                {errors.scope}
              </span>
            )}
          </fieldset>
          <Field label="Observação" hint="Ex.: nº do pedido ou cortesia. Fica na auditoria." wide>
            <input className="input" value={note} maxLength={300} onChange={(e) => setNote(e.target.value)} />
          </Field>
        </FormGrid>
      )}
    </Modal>
  )
}
