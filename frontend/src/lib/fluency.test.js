import assert from 'node:assert/strict'
import { test } from 'node:test'

import {
  accessibilitySupportLabel,
  captureHint,
  captureShouldStop,
  decryptUploadPayload,
  dequeueUpload,
  encodeWav,
  encryptUploadPayload,
  enqueueUpload,
  formatCaptureClock,
  invalidAudioMessage,
  needsReviewHighlight,
  nextTokenStatus,
  tokenStatusLabel,
  tokenChipText,
  TOKEN_LEGEND,
  readUploadQueue,
  parseWordList,
  readingWords,
  publishedMaterials,
  selectedStudents,
  typedReadingText,
  teacherReadingRows,
  teacherStudentRows,
  teacherWaitingRows,
  compareProgress,
  coverageProfile,
  currentPeriod,
  difficultyProfile,
  filterProgressReadings,
  progressCurve,
  progressChart,
  progressChartAxisLabel,
  progressChartTickIndexes,
  difficultyBarPercent,
  pendingProgressReadings,
  tierLabel,
  METRIC_HINT,
  PROSODY_LEGEND,
  prosodyLabel,
} from './fluency.js'

test('faixa aparece no vocabulário da escola', () => {
  assert.equal(tierLabel('leitor_fluente'), 'Leitor fluente')
  assert.equal(tierLabel(''), 'Sem faixa')
})

test('PPM e PCPM trazem o significado em português', () => {
  assert.equal(METRIC_HINT.ppm, 'Palavras lidas por minuto')
  assert.equal(METRIC_HINT.pcpm, 'Palavras corretas por minuto')
})

test('legenda de prosódia nomeia os quatro níveis', () => {
  assert.deepEqual(PROSODY_LEGEND.map((item) => item.level), [1, 2, 3, 4])
  assert.equal(prosodyLabel(1), 'Nível 1 · Muitas pausas')
  assert.equal(prosodyLabel(2), 'Nível 2 · Pausas frequentes')
  assert.equal(prosodyLabel(3), 'Nível 3 · Leitura contínua')
  assert.equal(prosodyLabel(4), 'Nível 4 · Contínua, com variação de voz')
  assert.equal(prosodyLabel(0), 'Sem nível')
})

test('token incerto ou com erro entra no destaque da revisão', () => {
  assert.equal(needsReviewHighlight({ status: 'correct', confidence: 0.99 }), false)
  assert.equal(needsReviewHighlight({ status: 'substitution', confidence: 0.9 }), true)
  assert.equal(needsReviewHighlight({ status: 'correct', confidence: 0.4 }), true)
  assert.equal(needsReviewHighlight({ status: 'correct', confidence: 0.99, flags: ['overlapping_speech'] }), true)
  assert.equal(needsReviewHighlight({ status: 'correct', confidence: 0.99, flags: ['regional_variation'] }), true)
  assert.equal(needsReviewHighlight({ status: 'correct', confidence: 0.65 }, 0.6), false)
  assert.equal(needsReviewHighlight({ status: 'correct', confidence: 0.55 }, 0.6), true)
})

test('WAV gerado começa com RIFF/WAVE', async () => {
  const blob = encodeWav([0, 0.1, -0.1, 0], 16000)
  const head = new Uint8Array(await blob.arrayBuffer()).slice(0, 12)
  assert.equal(String.fromCharCode(...head.slice(0, 4)), 'RIFF')
  assert.equal(String.fromCharCode(...head.slice(8, 12)), 'WAVE')
})

test('captura alvo 60s com teto hard de 120s', () => {
  assert.equal(captureShouldStop(59), false)
  assert.equal(captureShouldStop(60), false)
  assert.equal(captureShouldStop(119), false)
  assert.equal(captureShouldStop(120), true)
})

test('relógio da leitura usa m:ss', () => {
  assert.equal(formatCaptureClock(0), '0:00')
  assert.equal(formatCaptureClock(7), '0:07')
  assert.equal(formatCaptureClock(60), '1:00')
  assert.equal(formatCaptureClock(120), '2:00')
})

test('orientação da leitura muda depois de 60s e no teto', () => {
  assert.match(captureHint(12), /Terminei de ler/)
  assert.match(captureHint(60), /terminar a frase/)
  assert.match(captureHint(120), /tempo acabou/)
})

