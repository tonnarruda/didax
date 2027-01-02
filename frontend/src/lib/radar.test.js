import assert from 'node:assert/strict'
import test from 'node:test'

import {
  adaptivePath, investigationBoard, investigationGroups, investigationRows, kitFor, kitStock,
  canRadar, causeText, conclusionText, effectGroups, formToPlan, investigationStatus, kitGroups, kitProgress, legacyRadarPath,
  planToForm, possibleCauses, priorityReasons, radarOn, radarSections, RESULTS, skillNote, startSummary,
} from './radar.js'

const CORE = ['planejamento', 'avaliacoes', 'correcao', 'paineis']
const ids = (user) => radarSections(user).map((s) => s.id)

test('seções por papel: professor, coordenação e direção veem as quatro com o Radar', () => {
  for (const role of ['professor', 'coordenador', 'diretor']) {
    assert.deepEqual(ids({ role, modules: [...CORE, 'radar'] }), ['geral', 'diagnostico', 'investigacoes', 'intervencoes', 'evolucao'])
  }
})

test('administração vê números e diagnóstico, não os dados de intervenção de cada aluno', () => {
  assert.deepEqual(ids({ role: 'administrador', modules: [...CORE, 'radar'] }), ['geral', 'diagnostico', 'evolucao'])
})

test('só com o Core, a gestão fica com a visão geral e o professor sem o Radar', () => {
  assert.deepEqual(ids({ role: 'diretor', modules: CORE }), ['geral'])
  assert.equal(radarOn({ role: 'professor', modules: CORE }), false)
  assert.equal(canRadar({ role: 'coordenador', modules: CORE }, 'diagnostico'), false)
})

test('aluno nunca tem Radar, nem com o recurso', () => {
  assert.equal(radarOn({ role: 'aluno', modules: [...CORE, 'radar'] }), false)
})

test('endereços antigos levam à tela certa, em qualquer área', () => {
  assert.equal(legacyRadarPath('/gestao'), '/radar')
  assert.equal(legacyRadarPath('/coordenador/gestao'), '/radar')
  assert.equal(legacyRadarPath('/diretor/diagnostico'), '/radar/diagnostico')
  assert.equal(legacyRadarPath('/intervencoes'), '/radar/intervencoes')
  assert.equal(legacyRadarPath('/intervencoes/'), '/radar/intervencoes')
  assert.equal(legacyRadarPath('/coordenador/intervencoes/sem-intervencao'), '/radar/intervencoes/sem-intervencao')
  assert.equal(legacyRadarPath('/intervencoes/itv_1'), '/radar/intervencoes/itv_1')
  assert.equal(legacyRadarPath('/diretor/intervencoes/letramento/li_1'), '/letramento/intervencoes/li_1')
})

test('marcas da habilidade e motivos da prioridade', () => {
  const skill = { priority: 'high', priority_reasons: ['dependents', 'recurrence'], dependents: 3, conflicting: true, needs_investigation: true }
  assert.equal(skillNote(skill), 'Foi bem numa avaliação e mal em outra.')
  assert.deepEqual(priorityReasons(skill), ['3 habilidades dependem desta', 'a dificuldade se repetiu em mais de uma avaliação'])
  assert.deepEqual(priorityReasons({ priority_reasons: ['dependents'], dependents: 1 }), ['1 habilidade depende desta'])
  assert.equal(skillNote({ status: 'adequate' }), '')
  assert.equal(skillNote(null), '')
  assert.equal(skillNote({ investigation: { conclusion: 'confirmed' }, possible_causes: [{ skill_code: 'A' }] }), 'Investigação: dificuldade confirmada. Possível causa: A, pela investigação.')
})

test('possível causa: da lista de atenção ou dos pré-requisitos marcados', () => {
  assert.deepEqual(possibleCauses({ possible_causes: [{ skill_code: 'A' }] }), [{ skill_code: 'A' }])
  assert.deepEqual(possibleCauses({ prerequisites: [{ skill_code: 'A', possible_cause: true }, { skill_code: 'B', possible_cause: false }] }).map((p) => p.skill_code), ['A'])
  assert.equal(causeText({ skill_code: 'EF05MA08', percent: 40, questions: 5 }), 'EF05MA08, 40% em 5 questões')
})

test('conclusão: causa sempre como possibilidade', () => {
  assert.match(conclusionText({ conclusion: 'prerequisite', skill_code: 'EF06MA03', prerequisite_code: 'EF05MA08' }), /Pode ser a causa/)
  assert.match(conclusionText({ conclusion: 'inconclusive' }), /não permitem concluir/)
  assert.equal(investigationStatus({ status: 'open', answered: 0 }).label, 'Aguardando o aluno começar')
  assert.equal(investigationStatus({ status: 'done', conclusion: 'confirmed' }).label, 'Dificuldade confirmada')
})

test('preparo do conjunto', () => {
  assert.equal(kitProgress({ status: 'draft', missing: 1, unreviewed: 0 }), 'Falta 1 questão')
  assert.equal(kitProgress({ status: 'draft', missing: 4, unreviewed: 3 }), 'Faltam 4 questões e 3 revisões')
  assert.equal(kitProgress({ status: 'draft', missing: 0, unreviewed: 0 }), 'Pronto para liberar')
  assert.equal(kitProgress({ status: 'released', missing: 0, unreviewed: 0 }), 'Liberado para investigar')
  const g = kitGroups({
    skill_code: 'A', prerequisites: [{ skill_code: 'B' }], slots: [{ skill_code: 'A' }, { skill_code: 'B' }],
    questions: [{ skill_code: 'A', difficulty: 'hard' }, { skill_code: 'A', difficulty: 'easy' }, { skill_code: 'B', difficulty: 'easy' }],
  })
  assert.deepEqual(g.map((x) => [x.skill_code, x.target, x.questions.map((q) => q.difficulty)]), [['A', true, ['easy', 'hard']], ['B', false, ['easy']]])
})

