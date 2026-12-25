import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  blankCriterion,
  genresFor,
  gradeLabel,
  gradeStage,
  gradesSummary,
  interventionActions,
  interventionApplyKind,
  interventionClass,
  interventionErrors,
  linkableInterventions,
  lowestConfidence,
  monthLabel,
  nextStatuses,
  openRecommendations,
  progressLabel,
  rankWidth,
  recommendationKey,
  rubricErrors,
  studentsLabel,
  toConclude,
} from './literacy.js'

test('gradeLabel e gradeStage seguem o backend', () => {
  assert.equal(gradeLabel('EF5'), '5º ano')
  assert.equal(gradeLabel('EM2'), '2º ano EM')
  assert.equal(gradeStage('EF5'), 'ef_iniciais')
  assert.equal(gradeStage('EF6'), 'ef_finais')
  assert.equal(gradeStage('EM1'), 'em')
  assert.equal(gradeStage('Infantil 5'), '')
})

test('genresFor: lista fechada por etapa; dissertativo só no EM', () => {
  assert.ok(!genresFor('ef_finais').includes('dissertativo_argumentativo'))
  assert.ok(genresFor('em').includes('dissertativo_argumentativo'))
  assert.ok(!genresFor('ef_iniciais').includes('texto_opiniao'))
})

test('gradesSummary', () => {
  assert.equal(gradesSummary(['EF5', 'EF3', 'EF4'], 'ef_iniciais'), '3º ao 5º ano')
  assert.equal(gradesSummary([], 'em'), 'Ensino Médio')
  assert.equal(gradesSummary(['EF2'], 'ef_iniciais'), '2º ano')
})

test('rubricErrors aponta nome, critério sem nome e peso inválido', () => {
  const c = blankCriterion(1)
  assert.deepEqual(rubricErrors({ name: 'R', criteria: [{ ...c, name: 'A' }] }), [])
  const errs = rubricErrors({ name: ' ', criteria: [{ ...c, weight: 0 }] })
  assert.equal(errs.length, 3)
  assert.equal(c.levels.length, 4)
})

test('promptPayload normaliza códigos e números; promptFormErrors barra gênero fora da série', async () => {
  const { emptyPromptForm, promptPayload, promptFormErrors, resolveSuggestion } = await import('./literacy.js')
  const f = { ...emptyPromptForm(), title: ' A feira ', skill_codes: ['ef05lp26', 'EF05LP26', ' '], min_words: '80', max_words: '' }
  const body = promptPayload(f)
  assert.equal(body.title, 'A feira')
  assert.deepEqual(body.skill_codes, ['EF05LP26'])
  assert.equal(body.min_words, 80)
  assert.equal(body.max_words, 0)
  assert.equal(promptFormErrors(f).length, 0)
  assert.equal(promptFormErrors({ ...f, genre: 'dissertativo_argumentativo' }).length, 1)
  assert.equal(promptFormErrors({ ...f, min_words: '200', max_words: '100' }).length, 1)
  const g = resolveSuggestion({ ...f, skill_codes: [], suggested_skill_codes: ['EF15LP05', 'EF05LP01'] }, 'EF15LP05', true)
  assert.deepEqual(g.skill_codes, ['EF15LP05'])
  assert.deepEqual(g.suggested_skill_codes, ['EF05LP01'])
  assert.deepEqual(resolveSuggestion(g, 'EF05LP01', false).skill_codes, ['EF15LP05'])
})

test('activityFormErrors e activityPayload', async () => {
  const { activityFormErrors, activityPayload } = await import('./literacy.js')
  const now = new Date('2026-12-10T12:00:00Z')
  assert.equal(activityFormErrors({ class_ids: [], modes: [] }, now).length, 2)
  assert.equal(activityFormErrors({ class_ids: ['c1'], modes: ['digital'], due_at: '2020-01-01T10:00' }, now).length, 1)
  assert.equal(activityFormErrors({ class_ids: ['c1'], modes: ['digital'], due_at: '' }, now).length, 0)
  const body = activityPayload({ class_ids: ['c1'], modes: ['digital'], due_at: '', max_rewrites: '2', allow_late: false }, 'p1')
  assert.deepEqual(body, { prompt_id: 'p1', class_ids: ['c1'], modes: ['digital'], due_at: null, allow_late: false, max_rewrites: 2, time_limit_minutes: 0, publish: true })
})

