// Acesso do aluno da turma: a conta nasce quando o professor ou a coordenação
// adiciona o aluno, e o aluno entra pelo link de convite (cria a senha).

/** Selo e ação de cada situação. Sem `access` (resposta antiga), nada aparece. */
export function accessInfo(access) {
  switch (access) {
    case 'none':
      return { label: 'Sem acesso', tone: 'warn', action: 'Criar acesso' }
    case 'pending':
      return { label: 'Ainda não entrou', tone: 'muted', action: 'Gerar novo link' }
    case 'active':
      return { label: null, tone: null, action: 'Redefinir senha' }
    case 'disabled':
      return { label: 'Acesso desativado', tone: 'muted', action: null }
    default:
      return { label: null, tone: null, action: null }
  }
}

/** Data do convite em "dd/mm/aaaa". */
export function inviteUntil(iso) {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleDateString('pt-BR')
}

/**
 * Mensagem pronta para mandar ao aluno ou ao responsável (WhatsApp, e-mail):
 * quem é, o usuário de acesso e o link para criar a senha.
 */
export function inviteMessage(invite) {
  const until = inviteUntil(invite.expires_at)
  return [
    `Olá! Este é o acesso de ${invite.name} ao Didax.`,
    `Usuário: ${invite.login}`,
    `Crie a senha por este link${until ? ` (vale até ${until})` : ''}:`,
    invite.link,
  ].join('\n')
}

/** Várias mensagens de convite, separadas por linha em branco. */
export function invitesText(invites) {
  return invites.map(inviteMessage).join('\n\n')
}

function csvCell(v) {
  const s = String(v ?? '')
  return /[;"\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
}

/**
 * Planilha dos convites (separador ";", o que o Excel em português abre
 * direto): aluno, usuário, link e validade.
 */
export function invitesCSV(invites) {
  const rows = [['Aluno', 'Usuário', 'Link para criar a senha', 'Vale até']]
  for (const inv of invites) rows.push([inv.name, inv.login, inv.link, inviteUntil(inv.expires_at)])
  return '﻿' + rows.map((r) => r.map(csvCell).join(';')).join('\r\n')
}
