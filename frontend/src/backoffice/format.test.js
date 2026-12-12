import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  agreementSummary,
  monthCostLabel,
  aiFeatureLabel,
  formatUSD,
  dayLabel,
  emptyProfile,
  expiresIn,
  formatCount,
  formatPercent,
  filterUsers,
  groupClasses,
  roleTabs,
  invitesCsv,
  maskCEP,
  maskCNPJ,
  maskPhone,
  profileFromSchool,
  inviteConfirm,
  profilePayload,
  schoolStatusConfirm,
  userStatusConfirm,
  suggestSchoolId,
  summarizeImport,
  validCNPJ,
  validSchoolId,
  validateProfile,
  formatUptime,
  modulesConfirm,
  parseTeacherLimit,
  teachersBreakdown,
  teachersLabel,
  teachersTone,
  fairUseFeatures,
  fairUseOver,
  parseFairUseUSD,
  MODULE_PACKAGES,
  calibrationSummary,
  okCost,
  projectedCredits,
  attentionItems,
  auditDetail,
  filterSchoolsByPlan,
  planCards,
  planLabel,
  planModules,
  planOf,
} from './format.js'
import {
  creditsPercent,
  creditsTone,
  entryDescription,
  formatCredits,
  grantConfirm,
  grantPayload,
  modeConfirm,
  parseUSD,
  periodLabel,
  signedCredits,
} from './format.js'

test('validSchoolId segue SC-01', () => {
  assert.equal(validSchoolId('sch_piloto'), true)
  assert.equal(validSchoolId('sch_colegio-x_2'), true)
  assert.equal(validSchoolId('piloto'), false)
  assert.equal(validSchoolId('sch_'), false)
  assert.equal(validSchoolId('sch_Piloto'), false)
  assert.equal(validSchoolId(`sch_${'a'.repeat(45)}`), false)
})

test('suggestSchoolId tira acento e espaço', () => {
  assert.equal(suggestSchoolId('Colégio São José'), 'sch_colegio-sao-jose')
  assert.equal(suggestSchoolId('  EMEF nº 12 '), 'sch_emef-n-12')
  assert.equal(suggestSchoolId(''), '')
  assert.equal(validSchoolId(suggestSchoolId('Escola ' + 'X'.repeat(80))), true)
})

test('filterUsers por texto, papel e status', () => {
  const users = [
    { name: 'Ana Souza', login: 'ana.souza.5a', role: 'aluno', status: 'pending' },
    { name: 'Márcia', login: 'marcia@escola.com', username: 'marcia.lima', role: 'professor', status: 'active' },
  ]
  assert.equal(filterUsers(users, { text: 'ANA' }).length, 1)
  assert.equal(filterUsers(users, { text: 'marcia.lima' })[0].name, 'Márcia')
  assert.equal(filterUsers(users, { text: 'escola.com' })[0].name, 'Márcia')
  assert.equal(filterUsers(users, { role: 'aluno', status: 'active' }).length, 0)
  assert.equal(filterUsers(users).length, 2)
})

test('invitesCsv tem BOM, ";" e escapa campos', () => {
  const csv = invitesCsv([
    { line: 2, role: 'aluno', name: 'Ana; "Bia"', login: 'ana.5a', outcome: 'criado', invite_link: 'https://x/convite#token=t' },
    { line: 3, role: 'professor', name: 'M', login: 'm@x.com', username: 'm.silva', outcome: 'existente' },
  ])
  assert.ok(csv.startsWith('﻿linha;papel;nome;login;situacao;link_convite;expira_em;usuario\r\n'))
  assert.ok(csv.includes('3;professor;M;m@x.com;existente;;;m.silva\r\n'))
  assert.ok(csv.includes('2;aluno;"Ana; ""Bia""";ana.5a;criado;https://x/convite#token=t;'))
  assert.ok(csv.includes('3;professor;M;m@x.com;existente;;'))
})