test('wordCount bate com o backend', async () => {
  const { wordCount } = await import('./literacy.js')
  assert.equal(wordCount(''), 0)
  assert.equal(wordCount('guarda-chuva d\'água, 2026!'), 3)
  assert.equal(wordCount('Era uma vez\n\noutra'), 4)
})

test('wordDiff marca o que entrou e o que saiu', async () => {
  const { wordDiff } = await import('./literacy.js')
  const d = wordDiff('o menino foi ao rio', 'o menino feliz foi ao mar')
  const added = d.filter((p) => p.type === 'add').map((p) => p.text.trim()).join(' ')
  const removed = d.filter((p) => p.type === 'del').map((p) => p.text.trim()).join(' ')
  assert.match(added, /feliz/)
  assert.match(added, /mar/)
  assert.match(removed, /rio/)
  assert.equal(d.filter((p) => p.type !== 'add').map((p) => p.text).join(''), 'o menino foi ao rio')
})

test('highlightEvidence acha a citação ignorando caixa e aspas', async () => {
  const { highlightEvidence } = await import('./literacy.js')
  const parts = highlightEvidence('Ele gostava de “pescar” com o avô.', ['GOSTAVA de "pescar"', 'não existe'])
  const marked = parts.filter((p) => p.marks.length)
  assert.equal(marked.length, 1)
  assert.equal(marked[0].text, 'gostava de “pescar”')
  assert.equal(parts.map((p) => p.text).join(''), 'Ele gostava de “pescar” com o avô.')
})

test('cronômetro do simulado', async () => {
  const { remainingLabel, simuladoDeadline } = await import('./literacy.js')
  assert.equal(remainingLabel(3_600_000 + 90_000, 0), '01:01:30')
  assert.equal(remainingLabel(0, 5000), '00:00:00')
  const d = simuladoDeadline({ time_limit_minutes: 60 }, { started_at: '2026-12-10T12:00:00Z' })
  assert.equal(d, Date.parse('2026-12-10T13:00:00Z'))
  assert.equal(simuladoDeadline({ time_limit_minutes: 0 }, { started_at: '2026-12-10T12:00:00Z' }), null)
})

test('helpers da fluência', async () => {
  const { recordingLimit, percent, splitList } = await import('./literacy.js')
  assert.equal(recordingLimit('teste_fluencia'), 60)
  assert.equal(recordingLimit('leitura'), 90)
  assert.equal(percent(0.934), '93%')
  assert.equal(percent(null), '—')
  assert.deepEqual(splitList('casa, bola\nsapo  mala'), ['casa', 'bola', 'sapo', 'mala'])
})

test('intervenção encerrada não muda mais', () => {
  assert.deepEqual(nextStatuses('concluida'), [])
  assert.deepEqual(nextStatuses('cancelada'), [])
  assert.deepEqual(nextStatuses('planejada'), ['em_andamento', 'concluida', 'cancelada'])
})

test('esconde recomendação já aceita ou recusada; cancelada volta a aparecer', () => {
  const a = { competency: 'coesao', skill: 'Conectivos' }
  const b = { competency: 'ortografia', skill: 'Acentuação' }
  const c = { competency: 'c3', skill: 'Argumentos' }
  const interventions = [
    { status: 'planejada', recommendation: a },
    { status: 'cancelada', recommendation: c },
  ]
  assert.deepEqual(openRecommendations([a, b, c], interventions, new Set([recommendationKey(b)])), [c])
})

test('recomendação aceita com a habilidade editada também sai da lista', () => {
  const a = { competency: 'estrutura', skill: 'Organização do texto' }
  const edited = [{ status: 'planejada', recommendation: { competency: 'estrutura', skill: 'Organização do texto (editada)' } }]
  assert.deepEqual(openRecommendations([a], edited), [])
})

