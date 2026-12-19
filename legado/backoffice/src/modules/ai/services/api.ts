import { http } from '@/services/http'
import type {
  AICatalog,
  AIDashboard,
  CalibrationReport,
  ModelPrice,
  NewPriceRequest,
  PricesResponse,
  RouteAssignment,
  RoutesResponse,
  RouteTable,
  WeightsResponse,
  WeightTable,
} from '../types'

/** Chamadas do módulo IA. */
export const aiApi = {
  catalog: () => http.get<AICatalog>('/ai/catalog'),
  /** Uso real dos últimos 30 dias (permissão dashboard). */
  dashboard: () => http.get<AIDashboard>('/dashboard'),
  weights: () => http.get<WeightsResponse>('/credits/weights'),
  /** Grava nova versão da tabela inteira. 409 se outra versão foi gravada antes. */
  saveWeights: (baseVersion: string, weights: Record<string, number>, note: string) =>
    http.post<WeightTable>('/credits/weights', { base_version: baseVersion, weights, note }),
  calibration: (months = 3) => http.get<CalibrationReport>('/credits/calibration', { months }),
  /** Preços vigentes e histórico de versões (DIDAX-RF-001). */
  prices: () => http.get<PricesResponse>('/ai/prices'),
  /** Cadastra uma versão de preço; vale da vigência em diante. */
  addPrice: (req: NewPriceRequest) => http.post<ModelPrice>('/ai/prices', req),
  /** Provedor e modelo de cada funcionalidade (DIDAX-RF-001). */
  routes: () => http.get<RoutesResponse>('/ai/routes'),
  /** Grava a tabela INTEIRA: tarefa fora da lista volta ao padrão. 409 se a base não é a vigente. */
  saveRoutes: (baseVersion: number, routes: RouteAssignment[], note: string) =>
    http.put<RouteTable>('/ai/routes', { base_version: baseVersion, routes, note }),
}
