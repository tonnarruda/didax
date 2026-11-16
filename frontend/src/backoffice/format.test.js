import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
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
    { name: 'Márcia', login: 'marcia@escola.com', role: 'professor', status: 'active' },
  ]
  assert.equal(filterUsers(users, { text: 'ANA' }).length, 1)
  assert.equal(filterUsers(users, { text: 'escola.com' })[0].name, 'Márcia')
  assert.equal(filterUsers(users, { role: 'aluno', status: 'active' }).length, 0)
  assert.equal(filterUsers(users).length, 2)
})

test('invitesCsv tem BOM, ";" e escapa campos', () => {
  const csv = invitesCsv([
    { line: 2, role: 'aluno', name: 'Ana; "Bia"', login: 'ana.5a', outcome: 'criado', invite_link: 'https://x/convite#token=t' },
    { line: 3, role: 'professor', name: 'M', login: 'm@x.com', outcome: 'existente' },
  ])
  assert.ok(csv.startsWith('﻿linha;papel;nome;login;situacao;link_convite;expira_em\r\n'))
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
    message: '120 pessoas perdem o acesso a Piloto até você reativar. Sessões abertas expiram em até 15 minutos.',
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
