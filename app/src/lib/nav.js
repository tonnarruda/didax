/**
 * Menu da casca por papel e módulo. A ordem e os itens seguem o legado.
 */

const teacher = [
  { id: 'inicio', to: '/', label: 'Início' },
  { id: 'planos', to: '/planos', label: 'Planos de Aula' },
  { id: 'avaliacoes', to: '/avaliacoes', label: 'Avaliações' },
  { id: 'banco', to: '/banco-de-questoes', label: 'Banco de Questões' },
  { id: 'materiais', to: '/materiais', label: 'Materiais', module: 'gestao' },
  { id: 'letramento', to: '/letramento', label: 'Letramento', module: 'fluencia' },
  { id: 'turmas', to: '/turmas', label: 'Turmas' },
  { id: 'alunos', to: '/alunos', label: 'Alunos', roles: ['administrador'] },
  { id: 'professores', to: '/professores', label: 'Professores', roles: ['administrador'] },
  { id: 'correcoes', to: '/correcoes', label: 'Correções' },
  { id: 'relatorios', to: '/relatorios', label: 'Relatórios' },
  { id: 'diagnostico', to: '/diagnostico', label: 'Diagnóstico', module: 'gestao' },
  { id: 'gestao', to: '/gestao', label: 'Gestão', roles: ['administrador'] },
  { id: 'intervencoes', to: '/intervencoes', label: 'Intervenções', module: 'gestao' },
  { id: 'biblioteca', to: '/biblioteca', label: 'Biblioteca' },
  { id: 'calendario', to: '/calendario', label: 'Calendário' },
  { id: 'historico', to: '/historico', label: 'Histórico', roles: ['administrador'] },
  { id: 'configuracoes', to: '/configuracoes', label: 'Configurações' },
]

const coordinator = [
  { id: 'inicio', to: '/', label: 'Início' },
  { id: 'planos', to: '/planos', label: 'Planos de Aula' },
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
  { id: 'intervencoes', to: '/intervencoes', label: 'Intervenções', module: 'gestao' },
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
  { id: 'planos', to: '/planos', label: 'Planos de Aula' },
  { id: 'letramento', to: '/letramento', label: 'Letramento', module: 'fluencia' },
  { id: 'relatorios', to: '/relatorios', label: 'Relatórios' },
  { id: 'diagnostico', to: '/diagnostico', label: 'Diagnóstico', module: 'gestao' },
  { id: 'gestao', to: '/gestao', label: 'Gestão' },
  { id: 'intervencoes', to: '/intervencoes', label: 'Intervenções', module: 'gestao' },
  { id: 'calendario', to: '/calendario', label: 'Calendário' },
  { id: 'historico', to: '/historico', label: 'Histórico' },
  { id: 'configuracoes', to: '/configuracoes', label: 'Configurações' },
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
  { id: 'inicio', to: '/', label: 'Portal' },
  { id: 'configuracoes', to: '/configuracoes', label: 'Configurações' },
]

const byRole = {
  professor: teacher,
  coordenador: coordinator,
  diretor: director,
  administrador: teacher,
  aluno: student,
  responsavel: guardian,
}

export function menuFor({ role, modules = [] } = {}) {
  const enabled = new Set(modules)
  const source = byRole[role] ?? []
  return source.filter((item) => {
    if (item.module && !enabled.has(item.module)) return false
    if (item.roles && !item.roles.includes(role)) return false
    return true
  })
}

export const supportViews = [
  { id: 'professor', label: 'Professor' },
  { id: 'coordenador', label: 'Coordenador' },
  { id: 'diretor', label: 'Diretor' },
]

export function supportMenu(modules = [], view = 'professor') {
  const role = supportViews.some((item) => item.id === view) ? view : 'professor'
  return menuFor({ role, modules })
}
