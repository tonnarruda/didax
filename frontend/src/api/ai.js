// IA pedagógica e créditos (SPEC-004).

/** Carteira: completa para coordenação e direção, {period, available} para o professor (FR-59). */
export const wallet = (api, opts) => api.get('/ai/wallet', opts)

/** Planos do mais novo para o mais velho, sem conteúdo (FR-75). */
export const listPlans = (api, query, opts) => api.get('/ai/lesson-plans', { query, ...opts })