test('apoio e áudio inválido falam com o aluno, sem código técnico', () => {
  assert.equal(accessibilitySupportLabel(['extended_time']), 'Você tem tempo estendido para esta leitura.')
  assert.equal(accessibilitySupportLabel([]), '')
  assert.match(invalidAudioMessage('no_speech_recognized'), /Não ouvimos/)
  assert.match(invalidAudioMessage('snr_below_threshold'), /barulhento/)
  assert.doesNotMatch(invalidAudioMessage('silence_or_low_gain'), /silence|invalid/)
})

test('fila offline cifra o áudio e retoma pela sessão', async () => {
  const packed = await encryptUploadPayload('sess_1', new Uint8Array([1, 2, 3, 4]))
  assert.equal(packed.sessionId, 'sess_1')
  assert.ok(packed.ciphertext)
  assert.notEqual(packed.ciphertext, 'AQIDBA==')
  const plain = await decryptUploadPayload(packed)
  assert.deepEqual([...plain], [1, 2, 3, 4])
})

test('atalho de status percorre a taxonomia do PRD', () => {
  assert.equal(nextTokenStatus('correct'), 'substitution')
  assert.equal(nextTokenStatus('hesitation'), 'correct')
})

test('chip da troca mostra a palavra esperada e a palavra dita', () => {
  assert.equal(tokenChipText({ status: 'substitution', expected: 'manhã', spoken: 'Amanhã' }), 'manhã → Amanhã')
  assert.equal(tokenChipText({ status: 'substitution', expected: 'rabo', spoken: 'rato' }), 'rabo → rato')
  assert.equal(tokenChipText({ status: 'correct', expected: 'manhã', spoken: 'manhã' }), 'manhã')
  assert.equal(tokenChipText({ status: 'substitution', expected: 'manhã', spoken: '' }), 'manhã')
  assert.equal(tokenChipText({ status: 'omission', expected: 'muito' }), 'muito')
  assert.equal(tokenChipText({ status: 'substitution', expected: 'Totó', spoken: 'Totó' }), 'Totó')
})

test('legenda da revisão nomeia cada status do trecho em português', () => {
  assert.equal(tokenStatusLabel('correct'), 'Correto')
  assert.equal(tokenStatusLabel('hesitation'), 'Hesitação')
  assert.equal(tokenStatusLabel('insertion'), 'Inserção')
  assert.equal(tokenStatusLabel('substitution'), 'Troca')
  assert.equal(tokenStatusLabel('omission'), 'Omissão')
  assert.equal(tokenStatusLabel('repetition'), 'Repetição')
  assert.equal(tokenStatusLabel('self_correction'), 'Autocorreção')
  assert.equal(tokenStatusLabel('syllabification'), 'Silabação')
  assert.equal(tokenStatusLabel('unknown'), 'Sem status')
  assert.deepEqual(TOKEN_LEGEND.map((item) => item.status), [
    'correct',
    'substitution',
    'omission',
    'insertion',
    'repetition',
    'self_correction',
    'syllabification',
    'hesitation',
  ])
  assert.equal(TOKEN_LEGEND[0].label, 'Correto')
  assert.equal(TOKEN_LEGEND.find((item) => item.status === 'hesitation').label, 'Hesitação')
})

test('leitura enviada entra na lista do professor com nome e faixa da IA', () => {
  const rows = teacherReadingRows([
    {
      id: 'sess_1',
      state: 'pending_teacher_review',
      student_ref: 'stu_ana',
      class_id: 'cls_6a',
      current: { classification: { suggested_tier: 'leitor_fluente', needs_priority_review: true } },
    },
  ], { names: { stu_ana: 'Ana Beatriz' }, classes: { cls_6a: '6º A' } })
  assert.equal(rows.length, 1)
  assert.equal(rows[0].studentName, 'Ana Beatriz')
  assert.equal(rows[0].className, '6º A')
  assert.equal(rows[0].classification, 'Leitor fluente · sugerida pela IA')
  assert.equal(rows[0].action, 'Revisar')
  assert.equal(rows[0].priority, true)
})

test('faixa escolhida pelo professor vale na lista', () => {
  const rows = teacherReadingRows([
    {
      id: 'sess_1',
      state: 'pending_teacher_review',
      student_ref: 'stu_ana',
      class_id: 'cls_6a',
      current: { classification: { suggested_tier: 'leitor_fluente', tier: 'leitor_em_desenvolvimento' } },
    },
  ], { names: { stu_ana: 'Ana Beatriz' }, classes: { cls_6a: '6º A' } })
  assert.equal(rows[0].classification, 'Leitor em desenvolvimento · decidida por você')
})

