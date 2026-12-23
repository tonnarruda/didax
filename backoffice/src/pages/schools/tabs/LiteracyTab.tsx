import { useState } from 'react'
import { Link } from 'react-router-dom'
import { literacyApi, type LiteracyPack, type SchoolPacks } from '@/api/literacy'
import type { School } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Async, Badge, Button, Card, DataTable, Field, FormGrid, Kpi, KpiGrid, Meter, Modal, useToast, type Column } from '@/ui'
import { formatCents, formatDate, formatNumber } from '@/utils/format'
import { CHARGED_PARTS, offerPrice, scopeText, validityText } from '../../contracts/LiteracyPacksPage'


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
                    Lançar pacote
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
                emptyMessage={canEdit ? 'Lance o primeiro pacote em "Lançar pacote".' : undefined}
              />
            </Card>
            {granting && (
              <GrantPackForm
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

function GrantPackForm({ school, onClose, onGranted }: { school: School; onClose: () => void; onGranted: () => void }) {
  const toast = useToast()
  const offers = useAsync(() => literacyApi.offers().then((l) => l.filter((o) => o.active)), [])
  const [offerId, setOfferId] = useState('')
  const [note, setNote] = useState('')
  const [error, setError] = useState<string>()
  const [confirming, setConfirming] = useState(false)
  const [busy, setBusy] = useState(false)
  const offer = offers.data?.find((o) => o.id === offerId)

  function review() {
    if (!offer) {
      setError('Escolha o pacote.')
      return
    }
    setError(undefined)
    setConfirming(true)
  }

  async function save() {
    setBusy(true)
    try {
      await literacyApi.grantPack(school.id, offerId, note.trim())
      toast.success('Pacote lançado.')
      onGranted()
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Lançar pacote de correções"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={confirming ? () => setConfirming(false) : onClose}>
            {confirming ? 'Voltar' : 'Cancelar'}
          </Button>
          {confirming ? (
            <Button variant="primary" busy={busy} onClick={() => void save()}>
              Lançar
            </Button>
          ) : (
            <Button variant="primary" onClick={review} disabled={!offers.data}>
              Revisar
            </Button>
          )}
        </>
      }
    >
      {confirming && offer ? (
        <p className="notice">
          Lançar {offer.name} para {school.name}: {formatNumber(offer.corrections)} correções válidas por {validityText(offer.validity_months)} a partir de hoje, preço {offerPrice(offer.price_cents)}.
          O lançamento fica na auditoria.
        </p>
      ) : (
        <Async state={offers}>
          {(list) =>
            list.length ? (
              <FormGrid>
                <Field label="Pacote" required error={error}>
                  <select className="input" value={offerId} onChange={(e) => setOfferId(e.target.value)}>
                    <option value="">Escolha…</option>
                    {list.map((o) => (
                      <option key={o.id} value={o.id}>
                        {o.name} · {formatNumber(o.corrections)} correções · {validityText(o.validity_months)} · {o.price_cents > 0 ? formatCents(o.price_cents) : 'preço a definir'}
                      </option>
                    ))}
                  </select>
                </Field>
                <Field label="Observação" hint="Ex.: nº do pedido ou cortesia. Fica na auditoria.">
                  <input className="input" value={note} maxLength={300} onChange={(e) => setNote(e.target.value)} />
                </Field>
              </FormGrid>
            ) : (
              <p className="muted">
                Nenhum pacote ativo no catálogo. Cadastre em <Link to="/contratos/letramento">Planos e contratos › Pacotes do Letramento</Link>.
              </p>
            )
          }
        </Async>
      )}
    </Modal>
  )
}
