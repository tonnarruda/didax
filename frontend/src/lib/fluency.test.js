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
  readingParagraphs,
  readingWordCount,
  remainingCaptureSeconds,
  studentFluencyTasks,
  studentFluencyTaskTitle,
  studentFluencyTaskKind,
  studentFluencyTaskType,
  studentFluencyGradeLabel,
  studentSelectedFluencyTask,
  studentCanReadFluencyTask,
  studentFluencyListItem,
  studentFluencyListItems,
  wordDeck,
  studentFluencyWhen,
  nextWordIndex,
  wordListProgress,
  wordSaidAndPaused,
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
  filterPublishedMaterials,
  materialExcerpt,
  materialMeta,
  selectedStudents,
  typedReadingText,
  teacherReadingRows,
  teacherStudentRows,
  teacherStudentBoard,
  teacherWaitingRows,
  teacherDashboard,
  teacherActivities,
  teacherActivityDetail,
  teacherReports,
  teacherStudentDiagnosis,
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
  studentShowsTimer,
  readingWindowState,
  readingWindowMessage,
  localInputToISO,
  scheduleProblem,
  defaultReadingSchedule,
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
  assert.match(captureHint(12), /Parar e Enviar/)
  assert.match(captureHint(60), /terminar a frase/)
  assert.match(captureHint(120), /tempo acabou/)
})

test('tempo restante da leitura conta até 60 segundos', () => {
  assert.equal(remainingCaptureSeconds(0), 60)
  assert.equal(remainingCaptureSeconds(18), 42)
  assert.equal(remainingCaptureSeconds(60), 0)
  assert.equal(remainingCaptureSeconds(75), 0)
})

test('lista de palavras avança uma de cada vez e mostra o progresso', () => {
  assert.equal(nextWordIndex(0, 20), 1)
  assert.equal(nextWordIndex(18, 20), 19)
  assert.equal(nextWordIndex(19, 20), 19)
  assert.equal(nextWordIndex(0, 0), 0)
  assert.equal(wordListProgress(3, 20, 3), 'Palavra 4 de 20 · 3º ano')
  assert.equal(wordListProgress(0, 8, 0), 'Palavra 1 de 8')
  assert.equal(wordListProgress(0, 0, 0), 'Palavra 1 de 0')
})

test('a lista avança quando a palavra foi dita e houve pausa', () => {
  assert.equal(wordSaidAndPaused({ heardSpeech: false, speaking: false, silentMs: 900 }), false)
  assert.equal(wordSaidAndPaused({ heardSpeech: true, speaking: true, silentMs: 0 }), false)
  assert.equal(wordSaidAndPaused({ heardSpeech: true, speaking: false, silentMs: 400 }), false)
  assert.equal(wordSaidAndPaused({ heardSpeech: true, speaking: false, silentMs: 700 }), true)
})

test('aluno vê todas as tarefas de fluência pendentes', () => {
  const items = [
    { id: 's1', title: 'O gato', assessment_type: 'text' },
    { id: 's2', title: 'casa, bola', assessment_type: 'words' },
    { id: 's3', title: 'A pipa', assessment_type: 'text' },
  ]
  assert.equal(studentFluencyTasks(items).length, 3)
  assert.deepEqual(studentFluencyTasks(items).map((item) => item.id), ['s1', 's2', 's3'])
  assert.deepEqual(studentFluencyTasks([]), [])
  assert.deepEqual(studentFluencyTasks(null), [])
  assert.deepEqual(studentFluencyTasks([{ title: 'sem id' }, items[0]]).map((item) => item.id), ['s1'])
})

test('tarefa do aluno mostra o título e o tipo da leitura', () => {
  assert.equal(studentFluencyTaskTitle({ title: 'O gato', assessment_type: 'text' }), 'O gato')
  assert.equal(studentFluencyTaskTitle({ text_body: 'O gato subiu no telhado.', assessment_type: 'text' }), 'O gato subiu no telhado.')
  assert.equal(studentFluencyTaskTitle({ text_body: 'casa\nbola\npato', assessment_type: 'words' }), 'casa, bola, pato')
  assert.equal(studentFluencyTaskTitle({ assessment_type: 'words' }), 'Lista de palavras')
  assert.equal(studentFluencyTaskTitle({}), 'Leitura')
  assert.equal(studentFluencyTaskKind({ assessment_type: 'words' }), 'Leitura de palavras')
  assert.equal(studentFluencyTaskKind({ assessment_type: 'text' }), 'Leitura de texto')
  assert.equal(studentFluencyTaskKind({}), 'Leitura de texto')
  assert.equal(studentFluencyTaskKind({ assessment_type: 'text', grade: 1 }), 'Leitura de texto · 1º ano')
  assert.equal(studentFluencyTaskKind({ assessment_type: 'words', grade: 3 }), 'Leitura de palavras · 3º ano')
  assert.equal(studentFluencyTaskType({ assessment_type: 'words' }), 'Leitura de palavras')
  assert.equal(studentFluencyTaskType({ assessment_type: 'text' }), 'Leitura de texto')
  assert.equal(studentFluencyTaskType({}), 'Leitura de texto')
  assert.equal(studentFluencyGradeLabel({ grade: 1 }), '1º ano')
  assert.equal(studentFluencyGradeLabel({ grade: 3 }), '3º ano')
  assert.equal(studentFluencyGradeLabel({}), '')
})

