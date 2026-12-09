import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  monthCostLabel,
  aiFeatureLabel,
  aiModelLabel,
  aiUserFeatureRows,
  aiUserWhereSummary,
  aiFeatureRows,
  aiShare,
  aiUserName,
  costDelta,
  costPerCall,
  pieSlices,
  schoolCostRows,
  tokenTotals,
  aiUserRows,
  formatTokens,
  formatUSD,
  dayLabel,
  emptyProfile,
  expiresIn,
  formatCount,
  formatPercent,
  niceTicks,
  relativeDays,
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
  filterSchoolsByPlan,
  planCards,
  planLabel,
  planModules,
  planOf,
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

test('painel: percentuais, dias e ticks', () => {
  assert.equal(formatPercent(0.754), '75%')
  assert.equal(formatPercent(0), '0%')
  assert.equal(dayLabel('2026-11-07'), '07/11')
  assert.equal(formatCount(1284), '1.284')
  assert.deepEqual(niceTicks(0), [0, 1])
  assert.deepEqual(niceTicks(7), [0, 2, 4, 6, 8])
  assert.deepEqual(niceTicks(130), [0, 50, 100, 150])
  const now = new Date('2026-11-10T15:00:00Z')
  assert.equal(relativeDays(null, now), 'nunca')
  assert.equal(relativeDays('2026-11-10T10:00:00Z', now), 'hoje')
  assert.equal(relativeDays('2026-11-09T10:00:00Z', now), 'ontem')
  assert.equal(relativeDays('2026-11-05T15:00:00Z', now), 'há 5 dias')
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

test('aiFeatureRows escolhe todas as escolas ou uma escola', () => {
  const data = {
    ai_by_feature: [{ feature: 'plano_gerar', count: 4, errors: 1, models: ['claude-sonnet-5'] }],
    per_school: [
      { id: 'sch_a', ai_by_feature: [{ feature: 'chat', count: 2, errors: 0, models: [] }] },
      { id: 'sch_b' },
    ],
  }
  assert.equal(aiFeatureRows(data)[0].count, 4)
  assert.equal(aiFeatureRows(data, 'sch_a')[0].feature, 'chat')
  assert.deepEqual(aiFeatureRows(data, 'sch_b'), [])
  assert.deepEqual(aiFeatureRows(data, 'nao-existe'), [])
  assert.deepEqual(aiFeatureRows(null), [])
})

test('aiFeatureLabel traduz e mantém chave desconhecida', () => {
  assert.equal(aiFeatureLabel('correcao_scan'), 'Correção por scan')
  assert.equal(aiFeatureLabel('nova_funcao'), 'nova_funcao')
})

test('aiShare não mostra 0% para uso pequeno', () => {
  assert.equal(aiShare(6, 1241), '<1%')
  assert.equal(aiShare(0, 1241), '0%')
  assert.equal(aiShare(0, 0), '0%')
  assert.equal(aiShare(10, 16), '63%')
})

test('formatUSD converte micro-dólares e não esconde centavo', () => {
  assert.equal(formatUSD(12_340_000), 'US$ 12,34')
  assert.equal(formatUSD(1_234_567_890), 'US$ 1.234,57')
  assert.equal(formatUSD(0), 'US$ 0,00')
  assert.equal(formatUSD(undefined), 'US$ 0,00')
  assert.equal(formatUSD(26), '< US$ 0,01')
  assert.equal(formatUSD(10_000), 'US$ 0,01')
})

test('formatTokens abrevia milhares e milhões', () => {
  assert.equal(formatTokens(950), '950')
  assert.equal(formatTokens(12_340), '12,3 mil')
  assert.equal(formatTokens(1_250_000), '1,3 mi')
})

test('aiUserRows junta escolas e ordena pelo custo', () => {
  const data = {
    per_school: [
      { id: 'sch_a', name: 'A', ai_users: [{ user_id: 'u1', name: 'Ana', count: 1, cost_micro_usd: 50 }] },
      { id: 'sch_b', name: 'B', ai_users: [{ user_id: 'u2', name: 'Bia', count: 9, cost_micro_usd: 70 }, { user_id: 'u3', name: 'Caio', count: 9, cost_micro_usd: 50 }] },
      { id: 'sch_c', name: 'C' },
    ],
  }
  assert.deepEqual(aiUserRows(data).map((u) => u.name), ['Bia', 'Caio', 'Ana'])
  assert.equal(aiUserRows(data)[0].school_name, 'B')
  assert.deepEqual(aiUserRows(data, 'sch_a').map((u) => u.name), ['Ana'])
  assert.deepEqual(aiUserRows(data, 'sch_c'), [])
  assert.deepEqual(aiUserRows(null), [])
})

test('aiUserName não deixa linha sem nome', () => {
  assert.equal(aiUserName({ user_id: 'u1', name: 'Ana' }), 'Ana')
  assert.equal(aiUserName({ user_id: 'u1', name: '' }), 'Usuário removido')
  assert.equal(aiUserName({ user_id: '', name: '' }), 'Sem usuário identificado')
})

test('costDelta compara semanas sem dividir por zero', () => {
  assert.equal(costDelta(150, 100), '+50% vs 7 dias anteriores')
  assert.equal(costDelta(50, 100), '−50% vs 7 dias anteriores')
  assert.equal(costDelta(100, 100), 'igual aos 7 dias anteriores')
  assert.equal(costDelta(100, 0), 'sem gasto nos 7 dias anteriores')
  assert.equal(costDelta(0, 0), 'sem gasto nas duas semanas')
})

test('costPerCall e tokenTotals', () => {
  assert.equal(costPerCall(389_000, 7), 55_571)
  assert.equal(costPerCall(100, 0), 0)
  assert.deepEqual(tokenTotals({ input: 10, output: 5, cache_read: 2, cache_write: 1 }), { input: 13, output: 5, total: 18 })
  assert.deepEqual(tokenTotals(undefined), { input: 0, output: 0, total: 0 })
})

test('schoolCostRows ordena pelo gasto, calcula a fatia e ignora escola sem uso', () => {
  const data = {
    per_school: [
      { id: 'a', name: 'Alfa', ai_30d: 5, cost_30d_micro_usd: 274_000, ai_tokens_30d: { input: 41_000, output: 21_000 } },
      { id: 'b', name: 'Beta', ai_30d: 2, cost_30d_micro_usd: 115_000, ai_tokens_30d: { input: 15_000, output: 8_500 } },
      { id: 'd', name: 'Demo', ai_30d: 0, cost_30d_micro_usd: 0 },
    ],
  }
  const rows = schoolCostRows(data)
  assert.deepEqual(rows.map((r) => r.id), ['a', 'b'])
  assert.equal(Math.round(rows[0].share * 100), 70)
  assert.equal(rows[0].tokens.total, 62_000)
  assert.deepEqual(schoolCostRows(null), [])
})

test('pieSlices agrupa o excedente em "Outras" e a cor segue o nome, não a posição', () => {
  const items = [
    { id: 'z', name: 'Zeta', value: 50 },
    { id: 'a', name: 'Alfa', value: 30 },
    { id: 'm', name: 'Meio', value: 20 },
  ]
  const s = pieSlices(items)
  assert.deepEqual(s.map((x) => [x.id, x.slot]), [['z', 3], ['a', 1], ['m', 2]])
  assert.equal(Math.round(s[0].share * 100), 50)
  // Alfa passa a ser a maior: continua com a cor 1.
  assert.equal(pieSlices([items[1], items[0], items[2]]).find((x) => x.id === 'a').slot, 1)

  const many = Array.from({ length: 8 }, (_, i) => ({ id: `s${i}`, name: `Escola ${i}`, value: 80 - i * 10 }))
  const folded = pieSlices(many)
  assert.equal(folded.length, 6)
  assert.equal(folded[5].name, 'Outras (3)')
  assert.equal(folded[5].value, 30 + 20 + 10)
  assert.equal(folded[5].slot, 0)

  assert.deepEqual(pieSlices([{ id: 'x', name: 'X', value: 0 }]), [])
  assert.deepEqual(pieSlices(null), [])
})

// Gasto da Prof. Ana na rodada R2 do QA HAIKU-PROMPTS (micro-dólares reais).
const anaR2 = {
  by_feature: [
    { feature: 'plano_gerar', count: 1, errors: 0, cost_micro_usd: 53608, models: ['claude-sonnet-5'] },
    { feature: 'chat', count: 5, errors: 0, cost_micro_usd: 2359, models: ['claude-haiku-5-5'] },
    { feature: 'feedback', count: 1, errors: 1, cost_micro_usd: 406, models: ['claude-haiku-5-5'] },
    { feature: 'plano_perguntas', count: 1, errors: 0, cost_micro_usd: 161, models: ['claude-haiku-5-5', 'claude-sonnet-5'] },
  ],
}

test('aiModelLabel encurta o id do modelo e mantém formatos desconhecidos', () => {
  assert.equal(aiModelLabel('claude-haiku-5-5'), 'Haiku 5.5')
  assert.equal(aiModelLabel('claude-sonnet-5'), 'Sonnet 5')
  assert.equal(aiModelLabel('claude-opus-5-5'), 'Opus 5.5')
  assert.equal(aiModelLabel('claude-haiku-4-5-20251001'), 'claude-haiku-4-5-20251001')
  assert.equal(aiModelLabel('anthropic.claude-sonnet-5'), 'anthropic.claude-sonnet-5')
})

test('aiUserWhereSummary mostra a funcionalidade de maior gasto e quantas outras', () => {
  assert.equal(aiUserWhereSummary(anaR2), 'Gerar plano de aula e mais 3')
  assert.equal(aiUserWhereSummary({ by_feature: [anaR2.by_feature[1]] }), 'Chat do Tuco')
  assert.equal(aiUserWhereSummary({ by_feature: [] }), '—')
  assert.equal(aiUserWhereSummary({}), '—')
})

test('aiUserFeatureRows detalha cada funcionalidade com a parte do gasto da pessoa', () => {
  const rows = aiUserFeatureRows(anaR2)
  assert.deepEqual(
    rows.map((r) => [r.label, r.count, r.errors, r.share, r.models.join(', ')]),
    [
      ['Gerar plano de aula', 1, 0, '95%', 'Sonnet 5'],
      ['Chat do Tuco', 5, 0, '4%', 'Haiku 5.5'],
      ['Feedback de correção', 1, 1, '1%', 'Haiku 5.5'],
      ['Perguntas antes de gerar o plano', 1, 0, '<1%', 'Haiku 5.5, Sonnet 5'],
    ],
  )
  // Só modelos sem preço: a parte vem das chamadas, não "0%" em tudo.
  const unpriced = aiUserFeatureRows({ by_feature: [
    { feature: 'chat', count: 3, cost_micro_usd: 0 },
    { feature: 'feedback', count: 1, cost_micro_usd: 0 },
  ] })
  assert.deepEqual(unpriced.map((r) => r.share), ['75%', '25%'])
  assert.deepEqual(aiUserFeatureRows({}), [])
})

// SPEC-018: créditos de IA no backoffice.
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
  assert.equal(modulesConfirm('Piloto', ['familia'], ['familia', 'fluencia']), null)
  const c = modulesConfirm('Piloto', ['engajamento', 'familia'], ['familia'], { materials: 38, quizzes: 12, open_live_sessions: 1 }, 60)
  assert.equal(c.title, 'Desligar Engajamento?')
  assert.equal(c.tone, 'danger')
  assert.equal(
    c.message,
    'Engajamento: 38 materiais e 12 quizzes ficam ocultos; 1 partida ao vivo aberta para de responder. Nada é apagado: religar devolve tudo. Pode levar até 1 minuto para valer em todas as telas de Piloto.',
  )
  const two = modulesConfirm('Piloto', ['familia', 'fluencia'], [], { guardian_links: 0, fluency_tasks: 1 })
  assert.equal(two.title, 'Desligar 2 módulos?')
  assert.match(two.message, /Nenhum responsável com acesso ao portal\. Fluência Leitora: 1 tarefa de fluência fica oculta\./)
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

test('módulos: escada sem preço, nível exato e filtro da lista (SPEC-022)', () => {
  const cards = planCards()
  assert.deepEqual(cards.map((c) => c.label), ['Essencial', 'Engajamento', 'Vida escolar', 'Fluência Leitora'])
  assert.equal(cards[0].intro, 'Inclui:')
  assert.ok(cards[0].features.includes('Planos de aula com IA, alinhados à BNCC'))
  assert.equal(cards[1].intro, 'Tudo do Essencial, mais:')
  // O portal dos responsáveis vem com o Engajamento.
  assert.deepEqual(cards[1].features, ['Materiais e slides com IA', 'Quiz ao vivo com telão', 'Diagnóstico por habilidade BNCC e intervenções', 'Portal dos responsáveis'])
  assert.ok(!cards[0].features.some((f) => /Diagnóstico|intervenç/i.test(f)))
  assert.equal(cards[2].intro, 'Tudo do Engajamento, mais:')
  assert.deepEqual(cards[2].features, ['Frequência e chamada', 'Boletim e fechamento de bimestre'])
  // Fluência Leitora é vendida à parte: não herda nem é herdada.
  assert.equal(cards[3].addon, true)
  assert.equal(cards[3].intro, 'Combina com qualquer nível:')
  assert.deepEqual(cards[3].features, ['Avaliação de fluência leitora'])
  assert.ok(cards.slice(0, 3).every((c) => !c.addon && !c.features.includes('Avaliação de fluência leitora')))

  assert.equal(planOf(['familia', 'engajamento']).level?.id, 'engajamento')
  assert.equal(planOf([]).level?.id, 'essencial')
  assert.equal(planOf(['engajamento']).level, null)
  assert.deepEqual(planOf(['fluencia']), { level: MODULE_PACKAGES[0], fluency: true })
  assert.equal(planLabel(['engajamento', 'familia', 'vida_escolar', 'fluencia']), 'Vida escolar + Fluência Leitora')
  assert.equal(planLabel(['fluencia']), 'Essencial + Fluência Leitora')
  assert.equal(planLabel(['vida_escolar', 'fluencia']), 'Combinação antiga')
  assert.deepEqual(planModules('essencial', true), ['fluencia'])
  assert.deepEqual(planModules('engajamento', true), ['engajamento', 'familia', 'fluencia'])
  assert.deepEqual(planModules('vida_escolar'), ['engajamento', 'familia', 'vida_escolar'])
  assert.equal(planModules('fluencia_leitora'), null)

  const list = [{ id: 'a', modules: ['engajamento', 'familia'] }, { id: 'b', modules: [] }, { id: 'c', modules: ['fluencia'] }]
  assert.deepEqual(filterSchoolsByPlan(list, '').map((s) => s.id), ['a', 'b', 'c'])
  assert.deepEqual(filterSchoolsByPlan(list, 'engajamento').map((s) => s.id), ['a'])
  assert.deepEqual(filterSchoolsByPlan(list, 'essencial').map((s) => s.id), ['b', 'c'])
  assert.deepEqual(filterSchoolsByPlan(list, 'fluencia').map((s) => s.id), ['c'])
})
