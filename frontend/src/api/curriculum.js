// Catálogo curricular (SPEC-001): séries e matriz.

export const gradeLevels = (api, opts) => api.get('/curriculum/grade-levels', opts)

export const gradeSubjects = (api, gradeLevelId, opts) =>
  api.get(`/curriculum/grade-levels/${encodeURIComponent(gradeLevelId)}/subjects`, opts)
