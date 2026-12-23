import { http } from '@/services/http'

/**
 * Pacotes de correções do Letramento (DIDAX-COM-002): catálogo de ofertas,
 * custo medido por correção e pacotes lançados para a escola. Espelha o JSON
 * de backend/internal/httpapi/backoffice_ai_provider.go. 1 correção = 1 texto
 * de aluno corrigido pela IA (transcrição da foto inclusa); gerar tema não
 * consome.
 */

/** Oferta do catálogo. price_cents 0 = preço ainda não definido. */
export interface PackOffer {
  id: string
  name: string
  corrections: number
  validity_months: number
  price_cents: number
  /** Partes que o pacote cobre, com saldo único entre elas (DIDAX-COM-004). Vazio = produção textual e ENEM. */
  scope: string[] | null
  active: boolean
  created_at: string
  updated_at: string
}

export type PackOfferInput = Pick<PackOffer, 'name' | 'corrections' | 'validity_months' | 'price_cents' | 'scope' | 'active'>

/**
 * GET /literacy/pack-cost: custo de toda a IA do Letramento (temas +
 * transcrição + correção) nos últimos 90 dias ÷ correções consumidas.
 */
export interface PackCost {
  from: string
  to: string
  corrections: number
  cost_micro_usd: number
  cost_cents: number
  /** Centavos de real por correção (fracionário). */
  per_correction_cents: number
  /** Parte do custo que veio da geração de temas. */
  themes_cost_micro_usd: number
  brl_per_usd_cents: number
  /** Margem alvo (Configurações › Rentabilidade, DIDAX-COM-005 §7.3). */
  target_margin_pct?: number
  /** Preço mínimo por correção para a margem alvo: custo ÷ (1 − margem). */
  min_per_correction_cents?: number
  /** Preço mínimo e margem de cada pacote do catálogo. */
  offers?: OfferPricing[]
}

export interface OfferPricing {
  id: string
  name: string
  corrections: number
  price_cents: number
  min_price_cents: number
  /** null sem preço cadastrado ou sem custo medido. */
  margin_pct: number | null
  below_target: boolean
}

/** Pacote lançado para a escola. */
export interface LiteracyPack {
  id: string
  offer_id: string
  name: string
  corrections: number
  used: number
  remaining: number
  price_cents: number
  scope: string[] | null
  starts_at: string
  expires_at: string
  expired: boolean
  note: string
  created_by: string
}

/** GET /schools/{id}/literacy-packs. */
export interface SchoolPacks {
  /** Correções restantes somando os pacotes válidos. */
  remaining: number
  next_expiry: string | null
  /** Quanto vence na próxima data de validade. */
  next_expiry_remaining: number
  packs: LiteracyPack[]
  /** Saldo de cada parte; pacote das duas conta nas duas, então não somam o total. */
  by_part?: Record<string, number>
  used_this_month: number
}

const enc = encodeURIComponent

export const literacyApi = {
  offers: () => http.get<{ offers: PackOffer[] }>('/literacy/pack-offers').then((r) => r.offers ?? []),
  createOffer: (body: PackOfferInput) => http.post<PackOffer>('/literacy/pack-offers', body),
  updateOffer: (id: string, body: PackOfferInput) => http.put<PackOffer>(`/literacy/pack-offers/${enc(id)}`, body),
  packCost: () => http.get<PackCost>('/literacy/pack-cost'),
  schoolPacks: (schoolId: string) => http.get<SchoolPacks>(`/schools/${enc(schoolId)}/literacy-packs`),
  grantPack: (schoolId: string, offerId: string, note: string) => http.post<LiteracyPack>(`/schools/${enc(schoolId)}/literacy-packs`, { offer_id: offerId, note }),
}
