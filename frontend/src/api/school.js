// Escola, anos letivos e turmas (SPEC-003). A escola vai no X-School-Id pelo cliente.

/** Turmas: o professor recebe só as suas, com as suas disciplinas (FR-44). */
export const listClassGroups = (api, query, opts) => api.get('/schools/current/class-groups', { query, ...opts })

export const getClassGroup = (api, id, opts) => api.get(`/schools/current/class-groups/${encodeURIComponent(id)}`, opts)

export const currentSchool = (api, opts) => api.get('/schools/current', opts)