test('summarizeImport conta por situação', () => {
  const s = summarizeImport({
    users: [
      { outcome: 'criado', invite_link: 'a' },
      { outcome: 'criado', invite_link: 'b' },
      { outcome: 'existente' },
    ],
    classes: [{ outcome: 'criada' }],
    enrollments: 2,
  })
  assert.deepEqual(s.users, { criado: 2, existente: 1 })
  assert.deepEqual(s.classes, { criada: 1 })
  assert.equal(s.invites, 2)
  assert.equal(s.enrollments, 2)
})


test('validCNPJ confere dígitos verificadores', () => {
  assert.equal(validCNPJ('11.222.333/0001-81'), true)
  assert.equal(validCNPJ('11444777000161'), true)
  assert.equal(validCNPJ('11.222.333/0001-80'), false)
  assert.equal(validCNPJ('11111111111111'), false)
  assert.equal(validCNPJ('123'), false)
})

test('máscaras de CNPJ, CEP e telefone', () => {
  assert.equal(maskCNPJ('11222333000181'), '11.222.333/0001-81')
  assert.equal(maskCNPJ('112223'), '11.222.3')
  assert.equal(maskCEP('01310100'), '01310-100')
  assert.equal(maskPhone('11988887777'), '(11) 98888-7777')
  assert.equal(maskPhone('1133334444'), '(11) 3333-4444')
  assert.equal(maskPhone('11'), '(11')
})

const filled = () => ({
  ...emptyProfile(),
  id: 'sch_x',
  name: 'Colégio X',
  legal_name: 'Colégio X Ltda',
  cnpj: '11.222.333/0001-81',
  address: { cep: '01310-100', street: 'Av', number: '1', complement: '', district: 'B', city: 'SP', uf: 'SP' },
  contact: { name: 'Diretora', email: 'd@x.com', phone: '(11) 98888-7777' },
})

test('validateProfile aceita cadastro completo e aponta cada campo', () => {
  assert.deepEqual(validateProfile(filled(), { requireId: true }), {})
  const errors = validateProfile(emptyProfile(), { requireId: true })
  for (const key of ['id', 'name', 'legal_name', 'cnpj', 'cep', 'street', 'number', 'district', 'city', 'uf', 'contact_name', 'contact_email', 'contact_phone']) {
    assert.ok(errors[key], `sem erro para ${key}`)
  }
  assert.equal(validateProfile({ ...filled(), id: '' }).id, undefined, 'edição não exige ID')
})

test('profilePayload manda só dígitos e profileFromSchool aplica máscara', () => {
  const body = profilePayload(filled())
  assert.equal(body.cnpj, '11222333000181')
  assert.equal(body.address.cep, '01310100')
  assert.equal(body.contact.phone, '11988887777')
  const form = profileFromSchool({ id: 'sch_x', name: 'X', cnpj: '11222333000181', address: { cep: '01310100', uf: 'SP' }, contact: { phone: '1133334444' } })
  assert.equal(form.cnpj, '11.222.333/0001-81')
  assert.equal(form.address.cep, '01310-100')
  assert.equal(form.contact.phone, '(11) 3333-4444')
  assert.equal(form.address.street, '')
})

test('schoolStatusConfirm diz o impacto de desativar', () => {
  assert.deepEqual(schoolStatusConfirm({ name: 'Piloto', status: 'active', users: 120 }), {
    title: 'Desativar escola',
    message: '120 pessoas perdem o acesso a Piloto até você reativar. Quem estiver usando é desconectado em até 1 minuto.',
    confirmLabel: 'Desativar',
    tone: 'danger',
  })
  assert.match(schoolStatusConfirm({ name: 'P', status: 'active', users: 1 }).message, /^1 pessoa perde o acesso/)
  assert.match(schoolStatusConfirm({ name: 'P', status: 'active', users: 0 }).message, /^Ninguém da escola conseguirá entrar/)
  const back = schoolStatusConfirm({ name: 'P', status: 'suspended' })
  assert.equal(back.tone, 'primary')
  assert.equal(back.confirmLabel, 'Reativar')
})

