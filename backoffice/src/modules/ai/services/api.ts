import { http } from '@/services/http'
import type { AICatalog, AIDashboard, CalibrationReport, WeightsResponse, WeightTable } from '../types'

/** Chamadas do módulo IA. Leitura do catálogo; escrita só nos pesos de crédito. */
export const aiApi = {
  catalog: () => http.get<AICatalog>('/ai/catalog'),
  /** Uso real dos últimos 30 dias (permissão dashboard). */
  dashboard: () => http.get<AIDashboard>('/dashboard'),
  weights: () => http.get<WeightsResponse>('/credits/weights'),
  /** Grava nova versão da tabela inteira. 409 se outra versão foi gravada antes. */
  saveWeights: (baseVersion: string, weights: Record<string, number>, note: string) =>
    http.post<WeightTable>('/credits/weights', { base_version: baseVersion, weights, note }),
  calibration: (months = 3) => http.get<CalibrationReport>('/credits/calibration', { months }),
}