test('aluno abre só a tarefa escolhida na lista', () => {
  const items = [
    { id: 's1', title: 'O gato' },
    { id: 's2', title: 'casa, bola' },
    { id: 's3', title: 'A pipa' },
  ]
  assert.equal(studentSelectedFluencyTask(items, 's2').title, 'casa, bola')
  assert.equal(studentSelectedFluencyTask(items, ''), null)
  assert.equal(studentSelectedFluencyTask(items, 'sumiu'), null)
  assert.equal(studentSelectedFluencyTask([], 's1'), null)
})

test('aluno só começa a leitura pendente ou com áudio inválido', () => {
  assert.equal(studentCanReadFluencyTask({ id: 's1', state: 'created' }), true)
  assert.equal(studentCanReadFluencyTask({ id: 's2', state: 'invalid_audio' }), true)
  assert.equal(studentCanReadFluencyTask({ id: 's3', state: 'processing_ai' }), false)
  assert.equal(studentCanReadFluencyTask({ id: 's4', state: 'consolidated' }), false)
  assert.equal(studentCanReadFluencyTask(null), false)
})

test('lista do aluno mostra estado, ação e precisão só depois da consolidação', () => {
  const pending = studentFluencyListItem({
    id: 's1', title: 'O gato subiu no telhado', assessment_type: 'text', grade: 1,
    state: 'created', created_at: '2026-12-24T14:32:00Z',
  })
  assert.equal(pending.kind, 'Leitura de texto')
  assert.equal(pending.kindKey, 'text')
  assert.equal(pending.gradeLabel, '1º ano')
  assert.equal(pending.status, 'todo')
  assert.equal(pending.statusLabel, 'Para ler')
  assert.equal(pending.action, 'read')
  assert.equal(pending.actionLabel, 'Ler')
  assert.equal(pending.accuracy, null)
  assert.equal(pending.accuracyLabel, '')

  const retry = studentFluencyListItem({ id: 's2', state: 'invalid_audio', assessment_type: 'words' })
  assert.equal(retry.kind, 'Leitura de palavras')
  assert.equal(retry.kindKey, 'words')
  assert.equal(retry.statusLabel, 'Ler de novo')
  assert.equal(retry.actionLabel, 'Ler de novo')

  const processing = studentFluencyListItem({ id: 's3', state: 'processing_ai', created_at: '2026-12-23T16:10:00Z' })
  assert.equal(processing.status, 'waiting')
  assert.equal(processing.statusLabel, 'Aguardando o professor')
  assert.equal(processing.action, 'follow')
  assert.equal(processing.actionLabel, 'Acompanhar')
  assert.equal(processing.accuracy, null)
  assert.equal(processing.accuracyLabel, 'Aguardando resultado')

  const review = studentFluencyListItem({
    id: 's4', state: 'pending_teacher_review', accuracy_pct: 76, created_at: '2026-12-22T10:45:00Z',
  })
  assert.equal(review.status, 'waiting')
  assert.equal(review.statusLabel, 'Aguardando o professor')
  assert.equal(review.action, 'follow')
  assert.equal(review.accuracy, null)

  const done = studentFluencyListItem({
    id: 's5', state: 'consolidated', accuracy_pct: 92.4, created_at: '2026-12-24T14:32:00Z',
  })
  assert.equal(done.status, 'done')
  assert.equal(done.statusLabel, 'Concluída')
  assert.equal(done.action, 'result')
  assert.equal(done.actionLabel, 'Ver resultado')
  assert.equal(done.accuracy, 92)
  assert.equal(done.accuracyLabel, 'Precisão')

  const purged = studentFluencyListItem({ id: 's6', state: 'audio_purged', accuracy_pct: 89 })
  assert.equal(purged.status, 'done')
  assert.equal(purged.accuracy, 89)
})

test('lista do aluno ordena o que falta ler primeiro e esconde cancelada', () => {
  const items = studentFluencyListItems([
    { id: 'done', state: 'consolidated', created_at: '2026-12-24T14:32:00Z' },
    { id: 'gone', state: 'cancelled', created_at: '2026-12-25T10:00:00Z' },
    { id: 'todo', state: 'created', created_at: '2026-12-20T09:00:00Z' },
    { id: 'review', state: 'pending_teacher_review', created_at: '2026-12-22T10:45:00Z' },
    { id: 'run', state: 'audio_validated', created_at: '2026-12-23T16:10:00Z' },
  ])
  assert.deepEqual(items.map((item) => item.id), ['todo', 'run', 'review', 'done'])
})

test('lista do aluno só mostra o título real depois da leitura concluída', () => {
  const items = studentFluencyListItems([
    { id: 'w2', state: 'created', assessment_type: 'words', title: 'casa, bola', created_at: '2026-12-22T09:00:00Z' },
    { id: 'w1', state: 'consolidated', assessment_type: 'words', title: 'pato, mesa', created_at: '2026-12-20T09:00:00Z' },
    { id: 't1', state: 'invalid_audio', title: 'A pipa voou.', created_at: '2026-12-21T09:00:00Z' },
    { id: 't2', state: 'audio_validated', title: 'O gato subiu.', created_at: '2026-12-23T09:00:00Z' },
  ])
  const titles = Object.fromEntries(items.map((item) => [item.id, item.title]))
  assert.deepEqual(titles, { w1: 'pato, mesa', w2: 'Lista de palavras 2', t1: 'Texto 1', t2: 'Texto 2' })
})