test('confirmações de usuário', () => {
  assert.equal(inviteConfirm({ name: 'Ana', status: 'active' }).title, 'Gerar link de redefinição')
  assert.equal(inviteConfirm({ name: 'Ana', status: 'pending' }).title, 'Gerar convite')
  assert.equal(userStatusConfirm({ name: 'Ana', status: 'active' }).tone, 'danger')
  assert.equal(userStatusConfirm({ name: 'Ana', status: 'disabled' }).confirmLabel, 'Reativar')
})

test('percentuais, dias, contagens e prazo do convite', () => {
  assert.equal(formatPercent(0.754), '75%')
  assert.equal(formatPercent(0), '0%')
  assert.equal(dayLabel('2026-11-07'), '07/11')
  assert.equal(formatCount(1284), '1.284')
  const now = new Date('2026-11-10T15:00:00Z')
  assert.equal(expiresIn('2026-11-10T20:00:00Z', now), 'vence hoje')
  assert.equal(expiresIn('2026-11-11T20:00:00Z', now), 'vence amanhã')
  assert.equal(expiresIn('2026-11-13T16:00:00Z', now), 'vence em 3 dias')
})

test('groupClasses mostra o nome uma vez, com as disciplinas ao lado', () => {
  const got = groupClasses([
    { id: '1', name: '6º ano A', subject: 'Ciências' },
    { id: '2', name: '6º ano A', subject: 'Português' },
    { id: '3', name: '7º ano B', subject: 'Matemática' },
  ])
  assert.deepEqual(got, [
    { name: '6º ano A', subjects: ['Ciências', 'Português'] },
    { name: '7º ano B', subjects: ['Matemática'] },
  ])
})

test('groupClasses aceita turma sem disciplina e lista vazia ou nula', () => {
  assert.deepEqual(groupClasses([{ name: '5º ano A' }]), [{ name: '5º ano A', subjects: [] }])
  assert.deepEqual(groupClasses([]), [])
  assert.deepEqual(groupClasses(null), [])
})

test('roleTabs conta por aba e junta administrador com coordenação', () => {
  const users = [
    { role: 'administrador' }, { role: 'coordenador' },
    { role: 'professor' }, { role: 'aluno' }, { role: 'aluno' },
  ]
  const { tabs, active } = roleTabs(users, 'alunos')
  assert.deepEqual(tabs.map((t) => [t.key, t.count]), [['coordenacao', 2], ['professores', 1], ['alunos', 2]])
  assert.equal(active.key, 'alunos')
})

test('roleTabs abre a primeira aba com alguém quando a pedida não existe', () => {
  assert.equal(roleTabs([{ role: 'aluno' }], 'xpto').active.key, 'alunos')
  assert.equal(roleTabs([{ role: 'aluno' }], null).active.key, 'alunos')
  assert.equal(roleTabs([], null).active.key, 'coordenacao')
})

test('aiFeatureLabel traduz e mantém chave desconhecida', () => {
  assert.equal(aiFeatureLabel('correcao_scan'), 'Correção por scan')
  assert.equal(aiFeatureLabel('nova_funcao'), 'nova_funcao')
})

test('formatUSD converte micro-dólares e não esconde centavo', () => {
  assert.equal(formatUSD(12_340_000), 'US$ 12,34')
  assert.equal(formatUSD(1_234_567_890), 'US$ 1.234,57')
  assert.equal(formatUSD(0), 'US$ 0,00')
  assert.equal(formatUSD(undefined), 'US$ 0,00')
  assert.equal(formatUSD(26), '< US$ 0,01')
  assert.equal(formatUSD(10_000), 'US$ 0,01')
})

