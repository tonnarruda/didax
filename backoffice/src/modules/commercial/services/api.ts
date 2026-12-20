import { download, http, request } from '@/services/http'
import type { ItemList } from '@/types/api'
import type {
  AdjustmentBody,
  ApplyProposalBody,
  BillingResponse,
  ContractEditBody,
  ContractEditPlan,
  ContractView,
  EndBody,
  PaymentBody,
  PaymentPreviewItem,
  PriceTable,
  Proposal,
  ProposalInput,
  ProposalStatus,
  RegisterContractBody,
  RenewBody,
  SchoolOption,
} from '../types'

/**
 * Serviços de API do módulo Comercial. Toda regra (distribuição de pagamento,
 * prévia da edição, totais da proposta) é calculada pelo backend; aqui só
 * se chama a API.
 */
const school = (id: string) => `/schools/${encodeURIComponent(id)}`
const proposal = (id: string) => `/proposals/${encodeURIComponent(id)}`

export const commercialApi = {
  // Contratos e mensalidades
  billing: () => http.get<BillingResponse>('/billing'),
  contract: (schoolId: string) => http.get<ContractView>(`${school(schoolId)}/contract`),
  registerContract: (schoolId: string, body: RegisterContractBody) => http.post<ContractView>(`${school(schoolId)}/contract`, body),
  previewEdit: (schoolId: string, body: ContractEditBody) =>
    request<ContractEditPlan>(`${school(schoolId)}/contract`, { method: 'PUT', body, query: { preview: 1 } }),
  updateContract: (schoolId: string, body: ContractEditBody) => http.put<ContractView>(`${school(schoolId)}/contract`, body),
  renewContract: (schoolId: string, body: RenewBody) => http.post<ContractView>(`${school(schoolId)}/contract/renew`, body),
  endContract: (schoolId: string, body: EndBody) => http.post<ContractView>(`${school(schoolId)}/contract/end`, body),
  previewPayment: (schoolId: string, body: PaymentBody) => http.post<ItemList<PaymentPreviewItem>>(`${school(schoolId)}/payments/preview`, body),
  registerPayment: (schoolId: string, body: PaymentBody) => http.post<ContractView>(`${school(schoolId)}/payments`, body),
  reversePayment: (schoolId: string, entryId: string, ledgerVersion: number) =>
    http.post<ContractView>(`${school(schoolId)}/payments/${encodeURIComponent(entryId)}/reverse`, { ledger_version: ledgerVersion }),
  addAdjustment: (schoolId: string, chargeId: string, body: AdjustmentBody) =>
    http.post<ContractView>(`${school(schoolId)}/charges/${encodeURIComponent(chargeId)}/adjustments`, body),
  reverseAdjustment: (schoolId: string, entryId: string, ledgerVersion: number) =>
    http.post<ContractView>(`${school(schoolId)}/adjustments/${encodeURIComponent(entryId)}/reverse`, { ledger_version: ledgerVersion }),
  /** Extrato de créditos de IA do mês, em CSV. */
  downloadStatement: (schoolId: string, period: string) =>
    download(`${school(schoolId)}/credits/statement.csv`, `extrato-${schoolId}-${period}.csv`, { period }),

  // Tabela de preços e propostas
  priceTable: () => http.get<PriceTable>('/proposals/prices'),
  savePriceTable: (body: Omit<PriceTable, 'updated_at'>) => http.put<PriceTable>('/proposals/prices', body),
  proposals: () => http.get<{ proposals: Proposal[] }>('/proposals').then((d) => d.proposals ?? []),
  proposal: (id: string) => http.get<Proposal>(proposal(id)),
  createProposal: (body: ProposalInput) => http.post<Proposal>('/proposals', body),
  updateProposal: (id: string, version: number, body: ProposalInput) => http.put<Proposal>(proposal(id), { ...body, version }),
  setProposalStatus: (id: string, version: number, status: ProposalStatus) => http.post<Proposal>(`${proposal(id)}/status`, { version, status }),
  duplicateProposal: (id: string) => http.post<Proposal>(`${proposal(id)}/duplicate`),
  deleteProposal: (id: string) => http.del<null>(proposal(id)),
  downloadProposalPDF: (id: string) => download(`${proposal(id)}/pdf`, `proposta-didax-${id}.pdf`),
  applyProposal: (id: string, body: ApplyProposalBody) => http.post<ContractView>(`${proposal(id)}/apply`, body),
  /** Escolas para aplicar a proposta. Exige a permissão de Operação no backend. */
  schools: () => http.get<ItemList<SchoolOption>>('/schools').then((d) => d.items ?? []),
}
