import assert from 'node:assert/strict'
import { test } from 'node:test'

import { creditsStatus, featureName, monthName, usagePercent, usageTone } from './aiCredits.js'

test('créditos da escola: barra e faixas', () => {
  assert.equal(usagePercent(80, 100), 80)
  assert.equal(usagePercent(108, 100), 100)
  assert.equal(usagePercent(1, 0), null)
  assert.equal(usageTone(79), 'ok')
  assert.equal(usageTone(80), 'warn')
  assert.equal(usageTone(100), 'out')
})

test('créditos da escola: situação do saldo', () => {
  assert.match(creditsStatus({ blocked: true, used: 300, allowance: 300, mode: 'ativo' }), /bloqueada/)
  assert.match(creditsStatus({ blocked: false, used: 300, allowance: 300, mode: 'ativo', grants: [{ remaining: 1200 }] }), /créditos extras \(1\.200/)
  // Sombra nunca diz que a IA parou.
  const shadow = creditsStatus({ blocked: false, used: 300, allowance: 300, mode: 'sombra', grants: [] })
  assert.match(shadow, /continua liberada/)
  assert.doesNotMatch(shadow, /bloquead/)
  assert.match(creditsStatus({ used: 85, allowance: 100, mode: 'ativo', grants: [] }), /85%/)
  assert.match(creditsStatus({ used: 10, allowance: 100, mode: 'ativo', grants: [] }), /renova no dia 1/)
  assert.equal(creditsStatus(null), '')
})

test('créditos da escola: nomes', () => {
  assert.equal(featureName('plano_gerar'), 'Planos de aula')
  assert.equal(featureName('xyz'), 'xyz')
  assert.equal(monthName('2026-11'), 'novembro de 2026')
})

import { capColumn, isCustomCap, percentLabel, staffRole, teacherRows, usageDelta } from './aiCredits.js'

test('créditos da escola: professores, filtro de quem não usou', () => {
  const data = {
    by_teacher: [
      { user_id: 'a', credits: 13, prev_credits: 8 },
      { user_id: 'b', credits: 0, prev_credits: 5 },
      { user_id: 'c', credits: 0, prev_credits: 0 },
      { user_id: 'd', credits: 0, prev_credits: 24, active: false },
    ],
  }
  const all = teacherRows(data)
  assert.equal(all.rows.length, 4)
  assert.equal(all.total, 4)
  assert.equal(all.unused, 2) // o desativado não conta como quem não usou
  assert.deepEqual(teacherRows(data, 'sem-uso').rows.map((r) => r.user_id), ['b', 'c'])
  assert.deepEqual(teacherRows(null), { rows: [], total: 0, unused: 0, custom: 0 })
})

test('créditos da escola: busca e cotas customizadas', () => {
  const data = {
    by_teacher: [
      { user_id: 'a', name: 'Márcia Lima', cap_source: 'individual', cap: 50 },
      { user_id: 'b', name: 'Fabio James', cap_source: 'automatico', cap: 83, moved: 20 },
      { user_id: 'c', name: 'Dani Flores', cap_source: 'automatico', cap: 83 },
      { user_id: 'd', name: 'Tia Dani', cap_source: 'individual', cap: 10, active: false },
    ],
  }
  assert.equal(teacherRows(data).custom, 2) // desativado não conta
  assert.deepEqual(teacherRows(data, 'customizadas').rows.map((r) => r.user_id), ['a', 'b'])
  assert.deepEqual(teacherRows(data, 'todos', 'marcia').rows.map((r) => r.user_id), ['a']) // sem acento
  assert.deepEqual(teacherRows(data, 'todos', ' DANI ').rows.map((r) => r.user_id), ['c', 'd'])
  assert.equal(isCustomCap({ cap_source: 'automatico', extra: 5 }), true)
  assert.equal(isCustomCap({ cap_source: 'automatico' }), false)
})

test('créditos da escola: coluna do teto e percentual', () => {
  assert.deepEqual(capColumn({ cap: 83, cap_source: 'automatico' }), { label: 'Cota padrão (83)', notes: [] })
  assert.deepEqual(capColumn({ cap: 50, cap_source: 'individual', moved: -5, extra: 20 }), {
    label: 'Limite personalizado (50)', notes: ['−5 transferidos', '+20 extra'],
  })
  assert.equal(capColumn({ cap: 0, cap_source: 'aguardando', moved: 10 }).notes[0], '+10 recebidos')
  assert.equal(percentLabel(3, 83), '3,6%')
  assert.equal(percentLabel(12, 500), '2,4%')
  assert.equal(percentLabel(5, 0), '')
})

test('créditos da escola: comparação com o mês anterior', () => {
  assert.deepEqual(usageDelta(13, 8), { label: '+5', tone: 'up' })
  assert.deepEqual(usageDelta(0, 5), { label: '−5', tone: 'down' })
  assert.deepEqual(usageDelta(8, 8), { label: 'igual', tone: 'same' })
  assert.deepEqual(usageDelta(8, 0), { label: 'novo', tone: 'up' })
  assert.deepEqual(usageDelta(0, 0), { label: '', tone: 'none' })
  assert.equal(usageDelta(1500, 100).label, '+1.400')
})

test('créditos da escola: papel da equipe', () => {
  assert.equal(staffRole('coordenador'), 'Coordenação')
  assert.equal(staffRole('administrador'), 'Administração')
  assert.equal(staffRole(''), 'Usuário removido')
})

import { capLabel, parseCap, quotaIfReleased } from './aiCredits.js'

test('créditos da escola: teto do professor', () => {
  assert.equal(capLabel({ cap: 50, cap_source: 'automatico', extra: 0 }), '50')
  assert.equal(capLabel({ cap: 30, cap_source: 'individual', extra: 0 }), '30 · limite')
  assert.equal(capLabel({ cap: 1500, cap_source: 'automatico', extra: 200 }), '1.500 + 200 extra')
  assert.equal(capLabel({ cap: 30, cap_source: 'individual', extra: 5 }), '30 · limite + 5 extra')
  assert.equal(capLabel({}), '—')
  assert.equal(capLabel({ cap: 0, cap_source: 'aguardando', extra: 0 }), '0 · aguardando')
  assert.equal(capLabel({ cap: 0, cap_source: 'aguardando', extra: 10 }), '0 · aguardando + 10 extra')
  // Liberar um professor novo redivide a franquia: 100 ÷ (2 + 1) = 33.
  assert.equal(quotaIfReleased(100, 2), 33)
  assert.equal(quotaIfReleased(100, 0), 100)
  assert.equal(quotaIfReleased(0, 3), 0)
  assert.deepEqual(parseCap('80'), { value: 80 })
  assert.deepEqual(parseCap('1.200'), { value: 1200 })
  assert.deepEqual(parseCap('0'), { value: 0 })
  assert.ok(parseCap('').error)
  assert.ok(parseCap('-3').error)
  assert.ok(parseCap('2,5').error)
  assert.ok(parseCap('100001').error)
})

import { actionCostLabel, actionCosts, costLabel, creditShortfall, flowCost, flowCostLabel, quantityCostLabel, teacherBalance } from './aiCredits.js'

test('flowCost: soma as etapas cobradas; questões por lote; correção por bloco fica com o servidor', () => {
  const costs = { plano_perguntas: 1, plano_gerar: 6, prova: 4, correcao_scan: 1, correcao_aberta: 1 }
  const per = { prova: 10, correcao_scan: 4, correcao_aberta: 5 }
  assert.equal(flowCost(costs, [{ feature: 'plano_perguntas' }, { feature: 'plano_gerar' }], per), 7)
  assert.equal(flowCost(costs, [{ feature: 'prova', units: 10 }], per), 4)
  assert.equal(flowCost(costs, [{ feature: 'prova', units: 11 }], per), 8)
  assert.equal(flowCost(costs, [{ feature: 'prova', units: 50 }], per), 20)
  // Bloco pode já estar pago no mês: o front não recusa por suposição.
  assert.ok(Number.isNaN(flowCost(costs, [{ feature: 'correcao_scan', units: 5 }], per)))
  assert.ok(Number.isNaN(flowCost(costs, [{ feature: 'desconhecida' }], per)))
  assert.ok(Number.isNaN(flowCost(undefined, [{ feature: 'plano_gerar' }], per)))
})

test('custos na língua do professor: regra de quantidade e total da geração', () => {
  const costs = { plano_gerar: 6, prova: 4, correcao_scan: 1, correcao_aberta: 1, chat: 1 }
  const per = { prova: 10, correcao_scan: 4, correcao_aberta: 5 }
  assert.equal(costLabel(6), '6 créditos')
  assert.equal(costLabel(1), '1 crédito')
  assert.equal(actionCostLabel('prova', costs, per), '4 créditos a cada 10 questões')
  assert.equal(actionCostLabel('correcao_scan', costs, per), '1 crédito a cada 4 folhas')
  assert.equal(actionCostLabel('correcao_aberta', costs, per), '1 crédito a cada 5 entregas')
  assert.equal(actionCostLabel('chat', costs, per), '1 crédito')
  assert.equal(actionCostLabel('plano_gerar', costs, {}), '6 créditos')
  assert.equal(quantityCostLabel('prova', 20, costs, per), '8 créditos (20 questões)')
  assert.equal(quantityCostLabel('prova', 5, costs, per), '4 créditos (5 questões)')
  assert.equal(quantityCostLabel('prova', 0, costs, per), '4 créditos a cada 10 questões')
  assert.equal(quantityCostLabel('desconhecida', 5, costs, per), '')
  const list = actionCosts(costs, per)
  assert.equal(list.find((a) => a.feature === 'correcao_scan').costText, '1 crédito a cada 4 folhas')
})

test('creditShortfall: fluxo que não cabe no saldo é recusado antes de cobrar', () => {
  const teacher = { mode: 'ativo', my_remaining: 1, available: 500 }
  assert.equal(creditShortfall(teacher, 8), 'Esta ação custa 8 créditos e você tem 1 crédito disponível. Fale com a coordenação.')
  assert.equal(creditShortfall({ ...teacher, my_remaining: 3 }, 8), 'Esta ação custa 8 créditos e você tem 3 créditos disponíveis. Fale com a coordenação.')
  assert.equal(creditShortfall({ ...teacher, my_remaining: 8 }, 8), '') // cabe exato
  // Coordenação não tem teto: vale o saldo da escola.
  assert.equal(creditShortfall({ mode: 'ativo', available: 2 }, 7), 'Esta ação custa 7 créditos e você tem 2 créditos disponíveis. Fale com a coordenação.')
  assert.equal(creditShortfall({ ...teacher, mode: 'sombra' }, 8), '') // sombra não bloqueia
  assert.equal(creditShortfall(null, 8), '') // saldo desconhecido: o servidor decide
  assert.equal(creditShortfall(teacher, undefined), '')
})

test('flowCostLabel: plano de aula mostra o custo total do fluxo', () => {
  assert.equal(flowCostLabel(1, 7), '8 créditos')
  // Perguntas já feitas para este briefing: voltar e continuar não cobra de novo.
  assert.equal(flowCostLabel(0, 8), '8 créditos')
  assert.equal(flowCostLabel(1, undefined), '1 crédito')
  assert.equal(flowCostLabel(undefined, undefined), '')
})

test('créditos do professor: custo das ações e saldo do mês', () => {
  assert.equal(costLabel(1), '1 crédito')
  assert.equal(costLabel(8), '8 créditos')
  assert.equal(costLabel(1, 4, 'folhas'), '1 crédito a cada 4 folhas')
  const list = actionCosts({ plano_gerar: 6, correcao_scan: 1, desconhecida: 9 }, { correcao_scan: 4 })
  assert.deepEqual(list.map((a) => [a.feature, a.credits, a.costText]), [['plano_gerar', 6, '6 créditos'], ['correcao_scan', 1, '1 crédito a cada 4 folhas']])
  assert.deepEqual(actionCosts(undefined), [])
  assert.equal(teacherBalance({ blocked: false }), null)
  const b = teacherBalance({ my_base: 30, my_extra: 20, my_used: 10, my_remaining: 40, my_source: 'individual' })
  assert.deepEqual([b.total, b.used, b.remaining, b.percent, b.source], [50, 10, 40, 20, 'individual'])
  assert.equal(teacherBalance({ my_base: 0, my_extra: 0, my_used: 0, my_remaining: 0 }).percent, null)
})

import { costExamples, teacherUsage, transferable } from './aiCredits.js'

test('teacherUsage: uso e teto numa célula só', () => {
  // Márcia: limite 50 + 50 extra, usou 33.
  assert.deepEqual(teacherUsage({ credits: 33, cap: 50, cap_source: 'individual', extra: 50 }), {
    used: 33, total: 100, percent: 33, tone: 'ok', caption: 'limite 50 + 50 extra', noQuota: false,
  })
  assert.equal(teacherUsage({ credits: 0, cap: 100, cap_source: 'automatico', extra: 0 }).caption, 'cota 100')
  // Perto e no teto mudam o tom da barra.
  assert.equal(teacherUsage({ credits: 85, cap: 100, cap_source: 'automatico' }).tone, 'warn')
  assert.equal(teacherUsage({ credits: 104, cap: 100, cap_source: 'automatico' }).percent, 100)
  // Aguardando liberação: sem cota e sem barra; com extra, a barra é do extra.
  const pending = teacherUsage({ credits: 0, cap: 0, cap_source: 'aguardando', extra: 0 })
  assert.equal(pending.noQuota, true)
  assert.equal(pending.percent, null)
  assert.equal(teacherUsage({ credits: 5, cap: 0, cap_source: 'aguardando', extra: 10 }).caption, 'sem cota + 10 extra')
})

test('teacherUsage: transferências do mês entram no teto (CR-19)', () => {
  // Enviou 20 de uma cota de 100: teto 80.
  const sent = teacherUsage({ credits: 30, cap: 100, cap_source: 'automatico', moved: -20 })
  assert.equal(sent.total, 80)
  assert.equal(sent.caption, 'cota 100 − 20 transferidos')
  // Recebeu 20, com extra: 120 + 10.
  const got = teacherUsage({ credits: 0, cap: 100, cap_source: 'automatico', moved: 20, extra: 10 })
  assert.equal(got.total, 130)
  assert.equal(got.caption, 'cota 100 + 20 recebidos + 10 extra')
  // Aguardando que recebeu transferência tem barra.
  assert.equal(teacherUsage({ credits: 0, cap: 0, cap_source: 'aguardando', moved: 15 }).noQuota, false)
  // A cota caiu depois de enviar: a franquia não fica negativa.
  assert.equal(teacherUsage({ credits: 0, cap: 10, cap_source: 'automatico', moved: -20, extra: 5 }).total, 5)
})

test('transferable: só a franquia que sobrou, nunca o extra', () => {
  assert.equal(transferable({ credits: 80, cap: 100, moved: 0, extra: 50 }), 20)
  assert.equal(transferable({ credits: 30, cap: 100, moved: -20 }), 50)
  assert.equal(transferable({ credits: 110, cap: 100, moved: 0, extra: 50 }), 0)
  assert.equal(transferable({ credits: 0, cap: 0, moved: 15 }), 15)
})

test('costExamples: custos vêm do servidor', () => {
  assert.equal(costExamples({ plano_gerar: 8, prova: 3, chat: 5 }), 'gerar um plano de aula usa 8, uma avaliação 3, uma mensagem ao Tuco 5')
  assert.equal(costExamples({ plano_gerar: 9 }), 'gerar um plano de aula usa 9')
  assert.equal(costExamples(null), '')
})
