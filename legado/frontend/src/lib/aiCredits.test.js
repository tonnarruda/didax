import assert from 'node:assert/strict'
import { test } from 'node:test'

import { belowDefault, creditsStatus, featureName, monthName, usagePercent, usageTone } from './aiCredits.js'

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

import { allocationSummary, batchPlan, freeFor, isPending, percentLabel, staffRole, teacherRows, usageDelta } from './aiCredits.js'

test('créditos da escola: filtros de professores', () => {
  const data = {
    by_teacher: [
      { user_id: 'a', credits: 13, prev_credits: 8, cap_source: 'liberado', cap: 13, cap_reached: true },
      { user_id: 'b', credits: 0, prev_credits: 5, cap_source: 'liberado', cap: 50 },
      { user_id: 'c', credits: 0, prev_credits: 0, cap_source: 'aguardando', cap: 0, cap_reached: true },
      { user_id: 'd', credits: 0, prev_credits: 24, active: false, cap_source: 'aguardando', cap: 0 },
    ],
  }
  const all = teacherRows(data)
  assert.equal(all.rows.length, 4)
  assert.deepEqual([all.total, all.pending, all.atLimit, all.unused], [4, 1, 1, 2]) // desativado só em "todos"
  assert.deepEqual(teacherRows(data, 'sem-uso').rows.map((r) => r.user_id), ['b', 'c'])
  assert.deepEqual(teacherRows(data, 'aguardando').rows.map((r) => r.user_id), ['c'])
  assert.deepEqual(teacherRows(data, 'no-limite').rows.map((r) => r.user_id), ['a'])
  assert.deepEqual(teacherRows(null), { rows: [], total: 0, pending: 0, atLimit: 0, unused: 0 })
  assert.equal(isPending({ cap_source: 'aguardando' }), true)
  assert.equal(isPending({ cap_source: 'aguardando', active: false }), false)
  assert.equal(isPending({ cap_source: 'liberado', cap: 0 }), false) // zero liberado não é aguardando
})

test('créditos da escola: busca sem acento', () => {
  const data = { by_teacher: [{ user_id: 'a', name: 'Márcia Lima' }, { user_id: 'c', name: 'Dani Flores' }, { user_id: 'd', name: 'Tia Dani', active: false }] }
  assert.deepEqual(teacherRows(data, 'todos', 'marcia').rows.map((r) => r.user_id), ['a'])
  assert.deepEqual(teacherRows(data, 'todos', ' DANI ').rows.map((r) => r.user_id), ['c', 'd'])
  assert.equal(percentLabel(3, 83), '3,6%')
  assert.equal(percentLabel(5, 0), '')
})

test('saldo a liberar: livre, acima do saldo e pacotes (CR-18)', () => {
  assert.deepEqual(allocationSummary({ pool: 1100, allocated: 900, packages_available: 100 }), {
    pool: 1100, allocated: 900, inactiveSpent: 0, free: 200, over: 0, packages: 100, percent: 82,
  })
  // Professor de 70 gastou 8 e foi desativado: neste mês só 62 voltam.
  const off = allocationSummary({ pool: 100, allocated: 30, inactive_spent: 8 })
  assert.deepEqual([off.free, off.over, off.inactiveSpent], [62, 0, 8])
  assert.equal(batchPlan({ pool: 100, allocated: 30, inactive_spent: 8 }, [{ user_id: 'a', cap: 30 }], 'cada', 93).excess, 1)
  assert.equal(batchPlan({ pool: 100, allocated: 30, inactive_spent: 8 }, [{ user_id: 'a', cap: 30 }], 'cada', 92).excess, 0)
  assert.equal(freeFor({ pool: 100, allocated: 30, inactive_spent: 8 }, [{ user_id: 'a', cap: 30 }]), 92)
  const over = allocationSummary({ pool: 600, allocated: 900 })
  assert.deepEqual([over.free, over.over], [0, 300])
  assert.equal(allocationSummary({}).pool, 0)
})

