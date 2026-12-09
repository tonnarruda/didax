/**
 * Mensagem da tela de login por código de erro da API. O texto genérico do
 * cliente ("Sua sessão expirou") não serve aqui: quem está no login não tinha
 * sessão (SPEC-015 US-04, SC-03).
 */
export function loginErrorMessage(err) {
  switch (err?.code) {
    case 'unauthenticated':
      return 'Login ou senha incorretos.'
    case 'account_disabled':
      return 'Sua conta está desativada. Procure a escola.'
    case 'school_suspended':
      return 'O acesso da sua escola está desativado no momento. Procure a escola.'
    case 'guardian_portal_unavailable':
      return 'O portal dos responsáveis não está disponível para esta escola. Procure a escola.'
    case 'rate_limited':
      return 'Muitas tentativas com senha errada. Aguarde alguns minutos e tente de novo.'
    case 'validation_failed':
      return 'Informe o login e a senha.'
    default:
      return err?.userMessage || 'Não foi possível entrar. Tente novamente.'
  }
}
