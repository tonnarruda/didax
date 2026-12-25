/**
 * Dados de alunos (F4-03, LGPD): textos e a conferência da confirmação, igual
 * à do servidor (sem diferenciar maiúsculas, acentos nem espaços extras).
 */

export function foldName(s = '') {
  return s.trim().replace(/\s+/g, ' ').toLowerCase().normalize('NFD').replace(/[̀-ͯ]/g, '')
}

export function confirmMatches(typed, name) {
  const n = foldName(name)
  return n !== '' && foldName(typed) === n
}

export function isAnonymized(name = '') {
  return name.startsWith('Aluno removido ')
}

export const FATE_LABEL = { erased: 'Apagado', aliased: 'Mantido sob o código anônimo' }

/** O que a anonimização faz, em duas listas, a partir do catálogo. */
export function erasurePlan(catalog) {
  const kept = []
  const erased = []
  for (const c of catalog?.categories ?? []) (c.on_erasure === 'aliased' ? kept : erased).push(c.name)
  return { kept, erased }
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

// Vínculos com responsáveis (F4-02) apagados junto: só aparece quando havia.
const guardians = (r) => (r.guardian_links ? `; ${plural(r.guardian_links, 'vínculo com responsável apagado', 'vínculos com responsáveis apagados')}` : '')

/** Resumo do que a operação fez, para a mensagem de sucesso. */
export function erasureSummary(result) {
  if (!result) return ''
  const r = result.report ?? {}
  if (result.mode === 'deleted') {
    return `Cadastro excluído: o aluno saiu de ${plural(r.classes ?? 0, 'turma', 'turmas')}${r.account ? ' e a conta de acesso foi apagada' : ''}${guardians(r)}.`
  }
  const parts = [
    plural(r.submissions ?? 0, 'correção', 'correções'),
    plural((r.fluency ?? 0) + (r.readings ?? 0), 'leitura', 'leituras'),
    ...(r.writings ? [plural(r.writings, 'redação', 'redações')] : []),
    plural(r.results ?? 0, 'boletim', 'boletins'),
    plural(r.files_deleted ?? 0, 'arquivo apagado', 'arquivos apagados'),
  ]
  const failed = r.files_failed ? ` ${plural(r.files_failed, 'arquivo não pôde ser apagado agora e fica', 'arquivos não puderam ser apagados agora e ficam')} para a limpeza automática.` : ''
  return `Aluno anonimizado como “${result.alias}”: ${parts.join(', ')}${r.account ? '; conta de acesso apagada' : ''}${guardians(r)}.${failed}`
}