test('IA ainda analisando não inventa faixa', () => {
  const rows = teacherReadingRows([
    { id: 'sess_2', state: 'processing_ai', student_ref: 'stu_ana', class_id: 'cls_6a' },
  ], { names: { stu_ana: 'Ana Beatriz' }, classes: { cls_6a: '6º A' } })
  assert.equal(rows[0].classification, 'IA analisando')
  assert.equal(rows[0].action, '')
})

test('sessão ainda sem envio fica fora da lista de leituras enviadas', () => {
  const sessions = [
    { id: 'sess_wait', state: 'created', student_ref: 'stu_ana', class_id: 'cls_6a' },
    { id: 'sess_sent', state: 'invalid_audio', student_ref: 'stu_bia', class_id: 'cls_6a' },
  ]
  const sent = teacherReadingRows(sessions, { names: { stu_bia: 'Bia' }, classes: { cls_6a: '6º A' } })
  const waiting = teacherWaitingRows(sessions, { names: { stu_ana: 'Ana Beatriz' }, classes: { cls_6a: '6º A' } })
  assert.equal(sent.length, 1)
  assert.equal(sent[0].classification, 'Sem classificação')
  assert.equal(waiting.length, 1)
  assert.equal(waiting[0].studentName, 'Ana Beatriz')
})

test('filtro de turma e nome ausente não quebram a lista', () => {
  const sessions = [
    { id: 'a', state: 'consolidated', student_ref: 'stu_x', class_id: 'cls_6a', final_snapshot: { classification: { suggested_tier: 'pre_leitor' } } },
    { id: 'b', state: 'pending_teacher_review', student_ref: 'stu_y', class_id: 'cls_6b', current: { classification: { suggested_tier: 'leitor_iniciante' } } },
  ]
  const rows = teacherReadingRows(sessions, { classId: 'cls_6a' })
  assert.equal(rows.length, 1)
  assert.equal(rows[0].studentName, 'Aluno')
  assert.equal(rows[0].classification, 'Pré-leitor')
})

test('texto digitado ignora espaço nas pontas e recusa vazio', () => {
  assert.equal(typedReadingText('  O sol aparece.  '), 'O sol aparece.')
  assert.equal(typedReadingText('   '), '')
})

test('envio da leitura usa só os alunos marcados, sem repetir', () => {
  assert.deepEqual(selectedStudents(['stu_b', 'stu_a', 'stu_b', '']), ['stu_b', 'stu_a'])
  assert.deepEqual(selectedStudents([]), [])
})

test('lista de palavras aceita linha, vírgula e espaço', () => {
  assert.deepEqual(parseWordList('casa, bola\npato'), ['casa', 'bola', 'pato'])
  assert.deepEqual(parseWordList('  '), [])
})

test('lista de leitura fica em sequência, sem separador de linha', () => {
  assert.deepEqual(readingWords('Bola\n-\nCasa\n-\nGato'), ['Bola', 'Casa', 'Gato'])
  assert.deepEqual(readingWords('casa, bola pato'), ['casa', 'bola', 'pato'])
  assert.deepEqual(readingWords('guarda-chuva\n-\nbola'), ['guarda-chuva', 'bola'])
  assert.deepEqual(readingWords('  '), [])
})

test('professor separa textos publicados das listas de palavras', () => {
  const items = [
    { id: 't1', status: 'published', current_version_id: 't1_v1', kind: 'text' },
    { id: 'w1', status: 'published', current_version_id: 'w1_v1', kind: 'words' },
    { id: 'w2', status: 'draft', current_version_id: '', kind: 'words' },
    { id: 't2', status: 'published', current_version_id: 't2_v1' },
  ]
  assert.deepEqual(publishedMaterials(items, 'text').map((t) => t.id), ['t1', 't2'])
  assert.deepEqual(publishedMaterials(items, 'words').map((t) => t.id), ['w1'])
})

