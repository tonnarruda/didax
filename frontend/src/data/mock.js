import { interventionsOn, LETRAMENTO, Module } from '../lib/modules.js'
import {
  IconAssessment,
  IconBrain,
  IconCalendar,
  IconHistory,
  IconClasses,
  IconCorrections,
  IconDocRecent,
  IconHome,
  IconLessonPlan,
  IconLibrary,
  IconMaterials,
  IconBookText,
  IconProvaRecent,
  IconQuestionBank,
  IconReports,
  IconSettings,
  IconStudents,
  IconTeachers,
  IconSlidesRecent,
  IconTarget,
  IconTrendUp,
  IconTypeAssessment,
  IconTypeMaterial,
  IconTypePlan,
} from '../components/icons/Icons.jsx'

export const professor = {
  nome: 'Prof. Ana',
  nomeCompleto: 'Prof. Ana Silva',
  avatar:
    'https://images.unsplash.com/photo-1594744803329-e58b31de8bf5?w=160&h=160&fit=crop&crop=faces',
  notificacoes: 3,
}

export const coordinator = {
  nome: 'Coord. Célia',
  nomeCompleto: 'Coord. Célia Mendes',
  avatar:
    'https://images.unsplash.com/photo-1573496359142-b8d87734a5a2?w=160&h=160&fit=crop&crop=faces',
}

export const student = {
  nome: 'Maria',
  nomeCompleto: 'Maria Silva',
  avatar:
    'https://images.unsplash.com/photo-1438761681033-6461ffad8d80?w=160&h=160&fit=crop&crop=faces',
}

/* --- 6.2 Menu lateral ------------------------------------------------- */
// Item com `module` só aparece com o módulo ligado na escola (SPEC-022 MD-32).
export const menu = [
  { id: 'inicio', to: '/', label: 'Início', Icon: IconHome },
  { id: 'planos', to: '/planos', label: 'Planos de Aula', Icon: IconLessonPlan, module: Module.planejamento },
  { id: 'avaliacoes', to: '/avaliacoes', label: 'Avaliações', Icon: IconAssessment, module: Module.avaliacoes },
  { id: 'banco', to: '/banco-de-questoes', label: 'Banco de Questões', Icon: IconQuestionBank, module: Module.avaliacoes },
  { id: 'materiais', to: '/materiais', label: 'Materiais', Icon: IconMaterials, module: Module.materiais },
  // Letramento (SPEC-023): um item; Produção Textual, ENEM e Evolução ficam dentro do módulo.
  { id: 'letramento', to: '/letramento', label: 'Letramento', Icon: IconBookText, module: LETRAMENTO },
  { id: 'fluencia', to: '/fluencia', label: 'Fluência Leitora', Icon: IconBookText, module: Module.fluenciaLeitora },
  { id: 'turmas', to: '/turmas', label: 'Turmas', Icon: IconClasses },
  // Cadastro de alunos e convite de professor (SPEC-025): no menu do professor, só a administração.
  { id: 'alunos', to: '/alunos', label: 'Alunos', Icon: IconStudents, roles: ['administrador'] },
  { id: 'professores', to: '/professores', label: 'Professores', Icon: IconTeachers, roles: ['administrador'] },
  { id: 'correcoes', to: '/correcoes', label: 'Correções', Icon: IconCorrections, module: Module.correcao },
  { id: 'relatorios', to: '/relatorios', label: 'Relatórios', Icon: IconReports, module: Module.paineis },
  { id: 'diagnostico', to: '/diagnostico', label: 'Diagnóstico', Icon: IconTarget, module: Module.diagnostico },
  // Gestão (F4-05): no menu do professor, só a administração.
  { id: 'gestao', to: '/gestao', label: 'Gestão', Icon: IconReports, roles: ['administrador'], module: Module.paineis },
  { id: 'intervencoes', to: '/intervencoes', label: 'Intervenções', Icon: IconTrendUp, when: interventionsOn },
  { id: 'biblioteca', to: '/biblioteca', label: 'Biblioteca', Icon: IconLibrary, module: [Module.planejamento, Module.avaliacoes, Module.materiais] },
  { id: 'calendario', to: '/calendario', label: 'Calendário', Icon: IconCalendar },
  // Só a direção (administrador) vê no menu do professor (F0-06).
  { id: 'historico', to: '/historico', label: 'Histórico', Icon: IconHistory, roles: ['administrador'] },
  { id: 'configuracoes', to: '/configuracoes', label: 'Configurações', Icon: IconSettings },
]