test('créditos: percentual e faixa da barra', () => {
  assert.equal(creditsPercent(80, 100), 80)
  assert.equal(creditsPercent(160, 100), 100) // excesso de uma ação não estoura a barra
  assert.equal(creditsPercent(5, 0), null)
  assert.equal(creditsTone(79), 'ok')
  assert.equal(creditsTone(80), 'warn')
  assert.equal(creditsTone(100), 'out')
  assert.equal(creditsTone(null), 'ok')
  assert.equal(formatCredits(1500), '1.500')
})

test('créditos: sinal das linhas do extrato', () => {
  assert.equal(signedCredits({ kind: 'debit', credits: 8 }), -8)
  assert.equal(signedCredits({ kind: 'overage', credits: 8 }), -8)
  assert.equal(signedCredits({ kind: 'adjust', credits: 500 }), -500)
  assert.equal(signedCredits({ kind: 'refund', credits: 8 }), 8)
  assert.equal(signedCredits({ kind: 'grant', credits: 1500 }), 1500)
})

test('créditos: descrição da linha do extrato', () => {
  assert.equal(entryDescription({ kind: 'debit', feature: 'plano_gerar', user_name: 'Prof. Ana' }), 'Gerar plano de aula · Prof. Ana')
  assert.equal(entryDescription({ kind: 'grant', reason: 'pacote_vendido', note: 'NF 12' }), 'Pacote vendido · NF 12')
  assert.equal(entryDescription({ kind: 'adjust', note: 'liberado em dobro' }), 'liberado em dobro')
})

test('créditos: formulário de liberação', () => {
  assert.deepEqual(grantPayload({ pkg: 'M', reason: 'pacote_vendido', note: ' NF ' }).body, { package: 'M', reason: 'pacote_vendido', note: 'NF' })
  assert.deepEqual(grantPayload({ credits: '1.200', reason: 'cortesia' }).body, { credits: 1200, reason: 'cortesia', note: '' })
  assert.ok(grantPayload({ pkg: 'M', reason: '' }).error)
  assert.ok(grantPayload({ credits: '0', reason: 'cortesia' }).error)
  assert.ok(grantPayload({ credits: '100001', reason: 'cortesia' }).error)
  assert.ok(grantPayload({ credits: '1,5', reason: 'cortesia' }).error)
  const c = grantConfirm('Escola A', { package: 'G', reason: 'piloto' })
  assert.match(c.message, /pacote G \(5\.000 créditos\)/)
  assert.match(c.message, /12 meses/)
})

test('créditos: confirmação de modo e valor em dólar', () => {
  assert.equal(modeConfirm('Escola A', 'ativo').tone, 'danger')
  assert.notEqual(modeConfirm('Escola A', 'sombra').tone, 'danger')
  assert.equal(parseUSD('25,50'), 25.5)
  assert.equal(parseUSD('100'), 100)
  assert.ok(Number.isNaN(parseUSD('1.000,00')))
  assert.ok(Number.isNaN(parseUSD('abc')))
  assert.equal(periodLabel('2026-11'), 'nov/2026')
})

test('créditos: data sem hora nem vírgula', async () => {
  const { formatDate } = await import('./format.js')
  assert.equal(formatDate('2027-11-28T19:25:00Z').includes(','), false)
  assert.match(formatDate('2027-11-28T12:00:00Z'), /^28\/11\/2027$/)
  assert.equal(formatDate(''), '')
})

test('monthCostLabel nomeia o mês corrente pela data de início da API', () => {
  assert.equal(monthCostLabel('2026-12-01'), 'Gasto em dezembro')
  assert.equal(monthCostLabel('2027-03-01'), 'Gasto em março')
  assert.equal(monthCostLabel(undefined), 'Gasto no mês')
  assert.equal(monthCostLabel('lixo'), 'Gasto no mês')
})

test('formatUptime', () => {
  assert.equal(formatUptime(0), '0 min')
  assert.equal(formatUptime(8 * 60 + 5), '8 min')
  assert.equal(formatUptime(5 * 3600 + 12 * 60), '5 h 12 min')
  assert.equal(formatUptime(3 * 86400 + 4 * 3600 + 59), '3 d 4 h')
  assert.equal(formatUptime(-5), '0 min')
})