test('quadro: um cartão por habilidade na turma, e o aluno conta uma vez', () => {
  const inv = (id, student_id, more) => ({ id, student_id, class_id: 't1', subject: 'Matemática', skill_code: 'A', created_at: '2026-12-01', status: 'done', conclusion: 'confirmed', ...more })
  const list = [inv('1', 'ana'), inv('2', 'ana', { created_at: '2026-12-05', status: 'open', conclusion: '' }), inv('3', 'bia', { conclusion: 'prerequisite' }), inv('4', 'ana', { class_id: 't2' })]
  const groups = investigationGroups(list)
  const t1 = groups.find((g) => g.class_id === 't1')
  assert.deepEqual([groups.length, t1.total, t1.finished, t1.status, t1.counts.prerequisite, t1.counts.confirmed, t1.items.length], [2, 2, 2, 'open', 1, 1, 3])

  const kits = [
    { id: 'k1', subject: 'matemática', skill_code: 'A', grade: '6º ano', status: 'released' },
    { id: 'k2', subject: 'Matemática', skill_code: 'B', grade: '6º ano', status: 'draft' },
    { id: 'k3', subject: 'Matemática', skill_code: 'C', grade: '7º ano', status: 'released' },
  ]
  const classes = [{ id: 't1', grade: '6º ano', subjects: ['Matemática'] }]
  // O conjunto já usado (k1) não repete cartão; em preparo e em andamento vêm antes.
  assert.deepEqual(investigationBoard({ investigations: list, kits, classes }).map((x) => x.id), ['k2', 'k3', 't1|matemática|A', 't2|matemática|A'])
  assert.deepEqual(investigationBoard({ investigations: list, kits, classes, classId: 't1' }).map((x) => x.id), ['k2', 't1|matemática|A'])
  assert.equal(kitFor(kits, t1).id, 'k1')
})

test('estoque conta só questão revisada; o caminho diz o nível ou a habilidade anterior', () => {
  const s = kitStock({ slots: [{ skill_code: 'A', difficulty: 'easy', need: 3 }, { skill_code: 'B', need: 3 }],
    questions: [{ skill_code: 'A', difficulty: 'easy', reviewed: true }, { skill_code: 'A', difficulty: 'easy' }, { skill_code: 'B', difficulty: 'hard', reviewed: true }] })
  assert.deepEqual([s.rows.map((r) => r.reviewed), s.reviewed, s.need], [[1, 1], 2, 6])
  assert.deepEqual(adaptivePath({ skill_code: 'A', answers: [{ skill_code: 'A', difficulty: 'medium', correct: false }, { skill_code: 'B', difficulty: 'easy', correct: true }] }),
    [{ label: 'Média', correct: false }, { label: 'B', correct: true }])
})

test('início: diz quem ficou de fora', () => {
  assert.deepEqual(startSummary({ items: [{}], skipped: [] }), { tone: 'success', text: 'Atividade enviada para 1 aluno.' })
  assert.equal(startSummary({ items: [], skipped: [{ student_name: 'Ana', reason: 'already_open' }] }).text,
    'Nenhuma atividade enviada. Ana já tem uma investigação aberta nesta habilidade.')
  assert.equal(startSummary({ items: [{}], skipped: [{ student_name: 'Davi', reason: 'no_access' }, { student_name: 'Eva', reason: 'no_access' }, { student_name: 'Ana', reason: 'already_open' }] }).text,
    'Atividade enviada para 1 aluno. Davi e Eva ainda não têm acesso ao Didax. Ana já tem uma investigação aberta nesta habilidade.')
})

test('plano: uma linha por item, e vazio não vai para a API', () => {
  const form = planToForm({ objective: 'x', strategies: ['a', 'b'], activities: [], success_criteria: '' })
  assert.equal(form.strategies, 'a\nb')
  assert.deepEqual(formToPlan({ ...form, strategies: ' a \n\n b' }).strategies, ['a', 'b'])
  assert.equal(formToPlan(planToForm(null)), null)
})

test('efeito: evidência insuficiente aparece e não conta como melhora', () => {
  assert.deepEqual(RESULTS.map((r) => r.id), ['reached', 'improved', 'unchanged', 'worse', 'insufficient_evidence'])
})

test('efeito em três grupos: a soma fecha e sem evidência fica à parte', () => {
  const counts = { total: 10, reached: 2, improved: 3, unchanged: 1, worse: 1, insufficient_evidence: 3 }
  assert.deepEqual(effectGroups(counts).map((g) => g.n), [5, 2, 3])
  assert.deepEqual(effectGroups(undefined).map((g) => g.n), [0, 0, 0])
})

test('planilha das investigações: conjunto em preparo sem alunos, grupo com as conclusões', () => {
  const rows = investigationRows([
    { kind: 'kit', skill_code: 'EF06MA07', subject: 'Matemática', grade: '6º ano', kit_status: 'draft' },
    { kind: 'group', skill_code: 'EF05MA08', subject: 'Matemática', class_name: '6º ano A', status: 'done', total: 3, finished: 3, counts: { confirmed: 2, prerequisite: 0, not_confirmed: 1, inconclusive: 0 } },
  ])
  assert.ok(rows.every((r) => r.length === rows[0].length))
  assert.deepEqual(rows[1].slice(3, 7), ['6º ano', 'Em preparo', '', ''])
  assert.deepEqual(rows[2].slice(3), ['6º ano A', 'Concluída', 3, 3, 2, 0, 1, 0])
})