test('recorte da ficha separa bimestre, janela do ano e últimas leituras', () => {
  const readings = [
    { id: 'a', created_at: '2026-03-10T12:00:00Z', window_id: 'janela_2026', assessment_type: 'text', consolidated: true },
    { id: 'b', created_at: '2026-05-20T12:00:00Z', window_id: 'janela_2026', assessment_type: 'text', consolidated: true },
    { id: 'c', created_at: '2026-05-21T12:00:00Z', window_id: 'janela_2026', assessment_type: 'words', consolidated: true },
    { id: 'd', created_at: '2026-08-02T12:00:00Z', window_id: 'janela_2026', assessment_type: 'text', consolidated: true },
    { id: 'e', created_at: '2025-11-02T12:00:00Z', window_id: 'janela_2025', assessment_type: 'text', consolidated: true },
  ]
  const period = { start: '2026-04-16', end: '2026-06-30' }
  assert.deepEqual(
    filterProgressReadings(readings, { scope: 'bimestre', period, kind: 'text' }).map((r) => r.id),
    ['b'],
  )
  assert.deepEqual(
    filterProgressReadings(readings, { scope: 'ano', windowId: 'janela_2026', kind: 'text' }).map((r) => r.id),
    ['a', 'b', 'd'],
  )
  assert.deepEqual(
    filterProgressReadings(readings, { scope: 'ultimas', lastN: 2, kind: 'text' }).map((r) => r.id),
    ['b', 'd'],
  )
})

test('gráfico da ficha posiciona precisão e PCPM das leituras revisadas', () => {
  const curve = [
    { id: '1', accuracy_pct: 73.7, pcpm: 33, ppm: 40, tier: 'pre_leitor', created_at: '2026-12-26T18:55:10Z' },
    { id: '2', accuracy_pct: 100, pcpm: 66.3, ppm: 70, tier: 'pre_leitor', created_at: '2026-12-26T19:20:11Z' },
    { id: '3', accuracy_pct: 95.4, pcpm: 75.7, ppm: 79.4, tier: 'leitor_em_desenvolvimento', created_at: '2026-12-26T19:29:43Z' },
  ]
  const accuracy = progressChart(curve, 'accuracy_pct')
  assert.equal(accuracy.ceiling, 100)
  assert.equal(accuracy.points.length, 3)
  assert.equal(accuracy.points[0].x, 0)
  assert.equal(accuracy.points[2].x, 1)
  assert.equal(accuracy.points[1].y, 1)
  const pcpm = progressChart(curve, 'pcpm')
  assert.equal(pcpm.ceiling, 75.7)
  assert.equal(pcpm.points[2].y, 1)
  const single = progressChart([curve[0]], 'accuracy_pct')
  assert.equal(single.points[0].x, 0.5)
  assert.deepEqual(progressChart([], 'accuracy_pct').points, [])
})

test('eixo do gráfico usa horário quando as leituras são do mesmo dia', () => {
  const sameDay = [
    { created_at: '2026-12-26T18:55:10Z' },
    { created_at: '2026-12-26T19:20:11Z' },
  ]
  const time = (iso) => new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })
  const day = (iso) => new Date(iso).toLocaleDateString('pt-BR', { day: '2-digit', month: '2-digit' })
  assert.equal(progressChartAxisLabel(sameDay[0].created_at, sameDay), time(sameDay[0].created_at))
  assert.equal(progressChartAxisLabel(sameDay[1].created_at, sameDay), time(sameDay[1].created_at))
  const otherDay = [
    { created_at: '2026-12-26T18:55:10Z' },
    { created_at: '2026-12-27T12:00:00Z' },
  ]
  assert.equal(progressChartAxisLabel(otherDay[0].created_at, otherDay), day(otherDay[0].created_at))
  assert.equal(progressChartAxisLabel('', sameDay), '')
})

test('eixo do gráfico mostra no máximo seis marcas', () => {
  assert.deepEqual(progressChartTickIndexes(0), [])
  assert.deepEqual(progressChartTickIndexes(3), [0, 1, 2])
  assert.deepEqual(progressChartTickIndexes(6), [0, 1, 2, 3, 4, 5])
  assert.deepEqual(progressChartTickIndexes(10), [0, 2, 5, 7, 9])
})

test('barra de dificuldade acompanha a taxa real, inclusive abaixo de 5%', () => {
  assert.equal(difficultyBarPercent(0), 0)
  assert.equal(difficultyBarPercent(0.025), 2.5)
  assert.equal(difficultyBarPercent(0.008), 0.8)
  assert.equal(difficultyBarPercent(1.2), 100)
  assert.equal(difficultyBarPercent(-0.1), 0)
})

test('ficha destaca leituras que ainda esperam revisão', () => {
  const readings = [
    { id: 'a', state: 'pending_teacher_review' },
    { id: 'b', state: 'consolidated' },
    { id: 'c', state: 'teacher_adjusted' },
    { id: 'd', state: 'created' },
  ]
  assert.deepEqual(pendingProgressReadings(readings).map((row) => row.id), ['a', 'c'])
})

