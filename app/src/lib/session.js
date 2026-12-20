const ROLE_LABEL = {
  professor: 'Professor',
  coordenador: 'Coordenador',
  diretor: 'Diretor',
  administrador: 'Administrador',
  aluno: 'Aluno',
  responsavel: 'Responsável',
}

/** Nome do papel no rodapé do menu. Papel desconhecido fica vazio. */
export function roleLabel(role) {
  return ROLE_LABEL[role] ?? ''
}

/** Títulos que acompanham o nome no diretório ("Prof. Ana Silva"). */
const TITULOS = /^(prof\.?|profa\.?|professor|professora|coord\.?|coordenador|coordenadora|dir\.?|dira\.?|diretor|diretora)$/i

/**
 * Nome curto para a saudação: o primeiro nome, mantendo o título se o
 * diretório já o trouxer ("Prof. Ana Silva" → "Prof. Ana").
 */
export function greetingName(fullName = '') {
  const parts = String(fullName ?? '').trim().split(/\s+/).filter(Boolean)
  if (parts.length === 0) return ''
  if (TITULOS.test(parts[0]) && parts.length > 1) return `${parts[0]} ${parts[1]}`
  return parts[0]
}

/** Iniciais do avatar quando não há foto, ignorando o título. */
export function initials(name) {
  const parts = String(name ?? '').trim().split(/\s+/).filter(Boolean)
  const names = parts.length > 1 && TITULOS.test(parts[0]) ? parts.slice(1) : parts
  if (names.length === 0) return ''
  if (names.length === 1) return names[0].slice(0, 1).toLocaleUpperCase('pt-BR')
  return `${names[0].slice(0, 1)}${names[names.length - 1].slice(0, 1)}`.toLocaleUpperCase('pt-BR')
}