test('módulos: confirmação só ao desligar (SPEC-022)', () => {
  assert.equal(modulesConfirm('Piloto', ['gestao'], ['gestao', 'fluencia']), null)
  const c = modulesConfirm('Piloto', ['gestao', 'fluencia'], ['fluencia'], { materials: 38, quizzes: 12, open_live_sessions: 1, guardian_links: 4 }, 60)
  assert.equal(c.title, 'Desligar Gestão?')
  assert.equal(c.tone, 'danger')
  assert.equal(
    c.message,
    'Gestão: 38 materiais e 12 quizzes ficam ocultos; 1 partida ao vivo aberta para de responder; 4 responsáveis perdem o acesso ao portal; diagnóstico, intervenções, frequência e boletim somem das telas. Nada é apagado: religar devolve tudo. Pode levar até 1 minuto para valer em todas as telas de Piloto.',
  )
  const two = modulesConfirm('Piloto', ['gestao', 'fluencia'], [], { guardian_links: 0, literacy_activities: 1 })
  assert.equal(two.title, 'Desligar 2 módulos?')
  assert.match(two.message, /0 materiais e 0 quizzes ficam ocultos; diagnóstico, intervenções, frequência e boletim somem das telas\. Letramento: 1 atividade do Letramento fica oculta\./)
})

test('limite de professores: rótulo, faixa e validação (SPEC-022 LP)', () => {
  assert.equal(teachersLabel({ teachers_active: 3, teachers_pending: 2, teacher_limit: 0 }), '5')
  assert.equal(teachersLabel({ teachers_active: 3, teachers_pending: 2, teacher_limit: 30 }), '5 / 30')
  assert.equal(teachersTone({ teachers_active: 8, teachers_pending: 0, teacher_limit: 10 }), 'ok')
  assert.equal(teachersTone({ teachers_active: 8, teachers_pending: 1, teacher_limit: 10 }), 'warn')
  assert.equal(teachersTone({ teachers_active: 10, teachers_pending: 1, teacher_limit: 10 }), 'out')
  assert.equal(teachersTone({ teachers_active: 50, teacher_limit: 0 }), 'ok')
  assert.equal(parseTeacherLimit('30'), 30)
  assert.equal(parseTeacherLimit('0'), 0)
  assert.equal(parseTeacherLimit('-1'), null)
  assert.equal(parseTeacherLimit('2.5'), null)
  assert.equal(parseTeacherLimit('100001'), null)
  assert.equal(teachersBreakdown({ teachers_active: 1, teachers_pending: 0 }), '1 ativo e 0 aguardando senha')
  assert.equal(teachersBreakdown({ teachers_active: 2, teachers_pending: 1 }), '2 ativos e 1 aguardando senha')
})

test('uso justo: limite em dólar, quem passou e resumo por funcionalidade (SPEC-022 UJ-02)', () => {
  assert.equal(parseFairUseUSD('15'), 15)
  assert.equal(parseFairUseUSD('15,50'), 15.5)
  assert.ok(Number.isNaN(parseFairUseUSD('0,50')))
  assert.ok(Number.isNaN(parseFairUseUSD('10001')))
  assert.ok(Number.isNaN(parseFairUseUSD('abc')))
  assert.deepEqual(fairUseOver([{ name: 'A', over: true }, { name: 'B', over: false }]).map((p) => p.name), ['A'])
  const f = (feature, micro) => ({ feature, cost_micro_usd: micro })
  assert.equal(fairUseFeatures([f('x', 12_000_000), f('y', 4_500_000)]), 'x US$ 12,00 · y US$ 4,50')
  assert.equal(fairUseFeatures([f('a', 4e6), f('b', 3e6), f('c', 2e6), f('d', 1e6)]), 'a US$ 4,00 · b US$ 3,00 · c US$ 2,00 · +1')
})

