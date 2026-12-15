// Autenticação e escola ativa (SPEC-002 FR-11..FR-18, FR-23..FR-24).
// Cada função recebe o cliente: o mesmo módulo serve a escola e o backoffice.

/** Login por e-mail ou usuário: {token, expiresIn, user, memberships}; grava o cookie de refresh. */
export const login = (api, loginOrEmail, password) => api.post('/auth/login', { login: loginOrEmail.trim(), password })

/** Renova pelo cookie: mesma resposta do login. 401 sem sessão válida. */
export const refresh = (api) => api.post('/auth/refresh')

/** Encerra a sessão do cookie (204 mesmo sem cookie). */
export const logout = (api) => api.post('/auth/logout')

export const me = (api) => api.get('/auth/me')

/** Confere o vínculo ACTIVE na escola: {schoolId, role}; 403 sem vínculo. */
export const selectSchool = (api, schoolId) => api.post('/auth/select-school', { schoolId })

export const changePassword = (api, currentPassword, newPassword) =>
  api.post('/auth/password', { currentPassword, newPassword })

/** Prévia pública do convite (escola, papel, usuário gerado). */
export const previewInvite = (api, token) => api.get(`/auth/invites/${encodeURIComponent(token)}`)

/** Aceita o convite definindo a senha: devolve a sessão, como o login. */
export const acceptInvite = (api, token, password, name) =>
  api.post(`/auth/invites/${encodeURIComponent(token)}/accept`, name ? { password, name } : { password })

/** Dados da escola ativa: nome e status (SPEC-003 FR-35). schoolId vai no X-School-Id pelo cliente. */
export const currentSchool = (api, schoolId) => api.get('/schools/current', { headers: { 'X-School-Id': schoolId } })
