import assert from 'node:assert/strict'
import test from 'node:test'

import { toCSV } from './csv.js'
import { groupCodes, groupedStudents, groupNames, interventionGroups, levelSummary, levelTag, rosterView, skillBars, studentSkillRows } from './diagnosisLevels.js'

const st = (id, level, difficulties = 0, hypotheses = 0, more = {}) => ({ student_id: id, student_name: id, class_id: 'a', class_name: '6º A', level, difficulties, hypotheses, skills: [], ...more })
const roster = [st('Ana', 'critical', 2), st('Bia', 'critical', 1), st('Caio', 'hypothesis', 0, 1), st('Davi', 'adequate'), st('Élio', 'insufficient')]

test('níveis: poucas questões ficam fora do total e a soma é 100', () => {
  const s = levelSummary(roster)
  assert.deepEqual([s.total, s.alert, s.critical, s.several, s.insufficient], [4, 3, 2, 1, 1])
  assert.equal(s.levels.reduce((a, l) => a + l.pct, 0), 100)
  assert.equal(levelSummary([...roster, st('Ana', 'adequate', 0, 0, { class_id: 'b' })]).total, 4)
  assert.equal(levelSummary([]).alertPct, 0)
  assert.equal(levelTag(roster[0]).text, 'Crítico · 2 habilidades em defasagem')
})

test('lista: busca sem acento e ordem', () => {
  assert.deepEqual(rosterView(roster, { q: 'elio' }).map((x) => x.student_id), ['Élio'])
  assert.deepEqual(rosterView([...roster].reverse(), { order: 'nome' }).map((x) => x.student_id), ['Ana', 'Bia', 'Caio', 'Davi', 'Élio'])
  assert.equal(rosterView(roster, { onlyDifficulty: true }).length, 2)
})

const who = (id, cls, status = 'difficulty') => ({ student_id: id, student_name: `${id} Silva`, class_id: cls, class_name: cls, status, percent: 0, difficulties: status === 'difficulty' ? 1 : 0 })
const attention = {
  groups: [
    { skill_code: 'S1', students: [who('Ana', '6A'), who('Bia', '6A'), who('Zeca', '7B')] },
    { skill_code: 'S2', students: [who('Ana', '6A', 'hypothesis')] },
    { skill_code: 'S3', students: [who('Ana', '6A'), who('Caio', '6A')] },
    { skill_code: 'S4', students: [who('Bia', '6A'), who('Caio', '6A'), who('Duda', '6A')] },
  ],
}

test('grupos: um por turma, três habilidades, sem quem já é acompanhado', () => {
  const groups = interventionGroups(attention, [])
  assert.deepEqual(groups.map((g) => [g.class_name, groupCodes(g), g.students.length]), [['6A', 'S4, S1 e S3', 4], ['7B', 'S1', 1]])
  assert.equal(groupedStudents(groups), 5)
  assert.equal(groupNames(groups[0]), 'Ana, Bia e mais 2 alunos')
  const ongoing = [{ status: 'active', class_id: '7B', skill_codes: ['S1'], students: [{ id: 'Zeca' }] }]
  assert.deepEqual(interventionGroups(attention, ongoing).map((g) => g.class_name), ['6A'])
  assert.deepEqual(interventionGroups(attention, [], { studentId: 'Ana', classId: '6A' })[0].students[0].skills.map((s) => s.skill_code), ['S1', 'S3', 'S2'])
  assert.deepEqual(interventionGroups(null, []), [])
})

test('barras na escala da maior', () => {
  assert.deepEqual(skillBars([{ skill_code: 'S', difficulty: 1, hypothesis: 3 }, { skill_code: 'T', difficulty: 2, hypothesis: 0 }, { skill_code: 'U', difficulty: 0, hypothesis: 0 }])
    .map((b) => [b.code, b.bad, b.warn]), [['S', 25, 75], ['T', 50, 0]])
})

test('planilha: fórmula vira texto e aspas são escapadas', () => {
  assert.equal(toCSV([['=SOMA(A1)', 'a;b', 1.5]]), "\uFEFF'=SOMA(A1);\"a;b\";1,5")
})

test('planilha de um aluno: uma linha por habilidade', () => {
  const rows = studentSkillRows({ student_name: 'Ana', skills: [{ skill_code: 'EF05MA08', description: 'x', percent: 40, status: 'difficulty' }] }, '6º A', 'Matemática')
  assert.deepEqual(rows[1], ['Ana', '6º A', 'Matemática', 'EF05MA08', 'x', '40%', 'Dificuldade identificada'])
  assert.equal(studentSkillRows(null, '', '').length, 1)
})