test('lista de palavras não entrega as próximas palavras', () => {
  assert.deepEqual(wordDeck(['casa', 'bola', 'pato'], 1), [
    { word: 'casa', state: 'done' },
    { word: 'bola', state: 'now' },
    { word: '', state: 'next' },
  ])
  assert.deepEqual(wordDeck(['casa', 'bola'], 0).map((item) => item.word), ['casa', ''])
  assert.deepEqual(wordDeck([], 0), [])
})

test('data da leitura do aluno usa dia e hora', () => {
  assert.equal(studentFluencyWhen(''), '')
  assert.equal(studentFluencyWhen('data-ruim'), '')
  const label = studentFluencyWhen('2026-12-24T14:32:00')
  assert.match(label, /24\/12\/2026/)
  assert.match(label, /14:32/)
})

test('texto da leitura separa parágrafos e conta as palavras', () => {
  assert.deepEqual(
    readingParagraphs('Havia uma garça.\n\n— Ei, compadre.\nO jacaré respondeu.'),
    ['Havia uma garça.', '— Ei, compadre.', 'O jacaré respondeu.'],
  )
  assert.deepEqual(readingParagraphs('   '), [])
  assert.equal(readingWordCount({ word_count: 142, text_body: 'uma duas' }), 142)
  assert.equal(readingWordCount({ text_body: 'O jacaré abriu um olho.' }), 5)
  assert.equal(readingWordCount({}), 0)
})

test('cronômetro do aluno vem ligado, salvo quando o professor desliga', () => {
  assert.equal(studentShowsTimer({}), true)
  assert.equal(studentShowsTimer({ show_timer: true }), true)
  assert.equal(studentShowsTimer({ show_timer: false }), false)
})

test('prazo da leitura diz se ainda não começou, se está aberta ou se acabou', () => {
  const now = Date.parse('2026-05-20T14:00:00Z')
  assert.equal(readingWindowState({}, now), 'open')
  assert.equal(readingWindowState({ starts_at: '2026-05-21T08:00:00Z' }, now), 'not_started')
  assert.equal(readingWindowState({ due_at: '2026-05-19T18:00:00Z' }, now), 'closed')
  assert.equal(readingWindowState({ starts_at: '2026-05-20T08:00:00Z', due_at: '2026-05-21T18:00:00Z' }, now), 'open')
  assert.match(readingWindowMessage({ starts_at: '2026-05-21T08:00:00Z' }, now), /começa/)
  assert.match(readingWindowMessage({ due_at: '2026-05-19T18:00:00Z' }, now), /prazo/)
  assert.equal(readingWindowMessage({}, now), '')
})

test('início padrão é a criação e o prazo vem 7 dias depois', () => {
  const now = new Date(2026, 11, 26, 21, 44)
  assert.deepEqual(defaultReadingSchedule(now), {
    startsAt: '2026-12-26T21:44',
    dueAt: '2027-01-02T21:44',
  })
})

