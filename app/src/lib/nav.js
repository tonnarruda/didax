/**
 * Menu da casca por papel e módulo. Professor não vê crédito nem cadastro da escola.
 */

const teacher = [
  { id: 'inicio', to: '/', label: 'Início' },
  { id: 'planos', to: '/planos', label: 'Planos de aula' },
  { id: 'avaliacoes', to: '/avaliacoes', label: 'Avaliações' },
  { id: 'banco', to: '/banco-de-questoes', label: 'Banco de questões' },
  { id: 'materiais', to: '/materiais', label: 'Materiais', module: 'gestao' },
  { id: 'letramento', to: '/letramento', label: 'Letramento', module: 'fluencia' },
  { id: 'turmas', to: '/turmas', label: 'Turmas' },
  { id: 'correcoes', to: '/correcoes', label: 'Correções' },
  { id: 'relatorios', to: '/relatorios', label: 'Relatórios' },
  { id: 'diagnostico', to: '/diagnostico', label: 'Diagnóstico', module: 'gestao' },
  { id: 'biblioteca', to: '/biblioteca', label: 'Biblioteca' },
  { id: 'calendario', to: '/calendario', label: 'Calendário' },
  { id: 'configuracoes', to: '/configuracoes', label: 'Configurações' },
]

const coordinator = [
  { id: 'inicio', to: '/', label: 'Início' },
  { id: 'planos', to: '/planos', label: 'Planos de aula' },
  { id: 'avaliacoes', to: '/avaliacoes', label: 'Avaliações' },
  { id: 'materiais', to: '/materiais', label: 'Materiais', module: 'gestao' },
  { id: 'turmas', to: '/turmas', label: 'Turmas' },
  { id: 'alunos', to: '/alunos', label: 'Alunos' },
  { id: 'professores', to: '/professores', label: 'Professores' },
  { id: 'correcoes', to: '/correcoes', label: 'Correções' },
  { id: 'letramento', to: '/letramento', label: 'Letramento', module: 'fluencia' },
  { id: 'relatorios', to: '/relatorios', label: 'Relatórios' },
  { id: 'diagnostico', to: '/diagnostico', label: 'Diagnóstico', module: 'gestao' },
  { id: 'gestao', to: '/gestao', label: 'Gestão' },
  { id: 'biblioteca', to: '/biblioteca', label: 'Biblioteca' },
  { id: 'calendario', to: '/calendario', label: 'Calendário' },
  { id: 'historico', to: '/historico', label: 'Histórico' },
  { id: 'configuracoes', to: '/configuracoes', label: 'Configurações' },
]

const director = [
  { id: 'inicio', to: '/', label: 'Início' },
  { id: 'turmas', to: '/turmas', label: 'Turmas' },
  { id: 'alunos', to: '/alunos', label: 'Alunos' },
  { id: 'avaliacoes', to: '/avaliacoes', label: 'Avaliações' },
  { id: 'planos', to: '/planos', label: 'Planos de aula' },
  { id: 'letramento', to: '/letramento', label: 'Letramento', module: 'fluencia' },
  { id: 'relatorios', to: '/relatorios', label: 'Relatórios' },
  { id: 'diagnostico', to: '/diagnostico', label: 'Diagnóstico', module: 'gestao' },
  { id: 'gestao', to: '/gestao', label: 'Gestão' },
  { id: 'calendario', to: '/calendario', label: 'Calendário' },
  { id: 'historico', to: '/historico', label: 'Histórico' },
  { id: 'configuracoes', to: '/configuracoes', label: 'Configurações' },
]

const admin = [
  ...coordinator,
  { id: 'alunos', to: '/alunos', label: 'Alunos' },
]

const student = [
  { id: 'inicio', to: '/', label: 'Início' },
  { id: 'turmas', to: '/turmas', label: 'Minhas turmas' },
  { id: 'avaliacoes', to: '/avaliacoes', label: 'Avaliações' },
  { id: 'letramento', to: '/letramento', label: 'Letramento', module: 'fluencia' },
  { id: 'correcoes', to: '/correcoes', label: 'Minhas notas' },
  { id: 'boletim', to: '/boletim', label: 'Boletim', module: 'gestao' },
  { id: 'calendario', to: '/calendario', label: 'Calendário' },
  { id: 'configuracoes', to: '/configuracoes', label: 'Configurações' },
]

const guardian = [
  { id: 'inicio', to: '/', label: 'Início' },
  { id: 'configuracoes', to: '/configuracoes', label: 'Configurações' },
]

const byRole = {
  professor: teacher,
  coordenador: coordinator,
  diretor: director,
  administrador: uniqueById([
    ...teacher.filter((item) => item.id !== 'inicio'),
    { id: 'inicio', to: '/', label: 'Início' },
    { id: 'alunos', to: '/alunos', label: 'Alunos' },
    { id: 'professores', to: '/professores', label: 'Professores' },
    { id: 'gestao', to: '/gestao', label: 'Gestão' },
    { id: 'historico', to: '/historico', label: 'Histórico' },
  ]),
  aluno: student,
  responsavel: guardian,
}

function uniqueById(items) {
  const seen = new Set()
  const out = []
  for (const item of items) {
    if (seen.has(item.id)) continue
    seen.add(item.id)
    out.push(item)
  }
  return out.sort((a, b) => orderOf(a.id) - orderOf(b.id))
}

function orderOf(id) {
  const order = ['inicio', 'planos', 'avaliacoes', 'banco', 'materiais', 'letramento', 'turmas', 'alunos', 'professores', 'correcoes', 'relatorios', 'diagnostico', 'gestao', 'biblioteca', 'calendario', 'historico', 'configuracoes']
  const idx = order.indexOf(id)
  return idx === -1 ? order.length : idx
}

export function menuFor({ role, modules = [] } = {}) {
  const enabled = new Set(modules)
  const source = byRole[role] ?? []
  return source.filter((item) => !item.module || enabled.has(item.module))
}

export const supportViews = [
  { id: 'professor', label: 'Professor' },
  { id: 'coordenador', label: 'Coordenador' },
  { id: 'diretor', label: 'Diretor' },
]
