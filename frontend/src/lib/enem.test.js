import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  competencyLabel,
  competencyValue,
  delta,
  deltaText,
  deltaTone,
  enemActivityKind,
  enemBand,
  enemClasses,
  enemModeFor,
  gradesRange,
  isEnemActivity,
  openEnemActivities,
  topicErrors,
  topicBody,
  topicForm,
  keysText,
  weakestKeys,
} from './enem.js'

test('isEnemActivity reconhece a matriz pela atividade ou pela proposta', () => {
  assert.equal(isEnemActivity({ rubric_id: 'rub_didax_enem' }), true)
  assert.equal(isEnemActivity({ rubric_id: 'x', prompt: { rubric_id: 'rub_didax_enem' } }), true)
  assert.equal(isEnemActivity({ rubric_id: 'rub_didax_narrativa' }), false)
  assert.equal(isEnemActivity(null), false)
})

test('enemActivityKind separa simulado (com tempo) de redação', () => {
  assert.deepEqual(enemActivityKind({ time_limit_minutes: 90 }), { kind: 'simulado', label: 'Simulado · 90 min' })
  assert.equal(enemActivityKind({ time_limit_minutes: 0 }).kind, 'redacao')
  assert.equal(enemActivityKind({}).kind, 'redacao')
})

test('openEnemActivities filtra ENEM publicadas e ordena pelo prazo, sem prazo no fim', () => {
  const items = [
    { id: 'a', rubric_id: 'rub_didax_enem', status: 'published', due_at: null },
    { id: 'b', rubric_id: 'rub_didax_enem', status: 'published', due_at: '2026-12-20T00:00:00Z' },
    { id: 'c', rubric_id: 'rub_didax_enem', status: 'closed', due_at: '2026-12-12T00:00:00Z' },
    { id: 'd', rubric_id: 'outra', status: 'published', due_at: '2026-12-12T00:00:00Z' },
    { id: 'e', rubric_id: 'rub_didax_enem', status: 'published', due_at: '2026-12-15T00:00:00Z' },
  ]
  assert.deepEqual(
    openEnemActivities(items).map((a) => a.id),
    ['e', 'b', 'a'],
  )
})

test('enemClasses fica só com as turmas da trilha', () => {
  assert.deepEqual(
    enemClasses([{ class_id: '1', enem_mode: 'formativo' }, { class_id: '2', enem_mode: '' }, { class_id: '3' }]).map((c) => c.class_id),
    ['1'],
  )
})

test('competencyValue usa pontos e, sem eles, o número do nível', () => {
  assert.equal(competencyValue({ competency: { c1: 120 }, levels: { c1: 'Nível 3' } }, 'c1'), 120)
  assert.equal(competencyValue({ levels: { c2: 'Nível 4' } }, 'c2'), 4)
  assert.equal(competencyValue({ levels: {} }, 'c3'), null)
  assert.equal(competencyValue(null, 'c1'), null)
})

test('delta e textos: ausência não vira zero', () => {
  assert.equal(delta(640, 560), 80)
  assert.equal(delta(640, null), null)
  assert.equal(deltaText(80), '+80')
  assert.equal(deltaText(-40), '−40')
  assert.equal(deltaText(0), 'igual')
  assert.equal(deltaText(null), '')
  assert.equal(deltaTone(80), 'up')
  assert.equal(deltaTone(-1), 'down')
  assert.equal(deltaTone(0), '')
})

test('enemBand nos limites', () => {
  assert.equal(enemBand(40), 'inicial')
  assert.equal(enemBand(60), 'em_desenvolvimento')
  assert.equal(enemBand(120), 'adequado')
  assert.equal(enemBand(200), 'avancado')
  assert.equal(enemBand(null), '')
})

test('weakestKeys: empates entram todas; todas iguais, nenhuma', () => {
  assert.deepEqual(weakestKeys({ c1: 120, c2: 80, c3: 80, c4: 160, c5: 100, total: 540 }), ['c2', 'c3'])
  assert.deepEqual(weakestKeys({ c1: 160, c2: 160, c3: 160, c4: 160, c5: 160 }), [])
  assert.deepEqual(weakestKeys({}), [])
})

test('keysText', () => {
  assert.equal(keysText(['c3']), 'C3')
  assert.equal(keysText(['c3', 'c5']), 'C3 e C5')
  assert.equal(keysText(['c1', 'c2', 'c4']), 'C1, C2 e C4')
  assert.equal(keysText([]), '')
})

test('competencyLabel', () => {
  assert.equal(competencyLabel('c5'), 'C5 · Proposta de intervenção')
  assert.equal(competencyLabel('x9'), 'X9')
})

test('topicErrors exige tema, série e fonte quando há texto motivador', () => {
  assert.deepEqual(topicErrors({ theme: '', grades: [] }), { theme: 'Informe o tema.', grades: 'Escolha ao menos uma série.' })
  assert.deepEqual(topicErrors({ theme: 'X', grades: ['EM3'], text: 'abc', source: '' }), { source: 'Informe a fonte do texto motivador.' })
  assert.deepEqual(topicErrors({ theme: 'X', grades: ['EM3'], text: '', source: '' }), {})
  assert.deepEqual(topicErrors({ theme: 'X', grades: ['EM3'], texts: [{ body: '' }, { body: 'abc' }], source: '' }), { source: 'Informe a fonte do texto motivador.' })
  assert.deepEqual(topicErrors({ theme: 'X', grades: ['EM3'], texts: [{ body: '  ' }], source: '' }), {})
})