test('módulos: Core, Gestão e Letramento, sem preço; nível exato e filtro da lista (SPEC-022)', () => {
  const cards = planCards()
  assert.deepEqual(cards.map((c) => c.label), ['Core', 'Gestão', 'Letramento'])
  assert.deepEqual(cards.map((c) => c.badge.label), ['Produto principal', 'Solução completa', 'Módulo adicional'])
  assert.equal(cards[0].intro, 'Inclui:')
  assert.deepEqual(cards[0].features.map((f) => f.label), [
    'Planos de aula com IA alinhados à BNCC',
    'Avaliações e banco de questões',
    'Correção automática por foto e IA',
    'Turmas, notas e relatórios',
    'Tuco, assistente de IA',
    'Calendário escolar',
  ])
  assert.ok(!cards[0].features.some((f) => /Diagnóstico|intervenç/i.test(f.label)))
  // O Gestão é um módulo só, com os sete itens da apresentação.
  assert.equal(cards[1].intro, 'Tudo do Core, mais:')
  assert.deepEqual(cards[1].features.map((f) => f.label), [
    'Materiais e slides com IA',
    'Quiz ao vivo com telão',
    'Diagnóstico por habilidade BNCC',
    'Intervenções pedagógicas',
    'Portal dos responsáveis',
    'Frequência e chamada',
    'Boletim e fechamento de bimestre',
  ])
  // Letramento é módulo adicional: não herda nem é herdado. Só a fluência existe; o resto está em desenvolvimento.
  assert.equal(cards[2].addon, true)
  assert.equal(cards[2].intro, 'Combina com Core ou Gestão:')
  assert.deepEqual(cards[2].features.map((f) => f.label), [
    'Avaliação de fluência leitora',
    'Compreensão e interpretação textual',
    'Produção textual e redação com IA',
    'Correção inteligente de redações',
    'Evolução em leitura e escrita',
  ])
  assert.deepEqual(cards[2].features.map((f) => f.soon), [false, true, true, true, true])
  assert.ok(cards.slice(0, 2).every((c) => !c.addon && c.features.every((f) => !f.soon && f.label !== 'Avaliação de fluência leitora')))

  assert.equal(planOf(['gestao']).level?.id, 'gestao')
  assert.equal(planOf([]).level?.id, 'core')
  // Nome antigo (antes de dez/2026) vira o Gestão; desconhecido fica fora da escada.
  assert.equal(planOf(['engajamento', 'familia']).level?.id, 'gestao')
  assert.equal(planOf(['quiz']).level?.id, 'core')
  assert.deepEqual(planOf(['fluencia']), { level: MODULE_PACKAGES[0], fluency: true })
  assert.equal(planLabel(['gestao', 'fluencia']), 'Gestão + Letramento')
  assert.equal(planLabel(['fluencia']), 'Core + Letramento')
  assert.equal(planLabel(['vida_escolar']), 'Gestão')
  assert.deepEqual(planModules('core', true), ['fluencia'])
  assert.deepEqual(planModules('gestao', true), ['gestao', 'fluencia'])
  assert.equal(planModules('essencial'), null)
  assert.equal(planModules('fluencia_leitora'), null)

  const list = [{ id: 'a', modules: ['gestao'] }, { id: 'b', modules: [] }, { id: 'c', modules: ['fluencia'] }, { id: 'd', modules: ['gestao', 'fluencia'] }]
  assert.deepEqual(filterSchoolsByPlan(list, '').map((s) => s.id), ['a', 'b', 'c', 'd'])
  assert.deepEqual(filterSchoolsByPlan(list, 'gestao').map((s) => s.id), ['a', 'd'])
  assert.deepEqual(filterSchoolsByPlan(list, 'core').map((s) => s.id), ['b', 'c'])
  assert.deepEqual(filterSchoolsByPlan(list, 'fluencia').map((s) => s.id), ['c', 'd'])
})

