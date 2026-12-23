import { Fragment, useState } from 'react'
import { literacyApi, type PackCost, type PackOffer, type PackOfferInput } from '@/api/literacy'
import { useAsync } from '@/hooks/useAsync'
import { useCan } from '@/permissions/RequirePermission'
import { errorMessage } from '@/services/errors'
import { Async, Badge, Button, Card, DataTable, Field, FormGrid, Modal, useToast, type Column } from '@/ui'
import { formatCents, formatDate, formatDateTime, formatNumber, formatPercent, microUSDToCents } from '@/utils/format'
import { centsToInput, parseMoney, toInt } from '../finance/money'

/** Partes do Letramento que consomem correção (DIDAX-COM-004 R-04). */
export const CHARGED_PARTS = [
  { key: 'producao_textual', label: 'Produção textual' },
  { key: 'redacao_enem', label: 'Redação ENEM' },
]

/** "Produção textual e Redação ENEM (saldo único)", "Só Redação ENEM". */
export function scopeText(scope: string[] | null | undefined): string {
  const parts = CHARGED_PARTS.filter((p) => !scope?.length || scope.includes(p.key))
  return parts.length === 1 ? `Só ${parts[0].label}` : `${parts.map((p) => p.label).join(' e ')} (saldo único)`
}

/** Preço da oferta; 0 = a DIDAX ainda não definiu. */
export const offerPrice = (cents: number) => (cents > 0 ? formatCents(cents) : 'a definir')

/** "12 meses", "1 mês". */
export const validityText = (months: number) => `${formatNumber(months)} ${months === 1 ? 'mês' : 'meses'}`

/** Custo estimado de IA de um pacote: custo medido por correção × correções. */
export const estimatedPackCents = (perCorrectionCents: number, corrections: number) => Math.round(perCorrectionCents * corrections)

/** Centavos fracionários por correção → "R$ 0,1234". */
const brlFine = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL', minimumFractionDigits: 2, maximumFractionDigits: 4 })
export const formatPerCorrection = (cents: number) => brlFine.format(cents / 100)

/**
 * Catálogo de pacotes de correções do Letramento (DIDAX-COM-002). A escola
 * compra N correções válidas por X meses; 1 correção = 1 texto corrigido
 * pela IA (transcrição inclusa). A geração de temas não consome correção,
 * então o custo dela entra no preço do pacote: o card de custo medido mostra
 * quanto a IA do Letramento inteira custa por correção.
 */
export function LiteracyPacksPage() {
  const offers = useAsync(() => literacyApi.offers(), [])
  const cost = useAsync(() => literacyApi.packCost(), [])
  const canEdit = useCan('contratos.editar')
  const [editing, setEditing] = useState<PackOffer | 'new' | null>(null)

  const columns: Column<PackOffer>[] = [
    { key: 'name', header: 'Pacote', primary: true, sort: (o) => o.name.toLowerCase(), csv: (o) => o.name, render: (o) => <span className="cell-title">{o.name}</span> },
    { key: 'scope', header: 'Cobre', csv: (o) => scopeText(o.scope), render: (o) => scopeText(o.scope) },
    { key: 'corrections', header: 'Correções', align: 'right', sort: (o) => o.corrections, csv: (o) => o.corrections, render: (o) => formatNumber(o.corrections) },
    { key: 'validity', header: 'Validade', align: 'right', sort: (o) => o.validity_months, csv: (o) => o.validity_months, render: (o) => validityText(o.validity_months) },
    {
      key: 'price', header: 'Preço', align: 'right', sort: (o) => o.price_cents, csv: (o) => (o.price_cents / 100).toFixed(2),
      render: (o) => (o.price_cents > 0 ? formatCents(o.price_cents) : <Badge tone="warn">A definir</Badge>),
    },
    { key: 'active', header: 'Situação', sort: (o) => (o.active ? 1 : 0), csv: (o) => (o.active ? 'Ativo' : 'Inativo'), render: (o) => (o.active ? <Badge tone="ok">Ativo</Badge> : <Badge>Inativo</Badge>) },
    { key: 'updated', header: 'Atualizado', sort: (o) => o.updated_at, csv: (o) => o.updated_at, render: (o) => formatDateTime(o.updated_at), hideOnMobile: true },
  ]
  if (canEdit) {
    columns.push({
      key: 'actions', header: 'Ações',
      render: (o) => (
        <Button size="sm" variant="ghost" onClick={() => setEditing(o)} aria-label={`Editar ${o.name}`}>
          Editar
        </Button>
      ),
    })
  }

  return (
    <div className="stack">
      <Card title="Custo medido por correção" subtitle="Toda a IA do Letramento (temas, transcrição e correção) ÷ correções consumidas, nos últimos 90 dias. Use para embutir o custo dos temas no preço.">
        <Async state={cost}>{(c) => <PackCostDetails cost={c} offers={offers.data ?? []} />}</Async>
      </Card>
      <DataTable
        caption="Pacotes de correções"
        columns={columns}
        rows={offers.data}
        rowKey={(o) => o.id}
        loading={offers.loading}
        error={offers.error}
        onRetry={offers.reload}
        exportName="pacotes-letramento"
        emptyTitle="Nenhum pacote no catálogo"
        emptyMessage={canEdit ? 'Cadastre a primeira oferta em "Novo pacote".' : undefined}
        toolbar={
          canEdit && (
            <Button variant="primary" onClick={() => setEditing('new')}>
              Novo pacote
            </Button>
          )
        }
      />
      <p className="muted small">
        A escola só corrige com pacote válido: sem saldo, a correção espera na fila. Pacote inativo some da lista de &quot;Lançar pacote&quot;, mas o que já foi lançado continua valendo.
      </p>
      {editing && (
        <OfferForm
          offer={editing === 'new' ? undefined : editing}
          onClose={() => setEditing(null)}
          onSaved={(o) => {
            const list = offers.data ?? []
            offers.setData(list.some((x) => x.id === o.id) ? list.map((x) => (x.id === o.id ? o : x)) : [...list, o])
            setEditing(null)
          }}
        />
      )}
    </div>
  )
}