test('intervenção exige habilidade e atividade', () => {
  assert.deepEqual(interventionErrors({ skill: ' ', activity: '' }), { skill: 'Informe a habilidade.', activity: 'Informe a atividade.' })
  assert.deepEqual(interventionErrors({ skill: 'x', activity: 'y' }), {})
})

test('barra nunca some e mês fica legível', () => {
  assert.equal(rankWidth(0), 4)
  assert.equal(rankWidth(0.5), 50)
  assert.match(monthLabel('2026-11'), /nov\/2026/)
  assert.equal(monthLabel('x'), 'x')
})

test('interventionClass acha a turma do aluno ou a pedida', () => {
  const classes = [{ id: 'a', students: [{ id: 's1' }] }, { id: 'b', students: [{ id: 's2' }] }]
  assert.equal(interventionClass(classes, 's2').id, 'b')
  assert.equal(interventionClass(classes, 's1', 'b').id, 'b')
  assert.equal(interventionClass(classes, 'x'), null)
})

test('studentsLabel resume o grupo', () => {
  assert.equal(studentsLabel(['Ana']), 'Ana')
  assert.equal(studentsLabel(['Ana', 'Beto']), 'Ana e Beto')
  assert.equal(studentsLabel(['Ana', 'Beto', 'Caio', 'Duda']), 'Ana, Beto e mais 2')
  assert.equal(studentsLabel([]), '')
})

test('interventionActions: a principal primeiro; encerrada não muda', () => {
  assert.deepEqual(interventionActions('planejada').map((a) => a.status), ['em_andamento', 'concluida', 'cancelada'])
  assert.equal(interventionActions('em_andamento')[0].label, 'Concluir para todos')
  assert.deepEqual(interventionActions('concluida'), [])
  assert.deepEqual(interventionActions('cancelada'), [])
})

test('interventionApplyKind, toConclude e progressLabel (D-23)', () => {
  assert.equal(interventionApplyKind('leitura'), 'leitura')
  assert.equal(interventionApplyKind('leitura_expressividade'), 'leitura')
  assert.equal(interventionApplyKind('c3'), 'enem')
  assert.equal(interventionApplyKind('coesao'), 'redacao')
  const prog = [
    { student_id: 'a', outcome: 'avancou', concluded: false },
    { student_id: 'b', outcome: 'avancou', concluded: true },
    { student_id: 'c', outcome: 'nao_avancou', concluded: false },
  ]
  assert.deepEqual(toConclude(prog).map((p) => p.student_id), ['a'])
  assert.equal(progressLabel(prog[1]).text, 'Concluída')
  assert.equal(progressLabel(prog[2]).text, 'Ainda não avançou')
  assert.equal(progressLabel({ outcome: 'aguardando' }).text, 'Aguardando a correção')
})

test('linkableInterventions: abertas, da turma e do mesmo tipo', () => {
  const items = [
    { id: 'a', status: 'planejada', class_id: 'c1', recommendation: { competency: 'coesao' } },
    { id: 'b', status: 'concluida', class_id: 'c1', recommendation: { competency: 'coesao' } },
    { id: 'c', status: 'em_andamento', class_id: 'c2', recommendation: { competency: 'coesao' } },
    { id: 'd', status: 'planejada', class_id: 'c1', recommendation: { competency: 'leitura' } },
    { id: 'e', status: 'planejada', class_id: 'c1', recommendation: { competency: 'c3' } },
  ]
  assert.deepEqual(linkableInterventions(items, ['c1'], 'redacao').map((i) => i.id), ['a'])
  assert.deepEqual(linkableInterventions(items, ['c1'], 'leitura').map((i) => i.id), ['d'])
  assert.deepEqual(linkableInterventions(items, ['c1', 'c2'], 'enem').map((i) => i.id), ['e'])
})

test('confiança da leitura: vale a menor entre as partes medidas', () => {
  assert.equal(lowestConfidence([{ confidence: { score: 91 } }, { confidence: { score: 64 } }, {}]), 64)
  assert.equal(lowestConfidence([{ confidence: { score: 0 } }]), 0)
  assert.equal(lowestConfidence([{}]), null)
})
