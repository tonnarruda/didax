// Escola, anos letivos e turmas (SPEC-003). A escola vai no X-School-Id pelo cliente.

/** Turmas: o professor recebe só as suas, com as suas disciplinas (FR-44). */
export const listClassGroups = (api, query, opts) => api.get('/schools/current/class-groups', { query, ...opts })

export const getClassGroup = (api, id, opts) => api.get(`/schools/current/class-groups/${encodeURIComponent(id)}`, opts)

export const currentSchool = (api, opts) => api.get('/schools/current', opts)

/** {name?, document?} (só a direção, SPEC-003 FR-37). */
export const updateSchool = (api, patch) => api.patch('/schools/current', patch)

export const listYears = (api, opts) => api.get('/schools/current/academic-years', opts)

export const createYear = (api, year) => api.post('/schools/current/academic-years', { year })

export const activateYear = (api, id) => api.post(`/schools/current/academic-years/${encodeURIComponent(id)}/activate`)

export const closeYear = (api, id) => api.post(`/schools/current/academic-years/${encodeURIComponent(id)}/close`)