export const coordinatorMenu = [
  { id: 'inicio', to: '/coordenador', label: 'Início', Icon: IconHome },
  { id: 'planos', to: '/coordenador/planos', label: 'Planos de Aula', Icon: IconLessonPlan, module: Module.planejamento },
  { id: 'avaliacoes', to: '/coordenador/avaliacoes', label: 'Avaliações', Icon: IconAssessment, module: Module.avaliacoes },
  { id: 'materiais', to: '/coordenador/materiais', label: 'Materiais', Icon: IconMaterials, module: Module.materiais },
  { id: 'turmas', to: '/coordenador/turmas', label: 'Turmas', Icon: IconClasses },
  { id: 'alunos', to: '/coordenador/alunos', label: 'Alunos', Icon: IconStudents },
  { id: 'professores', to: '/coordenador/professores', label: 'Professores', Icon: IconTeachers },
  { id: 'correcoes', to: '/coordenador/correcoes', label: 'Correções', Icon: IconCorrections, module: Module.correcao },
  { id: 'letramento', to: '/coordenador/letramento', label: 'Letramento', Icon: IconBookText, module: LETRAMENTO },
  { id: 'fluencia', to: '/coordenador/fluencia', label: 'Fluência Leitora', Icon: IconBookText, module: Module.fluenciaLeitora },
  { id: 'relatorios', to: '/coordenador/relatorios', label: 'Relatórios', Icon: IconReports, module: Module.paineis },
  { id: 'diagnostico', to: '/coordenador/diagnostico', label: 'Diagnóstico', Icon: IconTarget, module: Module.diagnostico },
  { id: 'gestao', to: '/coordenador/gestao', label: 'Gestão', Icon: IconReports, module: Module.paineis },
  { id: 'intervencoes', to: '/coordenador/intervencoes', label: 'Intervenções', Icon: IconTrendUp, when: interventionsOn },
  { id: 'biblioteca', to: '/coordenador/biblioteca', label: 'Biblioteca', Icon: IconLibrary, module: [Module.planejamento, Module.avaliacoes, Module.materiais] },
  { id: 'calendario', to: '/coordenador/calendario', label: 'Calendário', Icon: IconCalendar },
  { id: 'historico', to: '/coordenador/historico', label: 'Histórico', Icon: IconHistory },
  { id: 'configuracoes', to: '/coordenador/configuracoes', label: 'Configurações', Icon: IconSettings },
]

// Direção (F1-01): só leitura da escola inteira, sem criação de conteúdo.
export const directorMenu = [
  { id: 'inicio', to: '/diretor', label: 'Início', Icon: IconHome },
  { id: 'turmas', to: '/diretor/turmas', label: 'Turmas', Icon: IconClasses },
  { id: 'alunos', to: '/diretor/alunos', label: 'Alunos', Icon: IconStudents },
  { id: 'avaliacoes', to: '/diretor/avaliacoes', label: 'Avaliações', Icon: IconAssessment, module: Module.avaliacoes },
  { id: 'planos', to: '/diretor/planos', label: 'Planos de Aula', Icon: IconLessonPlan, module: Module.planejamento },
  { id: 'letramento', to: '/diretor/letramento', label: 'Letramento', Icon: IconBookText, module: LETRAMENTO },
  { id: 'fluencia', to: '/diretor/fluencia', label: 'Fluência Leitora', Icon: IconBookText, module: Module.fluenciaLeitora },
  { id: 'relatorios', to: '/diretor/relatorios', label: 'Relatórios', Icon: IconReports, module: Module.paineis },
  { id: 'diagnostico', to: '/diretor/diagnostico', label: 'Diagnóstico', Icon: IconTarget, module: Module.diagnostico },
  { id: 'gestao', to: '/diretor/gestao', label: 'Gestão', Icon: IconReports, module: Module.paineis },
  { id: 'intervencoes', to: '/diretor/intervencoes', label: 'Intervenções', Icon: IconTrendUp, when: interventionsOn },
  { id: 'calendario', to: '/diretor/calendario', label: 'Calendário', Icon: IconCalendar },
  { id: 'historico', to: '/diretor/historico', label: 'Histórico', Icon: IconHistory },
  { id: 'configuracoes', to: '/diretor/configuracoes', label: 'Configurações', Icon: IconSettings },
]

