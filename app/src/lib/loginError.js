/** Mensagem da tela de login pelo código da API. */
export function loginErrorMessage(err) {
  switch (err?.code) {
    case 'unauthenticated':
      return 'Login ou senha incorretos.'
    case 'account_disabled':
      return 'Sua conta está desativada. Procure a escola.'
    case 'school_suspended':
      return 'O acesso da sua escola está desativado no momento. Procure a escola.'
    case 'validation_failed':
      return 'Informe o login e a senha.'
    default:
      return err?.message || 'Não foi possível entrar. Tente novamente.'
  }
}

/** Aviso da sessão derrubada. Um 401 seguinte não apaga o motivo do 403. */
export function sessionDropNotice(err, currentNotice = '') {
  if (err?.status === 403) return loginErrorMessage(err)
  if (err?.status === 401) return currentNotice
  return currentNotice
}