test('liberação em lote: mesmo valor ou dividir um total (CR-18)', () => {
  const data = { pool: 1000, allocated: 600 }
  const ts = [{ user_id: 'a', cap: 100 }, { user_id: 'b', cap: 0 }, { user_id: 'c', cap: 0 }]
  // Cada um 200: 600 − 100 + 600 = 1.100, passa 100 do saldo.
  const each = batchPlan(data, ts, 'cada', 200)
  assert.deepEqual(each.items, [{ user_id: 'a', credits: 200 }, { user_id: 'b', credits: 200 }, { user_id: 'c', credits: 200 }])
  assert.deepEqual([each.each, each.after, each.excess, each.leftover], [200, 1100, 100, 0])
  // Dividir 500 por 3: 166 cada, sobram 2.
  const split = batchPlan(data, ts, 'dividir', 500)
  assert.deepEqual([split.each, split.after, split.excess, split.leftover], [166, 998, 0, 2])
  // Livre para eles = livre da escola + o que já têm.
  assert.equal(freeFor(data, ts), 500)
  // Reduzir com a soma acima do saldo é aceito.
  assert.equal(batchPlan({ pool: 500, allocated: 900 }, [{ user_id: 'a', cap: 300 }], 'cada', 100).excess, 0)
  assert.equal(batchPlan({ pool: 500, allocated: 900 }, [{ user_id: 'a', cap: 300 }], 'cada', 400).excess, 500)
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

import { parseCap } from './aiCredits.js'

test('créditos digitados pela coordenação', () => {
  assert.deepEqual(parseCap('80'), { value: 80 })
  assert.deepEqual(parseCap('1.200'), { value: 1200 })
  assert.deepEqual(parseCap('0'), { value: 0 })
  assert.ok(parseCap('').error)
  assert.ok(parseCap('-3').error)
  assert.ok(parseCap('2,5').error)
  assert.ok(parseCap('100001').error)
})

import { actionCostLabel, actionCosts, costLabel, creditShortfall, flowCost, flowCostLabel, quantityCostLabel, teacherBalance } from './aiCredits.js'

test('flowCost: soma as etapas cobradas; questões por lote; correção por folha', () => {
  const costs = { plano_perguntas: 1, plano_gerar: 6, prova: 4, correcao_scan: 3, correcao_aberta: 2 }
  const per = { prova: 10 }
  assert.equal(flowCost(costs, [{ feature: 'plano_perguntas' }, { feature: 'plano_gerar' }], per), 7)
  assert.equal(flowCost(costs, [{ feature: 'prova', units: 10 }], per), 4)
  assert.equal(flowCost(costs, [{ feature: 'prova', units: 11 }], per), 8)
  assert.equal(flowCost(costs, [{ feature: 'prova', units: 50 }], per), 20)
  // v9: 3 créditos por folha.
  assert.equal(flowCost(costs, [{ feature: 'correcao_scan', units: 5 }], per), 15)
  assert.ok(Number.isNaN(flowCost(costs, [{ feature: 'desconhecida' }], per)))
  assert.ok(Number.isNaN(flowCost(undefined, [{ feature: 'plano_gerar' }], per)))
})

test('custos na língua do professor: regra de quantidade e total da geração', () => {
  const costs = { plano_gerar: 6, prova: 4, correcao_scan: 3, correcao_aberta: 2, chat: 1, letramento_enem: 4 }
  const per = { prova: 10 }
  assert.equal(costLabel(6), '6 créditos')
  assert.equal(costLabel(1), '1 crédito')
  assert.equal(actionCostLabel('prova', costs, per), '4 créditos a cada 10 questões')
  assert.equal(actionCostLabel('correcao_scan', costs, per), '3 créditos por folha')
  assert.equal(actionCostLabel('correcao_aberta', costs, per), '2 créditos por entrega')
  assert.equal(quantityCostLabel('correcao_scan', 4, costs, per), '12 créditos (4 folhas)')
  assert.equal(actionCostLabel('letramento_enem', costs, per), '4 créditos')
  assert.equal(actionCostLabel('chat', costs, per), '1 crédito')
  assert.equal(actionCostLabel('plano_gerar', costs, {}), '6 créditos')
  assert.equal(quantityCostLabel('prova', 20, costs, per), '8 créditos (20 questões)')
  assert.equal(quantityCostLabel('prova', 5, costs, per), '4 créditos (5 questões)')
  assert.equal(quantityCostLabel('prova', 0, costs, per), '4 créditos a cada 10 questões')
  assert.equal(quantityCostLabel('desconhecida', 5, costs, per), '')
  const list = actionCosts(costs, per)
  assert.equal(list.find((a) => a.feature === 'correcao_scan').costText, '3 créditos por folha')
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
  const list = actionCosts({ plano_gerar: 6, correcao_scan: 3, desconhecida: 9 }, {})
  assert.deepEqual(list.map((a) => [a.feature, a.credits, a.costText]), [['plano_gerar', 6, '6 créditos'], ['correcao_scan', 3, '3 créditos por folha']])
  assert.deepEqual(actionCosts(undefined), [])
  assert.equal(teacherBalance({ blocked: false }), null)
  const b = teacherBalance({ my_base: 30, my_extra: 20, my_used: 10, my_remaining: 40, my_source: 'liberado' })
  assert.deepEqual([b.total, b.used, b.remaining, b.percent, b.source], [50, 10, 40, 20, 'liberado'])
  // Transferência do mês entra no total; enviar não deixa negativo.
  assert.equal(teacherBalance({ my_base: 30, my_moved: 15, my_used: 0 }).total, 45)
  assert.equal(teacherBalance({ my_base: 10, my_moved: -20, my_extra: 5, my_used: 0 }).total, 5)
  assert.equal(teacherBalance({ my_base: 0, my_extra: 0, my_used: 0, my_remaining: 0 }).percent, null)
})

import { costExamples, teacherUsage, transferable } from './aiCredits.js'

test('teacherUsage: uso contra o liberado numa célula só', () => {
  assert.deepEqual(teacherUsage({ credits: 33, cap: 50, cap_source: 'liberado', extra: 50 }), {
    used: 33, total: 100, remaining: 67, percent: 33, tone: 'ok', notes: ['+ 50 extra'], noQuota: false,
  })
  assert.equal(teacherUsage({ credits: 85, cap: 100, cap_source: 'liberado' }).tone, 'warn')
  assert.equal(teacherUsage({ credits: 104, cap: 100, cap_source: 'liberado' }).percent, 100)
  assert.equal(teacherUsage({ credits: 104, cap: 100, cap_source: 'liberado' }).remaining, 0)
  const pending = teacherUsage({ credits: 0, cap: 0, cap_source: 'aguardando' })
  assert.deepEqual([pending.noQuota, pending.percent], [true, null])
})

test('teacherUsage: transferências do mês entram no total (CR-19)', () => {
  const sent = teacherUsage({ credits: 30, cap: 100, moved: -20 })
  assert.deepEqual([sent.total, sent.notes], [80, ['− 20 transferidos']])
  const got = teacherUsage({ credits: 0, cap: 100, moved: 20, extra: 10 })
  assert.deepEqual([got.total, got.notes], [130, ['+ 20 recebidos', '+ 10 extra']])
  assert.equal(teacherUsage({ credits: 0, cap: 0, cap_source: 'aguardando', moved: 15 }).noQuota, false)
  assert.equal(teacherUsage({ credits: 0, cap: 10, moved: -20, extra: 5 }).total, 5)
})

test('transferable: só o liberado que sobrou, nunca o extra', () => {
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

test('abaixo do padrão do contrato (SPEC-024 CP-05)', () => {
  assert.equal(belowDefault({ active: true, cap_source: 'liberado', cap: 50 }, 200), true)
  assert.equal(belowDefault({ active: true, cap_source: 'liberado', cap: 200 }, 200), false)
  assert.equal(belowDefault({ active: true, cap_source: 'liberado', cap: 50 }, 0), false)
  assert.equal(belowDefault({ active: true, cap_source: 'aguardando', cap: 0 }, 200), false)
  assert.equal(belowDefault({ active: false, cap_source: 'liberado', cap: 0 }, 200), false)
})