test('curva e comparação usam só leituras consolidadas do mesmo tipo', () => {
  const readings = [
    { id: '1', created_at: '2026-05-01T12:00:00Z', assessment_type: 'text', consolidated: true, accuracy_pct: 80, ppm: 40, tier: 'leitor_iniciante' },
    { id: '2', created_at: '2026-05-10T12:00:00Z', assessment_type: 'text', consolidated: false, accuracy_pct: 99, ppm: 90, tier: 'leitor_fluente' },
    { id: '3', created_at: '2026-05-20T12:00:00Z', assessment_type: 'text', consolidated: true, accuracy_pct: 92, ppm: 55, tier: 'leitor_em_desenvolvimento' },
    { id: '4', created_at: '2026-05-21T12:00:00Z', assessment_type: 'words', consolidated: true, accuracy_pct: 70, ppm: 0, tier: 'leitor_iniciante' },
  ]
  assert.deepEqual(progressCurve(readings, 'text').map((p) => p.id), ['1', '3'])
  const cmp = compareProgress(readings, 'text')
  assert.equal(cmp.previous.id, '1')
  assert.equal(cmp.current.id, '3')
  assert.equal(cmp.accuracyDelta, 12)
  assert.equal(compareProgress(readings, 'words'), null)
})

test('perfil de dificuldade e cobertura da ficha', () => {
  const readings = [
    { id: '1', consolidated: true, assessment_type: 'text', omission_rate: 0.2, syllabification_rate: 0.1, hesitation_rate: 0.05, repetition_rate: 0.04, self_correction_rate: 0.02 },
    { id: '2', consolidated: true, assessment_type: 'text', omission_rate: 0.1, syllabification_rate: 0.3, hesitation_rate: 0.01, repetition_rate: 0.02, self_correction_rate: 0.08 },
    { id: '3', consolidated: false, assessment_type: 'text', state: 'pending_teacher_review' },
    { id: '4', consolidated: false, assessment_type: 'words', state: 'created' },
  ]
  const profile = difficultyProfile(readings, 'text')
  assert.equal(profile[0].key, 'syllabification_rate')
  assert.equal(profile[0].value, 0.2)
  const cov = coverageProfile(readings)
  assert.deepEqual(cov, { requested: 4, consolidated: 2, reviewing: 1, waiting: 1 })
})

test('bimestre atual sai do calendário da escola', () => {
  const periods = [
    { id: '2026-1', name: '1º bimestre', start: '2026-02-01', end: '2026-04-15' },
    { id: '2026-2', name: '2º bimestre', start: '2026-04-16', end: '2026-06-30' },
  ]
  assert.equal(currentPeriod(periods, '2026-05-20').id, '2026-2')
  assert.equal(currentPeriod(periods, '2026-01-10'), null)
})

test('lista de alunos da turma mostra a última faixa consolidada', () => {
  const students = [{ id: 'stu_a', name: 'Ana' }, { id: 'stu_b', name: 'Bruno' }]
  const sessions = [
    { id: 's1', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', created_at: '2026-05-01T12:00:00Z', assessment_type: 'text', final_snapshot: { classification: { suggested_tier: 'leitor_iniciante' } } },
    { id: 's2', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', created_at: '2026-05-20T12:00:00Z', assessment_type: 'text', final_snapshot: { classification: { suggested_tier: 'leitor_em_desenvolvimento' } } },
    { id: 's3', student_ref: 'stu_b', class_id: 'cls', state: 'pending_teacher_review' },
  ]
  const rows = teacherStudentRows(students, sessions, { classId: 'cls' })
  assert.equal(rows[0].name, 'Ana')
  assert.equal(rows[0].tierLabel, 'Leitor em desenvolvimento')
  assert.equal(rows[0].reviewCount, 0)
  assert.equal(rows[1].name, 'Bruno')
  assert.equal(rows[1].tierLabel, 'Ainda sem faixa')
  assert.equal(rows[1].reviewCount, 1)
})

test('fila offline guarda e retoma o upload pela sessão', () => {
  const mem = new Map()
  const storage = { getItem: (k) => mem.get(k) ?? null, setItem: (k, v) => mem.set(k, v) }
  enqueueUpload({ sessionId: 'sess_1', checksum: 'abc' }, storage)
  assert.equal(readUploadQueue(storage)[0].sessionId, 'sess_1')
  dequeueUpload('sess_1', storage)
  assert.deepEqual(readUploadQueue(storage), [])
})
