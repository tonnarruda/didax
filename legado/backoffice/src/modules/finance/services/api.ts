import { download, http } from '@/services/http'
import type { AISpend, Billing, CreditsOverview, FairUseReport, FxRate, FxRates, Topup } from '../types'

/**
 * Chamadas do módulo Financeiro. Nenhuma regra de cálculo mora aqui: custo,
 * câmbio e receita vêm prontos do backend (§5.1, "não criar segunda
 * implementação das regras").
 */
export const financeApi = {
  /** Gastos de IA do mês. period vazio = mês corrente; school vazio = todas. */
  aiSpend: (period?: string, school?: string) => http.get<AISpend>('/ai/spend', { period, school }),
  /** Saldo da conta Anthropic e aportes (permissão financeiro). */
  credits: () => http.get<CreditsOverview>('/credits'),
  addTopup: (amountUSD: number, note: string) => http.post<Topup>('/credits/topups', { amount_usd: amountUSD, note }),
  addBalanceCheck: (balanceUSD: number, note: string) => http.post<Topup>('/credits/balance-checks', { balance_usd: balanceUSD, note }),
  /** Mensalidades e totais (permissão comercial no backend). */
  billing: () => http.get<Billing>('/billing'),
  /** Cadastro de câmbio: cotação vigente e histórico (mais novo primeiro). */
  fxRates: () => http.get<FxRates>('/fx-rates'),
  /** Nova cotação; valid_from vazio = hoje. Vigência no passado é recusada. */
  addFxRate: (brlPerUSDCents: number, validFrom: string, note: string) =>
    http.post<FxRate>('/fx-rates', { brl_per_usd_cents: brlPerUSDCents, valid_from: validFrom, note }),
  fairUse: (period?: string) => http.get<FairUseReport>('/fair-use', { period }),
  setFairUseThreshold: (thresholdUSD: number) => http.put<FairUseReport>('/fair-use/threshold', { threshold_usd: thresholdUSD }),
  downloadFairUseCsv: (period: string) => download('/fair-use.csv', `uso-de-ia-${period}.csv`, { period }),
}
