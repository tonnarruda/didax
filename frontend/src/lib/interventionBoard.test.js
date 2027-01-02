import assert from 'node:assert/strict'
import { test } from 'node:test'

import { activitiesText, boardAction, boardStep, boardTitle, boardView, countStudents, hint, interventionRows, materialsFor, peopleText, pendingAction, recentlyDone, recovered, recoveryRate, resultTag, shortName, skillMaterials, stages, stepChip } from './interventionBoard.js'

const TEXT = '(EF05MA08) Resolver e elaborar problemas de multiplicação e divisão com números naturais.'
const base = {
  id: 'i1', status: 'active', can_manage: true, class_name: '6º ano A', subject: 'Matemática', title: 'Intervenção em EF05MA08',
  skill_codes: ['EF05MA08'], skills: [{ code: 'EF05MA08', description: TEXT }], activities: [],
  students: [{ id: 's1', name: 'João Pedro Moraes' }, { id: 's2', name: 'Pedro Alves' }], created_at: '2026-12-30T12:00:00Z',
}
const act = (over) => ({ id: 'a1', status: 'published', recipients: 2, submitted: 0, to_grade: 0, evidence_after: 0, evidence_before: 0, ...over })
const change = (student_id, outcome, skill_code = 'EF05MA08') => ({ student_id, skill_code, outcome })
const none = base
const draft = { ...base, id: 'i2', activities: [act({ status: 'draft' })] }
const sent = { ...base, id: 'i3', activities: [act({ submitted: 0 })] }
const grade = { ...base, id: 'i4', activities: [act({ submitted: 2, to_grade: 2 })] }
const result = { ...base, id: 'i5', activities: [act({ submitted: 2, evidence_after: 2 })], comparison: { changes: [change('s1', 'reached'), change('s2', 'unchanged')] } }
const done = { ...result, id: 'i6', status: 'done', closed_at: '2026-12-18T12:00:00Z' }

test('a etapa separa esperar o aluno de esperar a correção', () => {
  assert.deepEqual([none, draft, sent, grade, result, done].map(boardStep), ['activity', 'publish', 'delivery', 'grade', 'result', 'closed'])
  assert.equal(stepChip(grade).text, 'Aguardando correção da atividade')
  assert.equal(stepChip(done).text, 'Concluída')
  // Atividade removida não conta como enviada.
  assert.equal(boardStep({ ...base, activities: [{ id: 'x', missing: true }] }), 'activity')
})

test('poucas questões para todos pede outra atividade, não a conclusão', () => {
  const thin = { ...result, comparison: { changes: [change('s1', 'insufficient'), change('s2', 'no_evidence')] } }
  assert.equal(boardStep(thin), 'more')
  assert.equal(stages(thin).at(-1).label, 'Falta outra atividade')
  assert.match(hint(thin).text, /Envie outra atividade/)
  assert.equal(boardAction(thin, 'professor').label, 'Enviar atividade')
  assert.equal(boardAction(thin, 'coordenador'), null)
  assert.match(hint({ ...thin, status: 'done' }).text, /poucas questões/)
  assert.equal(boardStep({ ...thin, activities: [act({ evidence_after: 1, to_grade: 1 })] }), 'grade')
})

test('stages marca o feito, o de agora e o que falta', () => {
  const read = (it) => stages(it).map((s) => `${s.state}:${s.label}`)
  assert.deepEqual(read(none), ['done:Registrada', 'now:Falta enviar atividade', 'next:Correção', 'next:Conclusão'])
  assert.deepEqual(read({ ...grade, plan: {} }), ['done:Planejada', 'done:Enviada', 'now:Aguardando correção', 'next:Conclusão'])
  assert.deepEqual(read(result).at(-1), 'now:Falta concluir')
  assert.ok(stages(done).every((s) => s.state === 'done'))
  assert.deepEqual(stages({ ...base, status: 'canceled' }), [])
})

test('a linha do que falta usa os números da atividade', () => {
  assert.equal(hint(grade).text, '2 alunos já entregaram a atividade e aguardam correção.')
  assert.equal(hint({ ...grade, activities: [act({ submitted: 1, to_grade: 1 })] }).text, '1 aluno já entregou a atividade e aguarda correção.')
  assert.equal(hint(sent).text, '0 de 2 alunos entregaram a atividade.')
  assert.match(hint(none).text, /^Próximo passo: enviar uma atividade de multiplicação e divisão/)
  assert.equal(hint(result).text, 'Já há resultado: 1 de 2 alunos melhorou. Avalie e conclua.')
  assert.equal(hint(done).text, 'Resultado: 1 de 2 alunos melhorou depois da intervenção.')
  assert.match(hint({ ...done, comparison: undefined }).text, /sem atividade corrigida/)
})

test('a ação muda com o papel; os blocos não', () => {
  assert.deepEqual(boardAction(grade, 'professor'), { label: 'Corrigir atividade', to: '/correcoes/a1', dot: true })
  assert.equal(boardAction(none, 'professor').to, '/radar/intervencoes/i1?atividade=1')
  assert.equal(boardAction(draft, 'professor').to, '/avaliacoes/a1')
  assert.equal(boardAction(sent, 'professor'), null)
  assert.equal(boardAction(grade, 'coordenador'), null)
  assert.equal(boardAction(result, 'coordenador').label, 'Avaliar resultado')
  assert.equal(boardAction({ ...result, can_manage: false }, 'diretor'), null)
})