export const studentMenu = [
  { id: 'inicio', to: '/aluno', label: 'Início', Icon: IconHome },
  { id: 'turmas', to: '/aluno/turmas', label: 'Minhas turmas', Icon: IconClasses },
  { id: 'avaliacoes', to: '/aluno/avaliacoes', label: 'Avaliações', Icon: IconAssessment, module: Module.avaliacoes },
  { id: 'letramento', to: '/aluno/letramento', label: 'Letramento', Icon: IconBookText, module: LETRAMENTO },
  { id: 'fluencia', to: '/aluno/fluencia', label: 'Fluência Leitora', Icon: IconBookText, module: Module.fluenciaLeitora },
  { id: 'correcoes', to: '/aluno/correcoes', label: 'Minhas notas', Icon: IconCorrections, module: Module.correcao },
  { id: 'boletim', to: '/aluno/boletim', label: 'Boletim', Icon: IconReports, module: Module.familiaBoletim },
  { id: 'calendario', to: '/aluno/calendario', label: 'Calendário', Icon: IconCalendar },
  { id: 'configuracoes', to: '/aluno/configuracoes', label: 'Configurações', Icon: IconSettings },
]

/* --- 6.5 Ações rápidas ------------------------------------------------ */
export const acoesRapidas = [
  {
    id: 'criar-plano',
    label: ['Criar plano de aula', 'com IA'],
    Icon: IconTypePlan,
    tone: 'violet',
    module: Module.planejamento,
  },
  {
    id: 'gerar-avaliacao',
    label: ['Gerar avaliação', 'personalizada'],
    Icon: IconTypeAssessment,
    tone: 'teal',
    module: Module.avaliacoes,
  },
  {
    id: 'criar-slides',
    label: ['Criar slides', 'inteligentes'],
    Icon: IconTypeMaterial,
    tone: 'amber',
    // Slides são materiais (SPEC-022 MD-34).
    module: Module.materiais,
  },
  {
    id: 'explorar',
    label: ['Explorar', 'conteúdos'],
    Icon: IconBrain,
    tone: 'pink',
  },
]

/* --- 6.7 Próximos eventos --------------------------------------------- */
export const proximosEventos = [
  { id: 1, titulo: 'Aula - Idade Média', data: 'Amanhã', hora: '08:00' },
  { id: 2, titulo: 'Prova - Funções', data: '25/05', hora: '14:00' },
  {
    id: 3,
    titulo: 'Entrega - Trabalho em grupo',
    data: '27/05',
    hora: '23:59',
  },
]

/* --- 6.6 Conteúdo recente -------------------------------------------- */
export const recentes = [
  {
    id: 1,
    titulo: 'Plano de Aula - Revolução Francesa',
    disciplina: 'História',
    serie: '9º ano',
    quando: 'Hoje',
    Icon: IconDocRecent,
    tone: 'violet',
  },
  {
    id: 2,
    titulo: 'Prova - Equações do 2º Grau',
    disciplina: 'Matemática',
    serie: '9º ano',
    quando: 'Ontem',
    Icon: IconProvaRecent,
    tone: 'amber',
  },
  {
    id: 3,
    titulo: 'Slides - Fotossíntese',
    disciplina: 'Ciências',
    serie: '7º ano',
    quando: 'Ontem',
    Icon: IconSlidesRecent,
    tone: 'teal',
  },
]

/* --- 6.8 Analytics ---------------------------------------------------- */
export const analytics = {
  turma: '9º A',
  cards: [
    {
      id: 'desempenho',
      label: 'Desempenho médio',
      valor: '78%',
      rodape: '+8% esta semana',
      trend: 'up',
      serie: [4, 9, 6, 12, 10, 17, 14, 22, 28],
    },
    {
      id: 'risco',
      label: 'Alunos em risco',
      valor: '4',
      rodape: '-1 esta semana',
      trend: 'down',
      tone: 'negative',
      serie: [6, 11, 5, 14, 8, 16, 10, 18, 22],
    },
    {
      id: 'erros',
      label: 'Assuntos com mais erro',
      valor: 'Frações',
      rodape: '32% de erro',
      valorPequeno: true,
    },
    {
      id: 'evolucao',
      label: 'Evolução da turma',
      valor: '+12%',
      rodape: '+2% esta semana',
      trend: 'up',
      serie: [5, 10, 7, 13, 11, 18, 15, 23, 28],
    },
  ],
}

/* --- 6.9 Dica do Tuco ------------------------------------------------- */
export const dicaTuco = {
  titulo: 'Dica do Tuco',
  linhas: [
    'Percebi que sua turma 9º A teve mais dificuldade em Frações.',
    'Que tal gerar uma atividade de revisão personalizada com IA?',
  ],
  cta: 'Criar agora',
}