test('início: pendências da mais grave para a mais leve; fonte que não carregou não entra', () => {
  const now = new Date('2026-12-09T12:00:00Z')
  const dashboard = {
    low_activation: [{ id: 'sch_b', name: 'Escola B', activation_rate: 0.25, pending: 3 }],
    expiring_invites: [{ user_id: 'u2', name: 'Bruno', role: 'professor', school_name: 'Escola B', expires_at: '2026-12-10T18:00:00Z' }],
  }
  const anthropic = { check: { at: '2026-12-08T00:00:00Z' }, topups: [], below_committed: true, available_micro_usd: 5_000_000, committed_unspent_micro_usd: 9_000_000 }
  const fairUse = { period: '2026-12', threshold_micro_usd: 15_000_000, people: [{ name: 'Ana', over: true }, { name: 'Célia', over: false }] }
  const items = attentionItems({ dashboard, anthropic, fairUse, ops: { errors_total: 1 }, now })
  assert.deepEqual(items.map((i) => i.id), ['ops', 'saldo', 'uso-justo', 'ativacao-sch_b', 'convite-u2'])
  assert.deepEqual(items.map((i) => i.tone), ['danger', 'danger', 'warn', 'warn', 'warn'])
  assert.equal(items[0].title, '1 falha da API nas últimas 24 horas')
  assert.equal(items[2].title, '1 pessoa passou de US$ 15,00 de IA em dez/2026')
  assert.equal(items[2].detail, 'Ana.')
  assert.equal(items[3].title, 'Escola B: só 25% das contas ativas')
  assert.equal(items[4].title, 'O convite de Bruno vence amanhã')
  assert.equal(items[4].detail, 'Escola B · professor')
  assert.equal(items[4].invite.user_id, 'u2')
  // Saldo nunca conferido é aviso, não perigo; saldo que cobre o comprometido não entra.
  assert.equal(attentionItems({ anthropic: { topups: [] } })[0].tone, 'warn')
  assert.deepEqual(attentionItems({ anthropic: { ...anthropic, below_committed: false } }), [])
  assert.deepEqual(attentionItems({}), [])
})

test('auditoria: módulos pelo nome e login sem repetir o e-mail', () => {
  assert.equal(auditDetail({ action: 'modulos.alterar', detail: 'módulos: gestao, fluencia → fluencia' }), 'módulos: Gestão, Letramento → Letramento')
  // Histórico gravado antes da unificação continua legível.
  assert.equal(auditDetail({ action: 'modulos.alterar', detail: 'módulos: engajamento, familia → vida_escolar' }), 'módulos: Engajamento, Portal dos responsáveis → Vida escolar')
  assert.equal(auditDetail({ action: 'login', detail: 'ops@didax.com.br' }), '')
  assert.equal(auditDetail({ action: 'escola.editar', detail: 'nome' }), 'nome')
})

test('calibração: margem e simulação sem as falhas estornadas, pelos usos cobrados', () => {
  const prova = { feature: 'prova', weight: 8, credits: 20, uses: 5, calls: 6, cost_micro_usd: 650_000, error_cost_micro_usd: 200_000 }
  assert.equal(okCost(prova), 450_000)
  // Os 5 usos foram cobrados a 4: com peso 5 seriam 25 créditos, não 20 × 5 ÷ 8.
  assert.equal(projectedCredits(prova, 5), 25)
  const s = calibrationSummary([prova], {}, 20_000)
  assert.equal(s.cost, 450_000)
  assert.equal(s.errorCost, 200_000)
  assert.equal(s.perCredit, 22_500)
  assert.equal(okCost({ cost_micro_usd: 100 }), 100)
})

test('agreementSummary: sem dados e com dados', () => {
  assert.match(agreementSummary({ results: 0 }), /nenhuma correção/)
  assert.equal(
    agreementSummary({ results: 2, revised: 1, rate: 0.875 }),
    'Concordância professor × IA: 88% dos critérios (2 correções publicadas, 1 com ajuste do professor).',
  )
})