test('pendingAction escolhe a mais urgente e conta os alunos', () => {
  const p = pendingAction([none, grade, sent])
  assert.deepEqual([p.value, p.urgent, p.sub], ['Aguardando correção', true, '2 alunos em EF05MA08'])
  assert.equal(pendingAction([none, { ...none, id: 'z' }]).sub, '2 alunos em 2 intervenções')
  assert.equal(pendingAction([sent, done]), null)
})

test('títulos, nomes e contagens', () => {
  assert.match(boardTitle(base), /^Intervenção em Multiplicação e divisão/)
  assert.equal(boardTitle({ ...base, title: 'Reforço de terça' }), 'Reforço de terça')
  assert.match(boardTitle({ ...base, title: 'Intervenção em EF05MA08, EF06MA03', skill_codes: ['EF05MA08', 'EF06MA03'] }), / e mais 1 habilidade$/)
  assert.equal(shortName('João Pedro Moraes'), 'João M.')
  assert.equal(peopleText(base.students), '2 alunos (João M., Pedro A.)')
  assert.equal(peopleText([1, 2, 3, 4].map((n) => ({ id: n, name: `A${n} B` }))), '4 alunos (A1 B., A2 B. e mais 2)')
  assert.equal(activitiesText(draft), 'Nenhuma atividade aplicada')
  assert.equal(activitiesText(sent), '1 atividade aplicada')
  assert.equal(countStudents([base, grade, { origin: 'letramento', student_ids: ['s1', 's9'] }]), 3)
})

test('recuperação: conta por aluno e habilidade, e sucesso só com todos', () => {
  assert.equal(recovered(done).pct, 50)
  assert.equal(resultTag(done).text, 'Avanço parcial')
  assert.equal(resultTag({ ...done, comparison: { changes: [change('s1', 'reached'), change('s2', 'improving')] } }).text, 'Sucesso')
  // Melhora isolada ainda não conta.
  assert.equal(resultTag({ ...done, comparison: { changes: [change('s1', 'isolated_gain')] } }).text, 'Pouca evidência')
  assert.equal(resultTag({ ...done, comparison: { changes: [change('s1', 'worse')] } }).text, 'Sem avanço')
  assert.equal(resultTag({ ...done, comparison: null }).text, 'Sem resultado')
  assert.equal(recoveryRate({ counts: { total: 3, reached: 1, improved: 1 }, pairs: [{ student_id: 'a' }, { student_id: 'b' }, { student_id: 'c' }] }).text, '2 de 3 alunos melhoraram')
  assert.match(recoveryRate({ counts: { total: 2, reached: 2 }, pairs: [{ student_id: 'a' }, { student_id: 'a' }] }).text, /^2 de 2 resultados/)
  assert.equal(recoveryRate({ counts: { total: 0 } }), null)
})

test('busca sem acento e ordem', () => {
  const b = { ...none, id: 'b', class_name: '10º ano', students: [{ id: 'x', name: 'Letícia Braga' }] }
  assert.deepEqual(boardView([b, grade], { q: 'leticia' }).map((i) => i.id), ['b'])
  assert.deepEqual(boardView([b, grade], { q: 'ef05ma08 6º' }).map((i) => i.id), ['i4'])
  assert.deepEqual(boardView([b, grade], { order: 'proxima' }).map((i) => i.id), ['i4', 'b'])
  assert.deepEqual(boardView([b, grade], { order: 'turma' }).map((i) => i.id), ['i4', 'b'])
  assert.deepEqual(recentlyDone([done, { ...done, id: 'n', closed_at: '2026-12-20T12:00:00Z' }, grade]).map((i) => i.id), ['n', 'i6'])
})

test('materiais: só o que existe na escola para a habilidade', () => {
  assert.equal(materialsFor([grade, none]).id, 'i1')
  assert.equal(materialsFor([done]), null)
  const list = skillMaterials('EF05MA08', 'cls', {
    plans: [{ id: 'p1', info: { title: 'Frações' }, content: { skills: [{ code: 'EF05MA08' }] } }, { id: 'p2', content: { skills: [] } }],
    assessments: [{ id: 'a', title: 'Lista', kind: 'atividade', items: [{ skill_codes: ['EF05MA08'] }] }, { id: 'b', title: 'X', status: 'trashed', items: [{ skill_codes: ['EF05MA08'] }] }, { id: 'c', title: 'Prova que a turma já fez', class_ids: ['cls'], items: [{ skill_codes: ['EF05MA08'] }] }],
    questions: [{ skill_codes: ['EF05MA08'] }, { skill_codes: ['EF05MA08'] }, { skill_codes: [] }],
  })
  assert.deepEqual(list.map((m) => `${m.label}: ${m.title}`), ['Plano de aula: Frações', 'Atividade: Lista', 'Banco de questões: 2 questões'])
  assert.deepEqual(skillMaterials('EF05MA08'), [])
})

test('planilha: uma linha por intervenção, com a do Letramento sem disciplina', () => {
  const rows = interventionRows([{ ...done, origin: 'diagnostico' }, { id: 'l1', origin: 'letramento', group: 'active', class_name: '1º ano A', student_names: ['Ana Lima'], recommendation: { skill: 'Fluência', activity: 'Leitura guiada' }, created_at: '2026-12-30T12:00:00Z' }])
  assert.equal(rows.length, 3)
  assert.ok(rows.every((r) => r.length === rows[0].length))
  assert.deepEqual(rows[1].slice(1), ['6º ano A', 'Matemática', 'EF05MA08', 'João Pedro Moraes, Pedro Alves', 'Concluída', '30/12/2026', '18/12/2026'])
  assert.deepEqual(rows[2].slice(0, 3), ['Leitura guiada', '1º ano A', 'Letramento'])
})
