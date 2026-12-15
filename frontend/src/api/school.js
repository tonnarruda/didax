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

/** Cria turma (direção e coordenação, SPEC-003 FR-41). */
export const createClassGroup = (api, body) => api.post('/schools/current/class-groups', body)

/** {name?, shift?, status?}: arquivar e desarquivar só a direção (FR-47). */
export const updateClassGroup = (api, id, patch) => api.patch(`/schools/current/class-groups/${encodeURIComponent(id)}`, patch)

/** Substitui as disciplinas ativas (FR-46). */
export const replaceSubjects = (api, id, subjects) =>
  api.put(`/schools/current/class-groups/${encodeURIComponent(id)}/subjects`, { subjects })
