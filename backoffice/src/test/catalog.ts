import type { CatalogItem, ModuleCatalog } from '@/api/modules'

/** O catálogo do backend (school.Catalog), para os testes. */
export const CATALOG: CatalogItem[] = [
  { key: 'planejamento', group: 'core', label: 'Planos de aula', description: 'Planos de aula com IA.', requires: null },
  { key: 'avaliacoes', group: 'core', label: 'Questões e avaliações', description: 'Banco de questões e avaliações com IA.', requires: null },
  { key: 'correcao', group: 'core', label: 'Correção de provas', description: 'Caderno com QR, bolhas e discursivas.', requires: ['avaliacoes'] },
  { key: 'paineis', group: 'core', label: 'Painéis e relatórios', description: 'Painéis da coordenação e da direção.', requires: null },
  { key: 'diagnostico', group: 'gestao', label: 'Diagnóstico BNCC', description: 'Diagnóstico por habilidade.', requires: ['correcao'] },
  { key: 'intervencoes', group: 'gestao', label: 'Intervenções e recuperação', description: 'Intervenções e recuperação.', requires: ['diagnostico'] },
  { key: 'materiais', group: 'gestao', label: 'Materiais', description: 'Slides e fichas com IA.', requires: null },
  { key: 'quiz_ao_vivo', group: 'gestao', label: 'Quiz ao vivo', description: 'Quiz ao vivo com telão.', requires: null },
  { key: 'familia_boletim', group: 'gestao', label: 'Família e boletim', description: 'Portal, frequência e boletim.', requires: null },
  { key: 'producao_textual', group: 'letramento', label: 'Produção textual', description: 'Produção textual.', requires: null },
  { key: 'redacao_enem', group: 'letramento', label: 'Redação ENEM', description: 'Redação na matriz ENEM.', requires: null },
  { key: 'fluencia_leitora', group: 'letramento', label: 'Fluência leitora', description: 'Leitura em voz alta.', requires: null },
]

export const CATALOG_RESPONSE: ModuleCatalog = {
  catalog: CATALOG,
  groups: [
    { key: 'core', label: 'Core' },
    { key: 'gestao', label: 'Gestão' },
    { key: 'letramento', label: 'Letramento' },
  ],
}

export const CORE = ['planejamento', 'avaliacoes', 'correcao', 'paineis']
export const GESTAO = ['diagnostico', 'intervencoes', 'materiais', 'quiz_ao_vivo', 'familia_boletim']
export const LETRAMENTO = ['producao_textual', 'redacao_enem', 'fluencia_leitora']