test('topicForm preenche o formulário com o rascunho da IA, e topicBody manda só os textos com conteúdo', () => {
  const empty = topicForm(null, ['EM1', 'EM2'])
  assert.deepEqual(empty.grades, ['EM1', 'EM2'])
  assert.deepEqual(empty.texts, [{ title: 'Texto 1', body: '' }])

  const draft = {
    theme: 'Desafios do lixo eletrônico no Brasil',
    context: 'Recorte.',
    area: 'Meio ambiente',
    grades: ['EM3'],
    difficulty: 'dificil',
    source: 'Texto escrito com IA no DIDAX',
    motivating_texts: [{ title: '', body: 'Um.' }, { title: 'Relato', body: 'Dois.' }],
  }
  const form = topicForm(draft, ['EF9'])
  assert.deepEqual(form.grades, ['EM3'])
  assert.deepEqual(form.texts, [{ title: 'Texto 1', body: 'Um.' }, { title: 'Relato', body: 'Dois.' }])

  form.texts.push({ title: 'Texto 3', body: '   ' })
  const body = topicBody(form)
  assert.equal(body.motivating_texts.length, 2)
  assert.deepEqual(body.motivating_texts[1], { title: 'Relato', body: 'Dois.', source: 'Texto escrito com IA no DIDAX' })
  assert.equal(body.difficulty, 'dificil')
})

test('enemModeFor segue o PRD §7.5', () => {
  assert.equal(enemModeFor('EF9'), 'formativo')
  assert.equal(enemModeFor('EM2'), 'desenvolvimento')
  assert.equal(enemModeFor('EM3'), 'simulado')
  assert.equal(enemModeFor('EF8'), '')
})

test('gradesRange resume a trilha inteira', () => {
  assert.equal(gradesRange(['EM3', 'EF9', 'EM1', 'EM2']), 'Do 9º ano ao 3º ano EM')
  assert.equal(gradesRange(['EM3', 'EM2'], (g) => g.toLowerCase()), 'em2, em3')
  assert.equal(gradesRange([]), '')
})

test('enemTasks: situação e botão de cada redação ENEM', async () => {
  const { enemTasks, nextEnemTask } = await import('./enem.js')
  const now = new Date('2026-12-11T12:00:00Z')
  const enem = (id, extra = {}) => ({ id, rubric_id: 'rub_didax_enem', status: 'published', time_limit_minutes: 90, due_at: null, ...extra })
  const acts = [
    enem('nova', { due_at: '2026-12-20T00:00:00Z' }),
    enem('andando'),
    enem('esgotado'),
    enem('enviada'),
    enem('corrigida'),
    enem('fechada_sem_envio', { status: 'closed' }),
    enem('treino', { time_limit_minutes: 0, due_at: '2026-12-15T00:00:00Z' }),
    { id: 'outra', rubric_id: 'rub_x', status: 'published' },
  ]
  const subs = [
    { activity_id: 'andando', status: 'draft', started_at: '2026-12-11T11:30:00Z' },
    { activity_id: 'esgotado', status: 'draft', started_at: '2026-12-11T09:00:00Z' },
    { activity_id: 'enviada', status: 'evaluating' },
    { activity_id: 'corrigida', status: 'completed' },
  ]
  const t = enemTasks(acts, subs, ['corrigida'], now)
  assert.deepEqual(
    t.map((x) => [x.activity.id, x.state, x.action, x.minutesLeft]),
    [
      ['andando', 'em_andamento', 'Continuar', 60],
      ['treino', 'nova', 'Escrever redação', null],
      ['nova', 'nova', 'Começar simulado', null],
      ['esgotado', 'tempo_esgotado', 'Ver redação', 0],
      ['enviada', 'aguardando', '', null],
    ],
  )
  assert.equal(nextEnemTask(t).activity.id, 'andando')
  assert.equal(nextEnemTask([]), null)
})

test('enemTasks: reescrita não conta tempo', async () => {
  const { enemTasks } = await import('./enem.js')
  const t = enemTasks([{ id: 'r', rubric_id: 'rub_didax_enem', status: 'published', time_limit_minutes: 90 }], [{ activity_id: 'r', status: 'draft', rewriting: true, started_at: '2026-01-01T00:00:00Z' }])
  assert.deepEqual([t[0].state, t[0].action], ['reescrita', 'Continuar reescrita'])
})

test('competencyWidth em pontos e em níveis', async () => {
  const { competencyWidth } = await import('./enem.js')
  assert.equal(competencyWidth(100, true), 50)
  assert.equal(competencyWidth(4, false), 80)
  assert.equal(competencyWidth(null, true), 0)
})

test('progressTabs separa produção, leitura e ENEM; ENEM só na trilha ou com redação', async () => {
  const { progressTabs } = await import('./enem.js')
  assert.deepEqual(progressTabs({ grade: 'EF5' }).map((t) => t.id), ['producao', 'leitura'])
  assert.deepEqual(progressTabs({ grade: 'EM3' }).map((t) => t.id), ['producao', 'leitura', 'enem'])
  assert.deepEqual(progressTabs({ grade: 'EF8', enemCount: 1 }).map((t) => t.id), ['producao', 'leitura', 'enem'])
})