function PackCostDetails({ cost: c, offers }: { cost: PackCost; offers: PackOffer[] }) {
  if (!c.corrections) {
    return (
      <p className="muted">
        Nenhuma correção consumida entre {formatDate(c.from)} e {formatDate(c.to)}: ainda não há custo medido. Custo de IA do Letramento no período: {formatCents(c.cost_cents)}.
      </p>
    )
  }
  const themesCents = microUSDToCents(c.themes_cost_micro_usd, c.brl_per_usd_cents)
  const themesShare = c.cost_micro_usd > 0 ? c.themes_cost_micro_usd / c.cost_micro_usd : 0
  const active = offers.filter((o) => o.active)
  return (
    <div className="stack">
      <dl className="dl">
        <dt>Custo por correção</dt>
        <dd className="strong">{formatPerCorrection(c.per_correction_cents)}</dd>
        <dt>Parte dos temas</dt>
        <dd>
          {formatCents(themesCents)} ({formatPercent(themesShare)} do custo)
        </dd>
        <dt>Custo de IA do Letramento</dt>
        <dd>{formatCents(c.cost_cents)}</dd>
        <dt>Correções consumidas</dt>
        <dd>{formatNumber(c.corrections)}</dd>
        <dt>Janela</dt>
        <dd>
          {formatDate(c.from)} a {formatDate(c.to)}
        </dd>
      </dl>
      {c.target_margin_pct != null && (
        <p className="muted small">
          Preço mínimo para {c.target_margin_pct}% de margem (custo ÷ (1 − margem), §7.3): {formatCents(c.min_per_correction_cents ?? 0)} por correção. O custo medido
          é só o de IA; infraestrutura e processamento ficam na margem. A margem alvo fica em Configurações › Rentabilidade.
        </p>
      )}
      {active.length > 0 && (
        <dl className="dl" aria-label="Custo estimado por pacote">
          {active.map((o) => {
            const est = estimatedPackCents(c.per_correction_cents, o.corrections)
            const pr = c.offers?.find((x) => x.id === o.id)
            return (
              <Fragment key={o.id}>
                <dt>Custo estimado de um pacote de {formatNumber(o.corrections)} correções</dt>
                <dd>
                  {formatCents(est)}
                  {pr?.below_target && (
                    <>
                      {' '}
                      <Badge tone="warn">Margem abaixo da alvo</Badge>
                    </>
                  )}
                  <span className="cell-sub">
                    {o.name} · preço {offerPrice(o.price_cents)}
                    {o.price_cents > 0 ? ` · IA em ${formatPercent(est / o.price_cents)} do preço` : ''}
                    {pr && pr.margin_pct != null ? ` · margem ${pr.margin_pct}%` : ''}
                    {pr && pr.min_price_cents > 0 ? ` · mínimo ${formatCents(pr.min_price_cents)}` : ''}
                  </span>
                </dd>
              </Fragment>
            )
          })}
        </dl>
      )}
    </div>
  )
}

type Errors = Partial<Record<'name' | 'corrections' | 'validity' | 'price' | 'scope', string>>

