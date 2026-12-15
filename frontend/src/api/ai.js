// IA pedagógica e créditos (SPEC-004).

/** Carteira: completa para coordenação e direção, {period, available} para o professor (FR-59). */
export const wallet = (api, opts) => api.get('/ai/wallet', opts)

/** Planos do mais novo para o mais velho, sem conteúdo (FR-75). */
export const listPlans = (api, query, opts) => api.get('/ai/lesson-plans', { query, ...opts })

/** Plano completo; fora do que a pessoa vê → 404 (FR-75). */
export const getPlan = (api, id, opts) => api.get(`/ai/lesson-plans/${encodeURIComponent(id)}`, opts)

/** Edição do autor com a versão conferida (FR-76): 409 se mudou em outro lugar. */
export const updatePlan = (api, id, body) => api.patch(`/ai/lesson-plans/${encodeURIComponent(id)}`, body)

export const deletePlan = (api, id) => api.del(`/ai/lesson-plans/${encodeURIComponent(id)}`)

/** Habilidades BNCC da série e disciplina da turma (FR-67): busca por texto ou pelos códigos. */
export const searchSkills = (api, query, opts) => api.get('/ai/bncc-skills', { query, ...opts })