test('prazo local vira ISO e recusa entrega antes do início', () => {
  assert.equal(localInputToISO(''), '')
  assert.match(localInputToISO('2026-05-21T08:00'), /2026-05-21T/)
  assert.equal(scheduleProblem('', ''), '')
  assert.match(scheduleProblem('2026-05-22T18:00', '2026-05-21T08:00'), /depois/)
  assert.equal(scheduleProblem('2026-05-21T08:00', '2026-05-22T18:00'), '')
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

test('sem motor, a leitura enviada aparece como análise indisponível', () => {
  const rows = teacherReadingRows([
    { id: 's1', state: 'audio_validated', student_ref: 'a', class_id: 'c', analysis_available: false },
    { id: 's2', state: 'dead_letter', student_ref: 'b', class_id: 'c', analysis_available: false },
  ])
  assert.deepEqual(rows.map((row) => row.classification), ['Análise indisponível', 'Análise indisponível'])
  assert.equal(rows.some((row) => row.canReprocess), false)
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

test('busca do material publicado filtra título, corpo e ano', () => {
  const items = [
    { id: 't1', title: 'O jacaré', body: 'Havia um jacaré.', grade: 3 },
    { id: 't2', title: 'A casa', body: 'A casa é azul.', grade: 1 },
  ]
  assert.deepEqual(filterPublishedMaterials(items, { query: 'jacaré' }).map((t) => t.id), ['t1'])
  assert.deepEqual(filterPublishedMaterials(items, { grade: '1' }).map((t) => t.id), ['t2'])
  assert.deepEqual(filterPublishedMaterials(items, { query: 'azul', grade: 3 }).map((t) => t.id), [])
  assert.deepEqual(filterPublishedMaterials(items, {}).map((t) => t.id), ['t1', 't2'])
})

test('cartão do material mostra ano, palavras e BNCC', () => {
  assert.equal(materialMeta({ grade: 3, word_count: 142, bncc_codes: ['EF35LP01', 'EF03LP05'] }), '3º ano · 142 palavras · BNCC: EF35LP01, EF03LP05')
  assert.equal(materialMeta({ grade: 1, word_count: 8 }), '1º ano · 8 palavras')
  assert.equal(materialExcerpt('Havia uma garça.\nTodos os dias.', 12), 'Havia uma…')
  assert.equal(materialExcerpt('Curto', 12), 'Curto')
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

test('painel de alunos resume participação, PCPM e atenção da turma', () => {
  const students = [
    { id: 'stu_a', name: 'Ana', registration_code: 'A1' },
    { id: 'stu_b', name: 'Bruno' },
    { id: 'stu_c', name: 'Caio' },
  ]
  const sessions = [
    {
      id: 's1', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', created_at: '2026-05-20T12:00:00Z',
      assessment_type: 'text', title: 'O jabuti',
      final_snapshot: { metrics: { accuracy_pct: 94, pcpm: 82 }, classification: { tier: 'leitor_fluente' } },
    },
    {
      id: 's2', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', created_at: '2026-05-21T12:00:00Z',
      assessment_type: 'text', title: 'A tartaruga',
      final_snapshot: { metrics: { accuracy_pct: 90, pcpm: 70 }, classification: { tier: 'leitor_fluente' } },
    },
    {
      id: 's3', student_ref: 'stu_b', class_id: 'cls', state: 'consolidated', created_at: '2026-05-20T13:00:00Z',
      assessment_type: 'text', title: 'O jabuti',
      final_snapshot: { metrics: { accuracy_pct: 78, pcpm: 40 }, classification: { tier: 'pre_leitor' } },
    },
    { id: 's4', student_ref: 'stu_c', class_id: 'cls', state: 'pending_teacher_review', created_at: '2026-05-22T12:00:00Z', title: 'Diagnóstico' },
    { id: 's5', student_ref: 'stu_c', class_id: 'cls', state: 'created', created_at: '2026-05-23T12:00:00Z' },
  ]
  const board = teacherStudentBoard(students, sessions, { classId: 'cls', className: '1º ano A' })
  assert.equal(board.total, 3)
  assert.equal(board.className, '1º ano A')
  assert.equal(board.participationPct, 100)
  assert.equal(board.avgPcpm, 64)
  assert.equal(board.priorityCount, 1)
  const ana = board.items.find((row) => row.id === 'stu_a')
  assert.equal(ana.registrationCode, 'A1')
  assert.equal(ana.avgPcpm, 76)
  assert.equal(ana.avgAccuracy, 92)
  assert.equal(ana.submitted, 2)
  assert.equal(ana.asked, 2)
  assert.equal(ana.lastAudio.id, 's2')
  assert.equal(ana.lastAudio.title, 'A tartaruga')
  assert.equal(teacherStudentBoard(students, sessions, { classId: 'cls', query: 'bru' }).items[0].name, 'Bruno')
  assert.equal(teacherStudentBoard(students, sessions, { classId: 'cls', tier: 'pre_leitor' }).items.length, 1)
  assert.equal(teacherStudentBoard(students, sessions, { classId: 'cls', status: 'revisar' }).items[0].name, 'Caio')
  assert.equal(teacherStudentBoard([], [], {}).total, 0)
})

test('dashboard do professor resume participação, PCPM e faixas consolidadas', () => {
  const sessions = [
    {
      id: 's1', student_ref: 'a', class_id: 'c1', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-26T18:00:00Z', title: 'O jabuti',
      final_snapshot: { metrics: { accuracy_pct: 90, pcpm: 40, ppm: 44 }, classification: { tier: 'pre_leitor' }, prosody: { suggested_level: 2 } },
    },
    {
      id: 's2', student_ref: 'b', class_id: 'c1', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-26T19:00:00Z', title: 'O jabuti',
      final_snapshot: { metrics: { accuracy_pct: 96, pcpm: 80, ppm: 82 }, classification: { tier: 'leitor_fluente' }, prosody: { suggested_level: 3 } },
    },
    {
      id: 's3', student_ref: 'c', class_id: 'c1', state: 'pending_teacher_review', assessment_type: 'text',
      created_at: '2026-12-26T19:10:00Z', title: 'O jabuti',
      current: { metrics: { accuracy_pct: 70, pcpm: 30 }, classification: { tier: 'leitor_iniciante', suggested_tier: 'leitor_iniciante' } },
      audio: { duration_s: 62 },
    },
    { id: 's4', student_ref: 'd', class_id: 'c1', state: 'created', assessment_type: 'words', created_at: '2026-12-26T19:20:00Z' },
    {
      id: 's5', student_ref: 'a', class_id: 'c2', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-26T17:00:00Z',
      final_snapshot: { metrics: { accuracy_pct: 99, pcpm: 100 }, classification: { tier: 'leitor_fluente' } },
    },
  ]
  const students = [{ id: 'a' }, { id: 'b' }, { id: 'c' }, { id: 'd' }]
  const dash = teacherDashboard(sessions, { students, names: { a: 'Ana', b: 'Bia', c: 'Caio' }, classes: { c1: '1º ano A' }, classId: 'c1' })
  assert.equal(dash.participation.submitted, 3)
  assert.equal(dash.participation.total, 4)
  assert.equal(dash.participation.pct, 75)
  assert.equal(dash.avgPcpm, 60)
  assert.equal(dash.avgAccuracy, 93)
  assert.equal(dash.evaluated, 3)
  assert.equal(dash.pendingReview, 1)
  assert.equal(dash.tiers.pre_leitor, 1)
  assert.equal(dash.tiers.leitor_fluente, 1)
  assert.equal(dash.preLeitorCount, 1)
  assert.equal(dash.pending[0].studentName, 'Caio')
  assert.equal(dash.pending[0].durationS, 62)
  assert.equal(dash.recent.find((row) => row.title === 'O jabuti')?.asked, 3)
  assert.equal(dash.recent.find((row) => row.title === 'O jabuti')?.status, 'revisar')
  assert.equal(dash.leading.tier, 'leitor_fluente')
  assert.equal(dash.leading.pct, 50)
  assert.equal(dash.tierShares.find((row) => row.tier === 'leitor_fluente')?.count, 1)
  assert.deepEqual(dash.pcpmSeries, [60])
  assert.equal(teacherDashboard([], {}).participation.pct, 0)
  assert.equal(teacherDashboard([], {}).leading, null)
  assert.equal(teacherDashboard(sessions, { classId: 'c2' }).avgPcpm, 100)
})

test('atividades do professor agrupam a leitura pedida e separam situação e tipo', () => {
  const sessions = [
    {
      id: 's1', student_ref: 'a', class_id: 'c1', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-26T18:00:00Z', text_body: 'O jabuti atravessou o rio.',
      final_snapshot: { metrics: { accuracy_pct: 90, pcpm: 40 }, classification: { tier: 'pre_leitor' } },
    },
    {
      id: 's2', student_ref: 'b', class_id: 'c1', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-26T18:05:00Z', text_body: 'O jabuti atravessou o rio.',
      final_snapshot: { metrics: { accuracy_pct: 96, pcpm: 80 }, classification: { tier: 'leitor_fluente' } },
    },
    {
      id: 's3', student_ref: 'c', class_id: 'c1', state: 'pending_teacher_review', assessment_type: 'text',
      created_at: '2026-12-26T19:10:00Z', title: 'Diagnóstico', text_body: 'A tartaruga dorme.',
      current: { metrics: { accuracy_pct: 70, pcpm: 30 }, classification: { tier: 'leitor_iniciante' } },
    },
    { id: 's4', student_ref: 'd', class_id: 'c1', state: 'created', assessment_type: 'words', created_at: '2026-12-26T19:20:00Z', text_body: 'casa\nbola' },
    {
      id: 's5', student_ref: 'a', class_id: 'c2', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-26T17:00:00Z', text_body: 'Outra turma.',
      final_snapshot: { metrics: { accuracy_pct: 99, pcpm: 100 }, classification: { tier: 'leitor_fluente' } },
    },
  ]
  const list = teacherActivities(sessions, { classes: { c1: '1º ano A' }, classId: 'c1' })
  assert.equal(list.items.length, 3)
  assert.equal(list.counts.todas, 3)
  assert.equal(list.counts.concluida, 1)
  assert.equal(list.counts.revisar, 1)
  assert.equal(list.counts.aguardando, 1)
  const done = list.items.find((row) => row.status === 'concluida')
  assert.equal(done.title, 'O jabuti atravessou o rio.')
  assert.equal(done.asked, 2)
  assert.equal(done.submitted, 2)
  assert.equal(done.avgPcpm, 60)
  assert.equal(done.kindLabel, 'Leitura de texto')
  assert.equal(done.resultLabel, 'Leitor fluente')
  assert.equal(done.audioId, 's2')
  const review = list.items.find((row) => row.status === 'revisar')
  assert.equal(review.title, 'Diagnóstico')
  assert.equal(review.reviewId, 's3')
  assert.equal(review.resultLabel, '—')
  const waiting = teacherActivities(sessions, { classId: 'c1', status: 'aguardando' })
  assert.equal(waiting.items.length, 1)
  assert.equal(waiting.items[0].kind, 'words')
  assert.equal(waiting.items[0].title, 'casa, bola')
  assert.equal(teacherActivities(sessions, { classId: 'c1', kind: 'text' }).items.length, 2)
  assert.equal(teacherActivities(sessions, { classId: 'c1', query: 'jabuti' }).items[0].title, 'O jabuti atravessou o rio.')
  assert.equal(teacherActivities(sessions, { classId: 'c2' }).items.length, 1)
  assert.equal(teacherActivities([], {}).items.length, 0)
})

test('resultado da atividade reúne todos os alunos da leitura pedida', () => {
  const sessions = [
    {
      id: 's1', student_ref: 'a', class_id: 'c1', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-26T18:00:00Z', title: 'Leitura 60', text_body: 'O gato dorme. A bola rola.',
      final_snapshot: { metrics: { accuracy_pct: 90, pcpm: 40 }, classification: { tier: 'pre_leitor' } },
      audio: { duration_s: 58 },
    },
    {
      id: 's2', student_ref: 'b', class_id: 'c1', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-26T18:05:00Z', title: 'Leitura 60', text_body: 'O gato dorme. A bola rola.',
      final_snapshot: { metrics: { accuracy_pct: 96, pcpm: 80 }, classification: { tier: 'leitor_fluente' } },
      audio: { duration_s: 61 },
    },
    {
      id: 's3', student_ref: 'c', class_id: 'c1', state: 'created', assessment_type: 'text',
      created_at: '2026-12-26T18:10:00Z', title: 'Leitura 60', text_body: 'O gato dorme. A bola rola.',
    },
    {
      id: 'other', student_ref: 'a', class_id: 'c1', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-26T19:00:00Z', title: 'Leitura 59', text_body: 'A casa é azul. O sol aparece.',
      final_snapshot: { metrics: { accuracy_pct: 88, pcpm: 30 }, classification: { tier: 'leitor_iniciante' } },
    },
  ]
  const key = teacherActivities(sessions, { classId: 'c1' }).items.find((row) => row.title === 'Leitura 60').key
  const detail = teacherActivityDetail(sessions, [
    { id: 'a', name: 'Alice' },
    { id: 'b', name: 'Bia' },
    { id: 'c', name: 'Caio' },
  ], { key, names: { a: 'Alice', b: 'Bia', c: 'Caio' }, classes: { c1: '1º ano B' } })
  assert.equal(detail.title, 'Leitura 60')
  assert.equal(detail.className, '1º ano B')
  assert.equal(detail.asked, 3)
  assert.equal(detail.submitted, 2)
  assert.equal(detail.items.length, 3)
  assert.deepEqual(detail.items.map((row) => row.name), ['Alice', 'Bia', 'Caio'])
  assert.equal(detail.items[0].id, 's1')
  assert.equal(detail.items[0].pcpm, 40)
  assert.equal(detail.items[0].tierLabel, 'Pré-leitor')
  assert.equal(detail.items[0].hasAudio, true)
  assert.equal(detail.items[2].hasAudio, false)
  assert.equal(detail.items[2].stateLabel, 'Aguardando leitura')
  assert.equal(teacherActivityDetail(sessions, [], { key: 'outra' }), null)
  assert.equal(teacherActivityDetail([], [], { key }), null)
})

test('leitura cancelada some da lista do professor e não vira Em andamento', () => {
  const cancelled = {
    id: 's-cancel', student_ref: 'a', class_id: 'c1', state: 'cancelled', assessment_type: 'text',
    created_at: '2026-12-26T21:45:00Z', text_body: 'O gato subiu no telhado.',
  }
  const waiting = {
    id: 's-wait', student_ref: 'b', class_id: 'c1', state: 'created', assessment_type: 'text',
    created_at: '2026-12-26T21:46:00Z', text_body: 'O gato subiu no telhado.',
  }
  const onlyCancelled = teacherActivities([cancelled], { classId: 'c1' })
  assert.equal(onlyCancelled.items.length, 0)
  assert.equal(onlyCancelled.counts.andamento, 0)
  assert.equal(onlyCancelled.counts.todas, 0)

  const mixed = teacherActivities([cancelled, waiting], { classId: 'c1' })
  assert.equal(mixed.items.length, 1)
  assert.equal(mixed.items[0].status, 'aguardando')
  assert.equal(mixed.items[0].asked, 1)
  assert.equal(mixed.counts.andamento, 0)

  const dash = teacherDashboard([cancelled], { classId: 'c1' })
  assert.equal(dash.recent.length, 0)
  assert.equal(dash.waiting, 0)
})

test('relatório da turma resume PCPM, faixas e atenção no período', () => {
  const students = [
    { id: 'stu_a', name: 'Ana' },
    { id: 'stu_b', name: 'Bruno' },
    { id: 'stu_c', name: 'Caio' },
  ]
  const sessions = [
    {
      id: 'old', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-10-01T12:00:00Z',
      final_snapshot: { metrics: { accuracy_pct: 70, pcpm: 20, omission_rate: 0.4, syllabification_rate: 0.2, hesitation_rate: 0.1, repetition_rate: 0.05, self_correction_rate: 0.02 }, classification: { tier: 'pre_leitor' }, prosody: { suggested_level: 1 } },
    },
    {
      id: 'a1', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-01T12:00:00Z',
      final_snapshot: { metrics: { accuracy_pct: 80, pcpm: 40, omission_rate: 0.2, syllabification_rate: 0.1, hesitation_rate: 0.04, repetition_rate: 0.02, self_correction_rate: 0.01 }, classification: { tier: 'pre_leitor' }, prosody: { suggested_level: 2 } },
    },
    {
      id: 'a2', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-20T12:00:00Z',
      final_snapshot: { metrics: { accuracy_pct: 92, pcpm: 60, omission_rate: 0.1, syllabification_rate: 0.05, hesitation_rate: 0.02, repetition_rate: 0.01, self_correction_rate: 0.03 }, classification: { tier: 'leitor_em_desenvolvimento' }, prosody: { suggested_level: 3 } },
    },
    {
      id: 'b1', student_ref: 'stu_b', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-10T12:00:00Z',
      final_snapshot: { metrics: { accuracy_pct: 68, pcpm: 30, omission_rate: 0.3, syllabification_rate: 0.2, hesitation_rate: 0.08, repetition_rate: 0.04, self_correction_rate: 0.02 }, classification: { tier: 'pre_leitor' }, prosody: { suggested_level: 1 } },
    },
    {
      id: 'c1', student_ref: 'stu_c', class_id: 'cls', state: 'pending_teacher_review', assessment_type: 'text',
      created_at: '2026-12-21T12:00:00Z',
      current: { metrics: { accuracy_pct: 90, pcpm: 50 }, classification: { tier: 'leitor_iniciante' } },
    },
    {
      id: 'other', student_ref: 'stu_z', class_id: 'outra', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-15T12:00:00Z',
      final_snapshot: { metrics: { accuracy_pct: 99, pcpm: 100 }, classification: { tier: 'leitor_fluente' } },
    },
  ]
  const report = teacherReports(sessions, students, {
    classId: 'cls',
    className: '1º ano A',
    names: { stu_a: 'Ana', stu_b: 'Bruno', stu_c: 'Caio' },
    period: '30d',
    now: '2026-12-26T12:00:00Z',
  })
  assert.equal(report.className, '1º ano A')
  assert.equal(report.avgPcpm, (40 + 60 + 30) / 3)
  assert.equal(report.avgAccuracy, (80 + 92 + 68) / 3)
  assert.equal(report.avgProsody, (2 + 3 + 1) / 3)
  assert.equal(report.series.length, 3)
  assert.equal(report.series[0].pcpm, 40)
  assert.equal(report.series[2].pcpm, 60)
  assert.equal(report.pcpmDelta, 20)
  assert.equal(report.initial.pre_leitor, 2)
  assert.equal(report.current.pre_leitor, 1)
  assert.equal(report.current.leitor_em_desenvolvimento, 1)
  assert.equal(report.preLeitorDelta, -1)
  assert.equal(report.priority.length, 1)
  assert.equal(report.priority[0].name, 'Bruno')
  assert.equal(report.priority[0].pcpm, 30)
  assert.equal(report.skills.find((row) => row.key === 'accuracy').value, (80 + 92 + 68) / 3)
  assert.equal(report.difficulties[0].key, 'omission_rate')
  assert.equal(report.students.find((row) => row.id === 'stu_a').tier, 'leitor_em_desenvolvimento')
  assert.equal(report.pendingReview, 1)
  const all = teacherReports(sessions, students, { classId: 'cls', period: 'tudo', now: '2026-12-26T12:00:00Z' })
  assert.equal(all.series[0].pcpm, 20)
  assert.equal(teacherReports([], [], { classId: 'cls' }).avgPcpm, 0)
  assert.equal(teacherReports([], [], { classId: 'cls' }).priority.length, 0)
})

test('diagnóstico do aluno usa a última leitura revisada e conta os erros medidos', () => {
  const sessions = [
    {
      id: 'a1', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-01T12:00:00Z', title: 'O jabuti',
      audio: { duration_s: 42 },
      final_snapshot: {
        metrics: { accuracy_pct: 80, pcpm: 40 },
        classification: { tier: 'pre_leitor' },
        prosody: { suggested_level: 2 },
        tokens: [{ status: 'correct' }, { status: 'substitution' }],
      },
    },
    {
      id: 'a2', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-20T12:00:00Z', title: 'A tartaruga',
      audio: { duration_s: 38 },
      final_snapshot: {
        metrics: { accuracy_pct: 92, pcpm: 60 },
        classification: { tier: 'leitor_em_desenvolvimento' },
        prosody: { suggested_level: 3 },
        tokens: [
          { status: 'correct' },
          { status: 'substitution' },
          { status: 'substitution' },
          { status: 'hesitation' },
          { status: 'syllabification' },
          { status: 'repetition' },
          { status: 'omission' },
        ],
      },
    },
    {
      id: 'old', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-10-01T12:00:00Z', title: 'Texto antigo',
      final_snapshot: { metrics: { accuracy_pct: 70, pcpm: 20 }, classification: { tier: 'pre_leitor' } },
    },
    {
      id: 'other', student_ref: 'stu_a', class_id: 'outra', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-21T12:00:00Z',
      final_snapshot: { metrics: { accuracy_pct: 99, pcpm: 100 }, classification: { tier: 'leitor_fluente' } },
    },
  ]
  const diagnosis = teacherStudentDiagnosis(sessions, { id: 'stu_a', name: 'Ana' }, {
    classId: 'cls',
    period: '30d',
    now: '2026-12-26T12:00:00Z',
  })
  assert.equal(diagnosis.name, 'Ana')
  assert.equal(diagnosis.last.id, 'a2')
  assert.equal(diagnosis.last.title, 'A tartaruga')
  assert.equal(diagnosis.last.pcpm, 60)
  assert.equal(diagnosis.last.accuracy, 92)
  assert.equal(diagnosis.last.prosody, 3)
  assert.equal(diagnosis.last.tierLabel, 'Leitor em desenvolvimento')
  assert.equal(diagnosis.last.durationS, 38)
  assert.equal(diagnosis.errors.find((row) => row.key === 'substitution').count, 2)
  assert.equal(diagnosis.errors.find((row) => row.key === 'hesitation').count, 2)
  assert.equal(diagnosis.errors.find((row) => row.key === 'repetition').count, 1)
  assert.equal(diagnosis.errors.find((row) => row.key === 'omission').count, 1)
  assert.deepEqual(diagnosis.series.map((point) => point.pcpm), [40, 60])
  assert.equal(teacherStudentDiagnosis(sessions, { id: 'stu_b', name: 'Bruno' }, { classId: 'cls', period: '30d', now: '2026-12-26T12:00:00Z' }).last, null)
  assert.equal(teacherStudentDiagnosis(sessions, { id: 'stu_a', name: 'Ana' }, { classId: 'cls', period: 'tudo', now: '2026-12-26T12:00:00Z' }).series[0].pcpm, 20)
})

test('evolução da turma destaca avanços de PCPM e faixas no período', () => {
  const students = [
    { id: 'stu_a', name: 'Ana' },
    { id: 'stu_b', name: 'Bruno' },
    { id: 'stu_c', name: 'Caio' },
  ]
  const sessions = [
    {
      id: 'old', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-10-01T12:00:00Z',
      final_snapshot: { metrics: { accuracy_pct: 70, pcpm: 20 }, classification: { tier: 'pre_leitor' } },
    },
    {
      id: 'a1', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-01T12:00:00Z',
      final_snapshot: { metrics: { accuracy_pct: 80, pcpm: 40 }, classification: { tier: 'pre_leitor' } },
    },
    {
      id: 'a2', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-20T12:00:00Z',
      final_snapshot: { metrics: { accuracy_pct: 92, pcpm: 60 }, classification: { tier: 'leitor_em_desenvolvimento' } },
    },
    {
      id: 'b1', student_ref: 'stu_b', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-10T12:00:00Z',
      final_snapshot: { metrics: { accuracy_pct: 68, pcpm: 30 }, classification: { tier: 'pre_leitor' } },
    },
    {
      id: 'c1', student_ref: 'stu_c', class_id: 'cls', state: 'pending_teacher_review', assessment_type: 'text',
      created_at: '2026-12-21T12:00:00Z',
      current: { metrics: { accuracy_pct: 90, pcpm: 50 }, classification: { tier: 'leitor_iniciante' } },
    },
  ]
  const report = teacherReports(sessions, students, {
    classId: 'cls',
    names: { stu_a: 'Ana', stu_b: 'Bruno', stu_c: 'Caio' },
    period: '30d',
    now: '2026-12-26T12:00:00Z',
  })
  assert.equal(report.bestGain.name, 'Ana')
  assert.equal(report.bestGain.from, 40)
  assert.equal(report.bestGain.to, 60)
  assert.equal(report.bestGain.delta, 20)
  assert.equal(report.improved, 1)
  assert.equal(report.compared, 1)
  assert.equal(report.advances[0].name, 'Ana')
  assert.equal(report.advances[0].tierLabel, 'Leitor em desenvolvimento')
  assert.equal(report.advances.find((row) => row.id === 'stu_b').delta, null)
  assert.deepEqual(report.tierSeries.map((point) => point.counts.pre_leitor), [1, 2, 1])
  assert.equal(report.tierSeries[2].counts.leitor_em_desenvolvimento, 1)
  assert.equal(report.accuracyDelta, 12)
  const all = teacherReports(sessions, students, {
    classId: 'cls',
    names: { stu_a: 'Ana' },
    period: 'tudo',
    now: '2026-12-26T12:00:00Z',
  })
  assert.equal(all.bestGain.from, 20)
  assert.equal(all.bestGain.delta, 40)
  assert.equal(teacherReports([], [], { classId: 'cls' }).bestGain, null)
  assert.equal(teacherReports([], [], { classId: 'cls' }).advances.length, 0)
  assert.equal(teacherReports([], [], { classId: 'cls' }).tierSeries.length, 0)
})

test('erros frequentes somam os trechos revisados e as palavras com mais erro', () => {
  const sessions = [
    {
      id: 'a1', student_ref: 'stu_a', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-20T12:00:00Z',
      final_snapshot: {
        metrics: { accuracy_pct: 80 },
        tokens: [
          { expected: 'casa', status: 'correct' },
          { expected: 'bola', spoken: 'bola', status: 'hesitation' },
          { expected: 'bola', spoken: 'bola', status: 'syllabification' },
          { expected: 'pato', spoken: 'bato', status: 'substitution' },
          { expected: 'sol', status: 'omission' },
        ],
      },
    },
    {
      id: 'b1', student_ref: 'stu_b', class_id: 'cls', state: 'consolidated', assessment_type: 'text',
      created_at: '2026-12-21T12:00:00Z',
      final_snapshot: {
        metrics: { accuracy_pct: 90 },
        tokens: [
          { expected: 'casa', status: 'correct' },
          { expected: 'pato', spoken: 'bato', status: 'substitution' },
          { expected: 'lua', status: 'correct' },
          { expected: 'lua', status: 'repetition' },
        ],
      },
    },
    {
      id: 'c1', student_ref: 'stu_c', class_id: 'cls', state: 'pending_teacher_review', assessment_type: 'text',
      created_at: '2026-12-22T12:00:00Z',
      current: { tokens: [{ expected: 'erro', status: 'omission' }] },
    },
  ]
  const report = teacherReports(sessions, [], { classId: 'cls', period: '30d', now: '2026-12-26T12:00:00Z' })
  assert.equal(report.tokensAvailable, true)
  assert.equal(report.errorOccurrences, 6)
  assert.equal(report.dominantError.key, 'hesitation')
  assert.equal(report.dominantError.label, 'Hesitação / Silabação')
  assert.equal(report.dominantError.count, 2)
  assert.equal(report.avgErrors, 3)
  assert.equal(report.avgAccuracy, 85)
  assert.equal(report.distribution.find((row) => row.key === 'substitution').count, 2)
  assert.equal(report.distribution.find((row) => row.key === 'hesitation').share, 2 / 6)
  assert.equal(report.challengingWords[0].word, 'pato')
  assert.equal(report.challengingWords[0].errors, 2)
  assert.equal(report.challengingWords[0].students, 2)
  assert.equal(report.challengingWords[0].common, 'Troca')
  assert.equal(report.challengingWords[1].word, 'bola')
  assert.equal(report.criticalWords, 4)
  assert.equal(report.substitutions[0].label, 'pato → bato')
  assert.equal(report.substitutions[0].count, 2)
  assert.equal(teacherReports([], [], { classId: 'cls' }).tokensAvailable, false)
  assert.equal(teacherReports([], [], { classId: 'cls' }).challengingWords.length, 0)
})

test('fila offline guarda e retoma o upload pela sessão', () => {
  const mem = new Map()
  const storage = { getItem: (k) => mem.get(k) ?? null, setItem: (k, v) => mem.set(k, v) }
  enqueueUpload({ sessionId: 'sess_1', checksum: 'abc' }, storage)
  assert.equal(readUploadQueue(storage)[0].sessionId, 'sess_1')
  dequeueUpload('sess_1', storage)
  assert.deepEqual(readUploadQueue(storage), [])
})