/** Valida o formulário da oferta (limites de correctionpack.Offer.Validate). */
export function offerBody(f: { name: string; corrections: string; validity: string; price: string; scope: string[]; active: boolean }): { body?: PackOfferInput; errors: Errors } {
  const e: Errors = {}
  const name = f.name.trim()
  if (!name) e.name = 'Dê um nome ao pacote.'
  else if (name.length > 80) e.name = 'Até 80 caracteres.'
  const corrections = toInt(f.corrections)
  if (!(corrections >= 1 && corrections <= 1_000_000)) e.corrections = 'De 1 a 1.000.000 correções.'
  const validity = toInt(f.validity)
  if (!(validity >= 1 && validity <= 36)) e.validity = 'De 1 a 36 meses.'
  const price = f.price.trim() ? parseMoney(f.price) : 0
  if (!(price >= 0)) e.price = 'Use um valor como 2.500,00, ou deixe vazio.'
  if (!f.scope.length) e.scope = 'Escolha ao menos uma parte.'
  if (Object.keys(e).length) return { errors: e }
  const scope = CHARGED_PARTS.map((p) => p.key).filter((k) => f.scope.includes(k))
  return { errors: e, body: { name, corrections, validity_months: validity, price_cents: price, scope, active: f.active } }
}

function OfferForm({ offer, onClose, onSaved }: { offer?: PackOffer; onClose: () => void; onSaved: (o: PackOffer) => void }) {
  const toast = useToast()
  const [f, setF] = useState({
    name: offer?.name ?? '', corrections: offer ? String(offer.corrections) : '1000', validity: offer ? String(offer.validity_months) : '12',
    price: centsToInput(offer?.price_cents), active: offer?.active ?? true,
    scope: offer?.scope?.length ? offer.scope : CHARGED_PARTS.map((p) => p.key),
  })
  const [errors, setErrors] = useState<Errors>({})
  const [busy, setBusy] = useState(false)
  const set = (patch: Partial<typeof f>) => setF((x) => ({ ...x, ...patch }))
  const digits = (v: string) => v.replace(/\D/g, '')

  async function submit() {
    const r = offerBody(f)
    setErrors(r.errors)
    if (!r.body) return
    const body = r.body
    setBusy(true)
    try {
      const o = offer ? await literacyApi.updateOffer(offer.id, body) : await literacyApi.createOffer(body)
      toast.success(offer ? 'Pacote salvo.' : 'Pacote cadastrado.')
      onSaved(o)
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title={offer ? `Editar ${offer.name}` : 'Novo pacote de correções'}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void submit()}>
            {offer ? 'Salvar pacote' : 'Cadastrar pacote'}
          </Button>
        </>
      }
    >
      <div className="stack">
        {offer && <p className="notice">Mudar a oferta vale para lançamentos novos. Pacotes já lançados mantêm correções, validade e preço da época.</p>}
        <FormGrid>
          <Field label="Nome" required error={errors.name}>
            <input className="input" value={f.name} maxLength={80} onChange={(e) => set({ name: e.target.value })} />
          </Field>
          <Field label="Correções" required error={errors.corrections} hint="1 correção = 1 texto de aluno corrigido pela IA.">
            <input className="input" inputMode="numeric" value={f.corrections} onChange={(e) => set({ corrections: digits(e.target.value) })} />
          </Field>
          <Field label="Validade (meses)" required error={errors.validity} hint="Contada a partir do lançamento.">
            <input className="input" inputMode="numeric" value={f.validity} onChange={(e) => set({ validity: digits(e.target.value) })} />
          </Field>
          <Field label="Preço (R$)" error={errors.price} hint="Vazio = a definir.">
            <input className="input" inputMode="decimal" placeholder="0,00" value={f.price} onChange={(e) => set({ price: e.target.value })} />
          </Field>
          <fieldset className="field field--wide fieldset-plain">
            <legend className="field__label">Cobre</legend>
            <span className="field__hint">Marque as duas para um saldo único entre elas; uma só para vender a parte separada.</span>
            {CHARGED_PARTS.map((p) => (
              <label key={p.key} className="check">
                <input
                  type="checkbox"
                  checked={f.scope.includes(p.key)}
                  onChange={(e) => set({ scope: e.target.checked ? [...f.scope, p.key] : f.scope.filter((x) => x !== p.key) })}
                />
                <span>{p.label}</span>
              </label>
            ))}
            {errors.scope && (
              <span className="field__error" role="alert">
                {errors.scope}
              </span>
            )}
          </fieldset>
          <label className="check">
            <input type="checkbox" checked={f.active} onChange={(e) => set({ active: e.target.checked })} />
            <span>Ativo (aparece em &quot;Lançar pacote&quot;)</span>
          </label>
        </FormGrid>
      </div>
    </Modal>
  )
}
