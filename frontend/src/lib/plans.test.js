import assert from 'node:assert/strict'
import test from 'node:test'

import {
  cleanAnnual,
  cleanContent,
  clearDraft,
  directory,
  draftFrom,
  draftText,
  emptyAnnual,
  errorUnder,
  isDirty,
  loadDraft,
  normalizeContent,
  patchFor,
  periodName,
  planErrors,
  planRights,
  rebase,
  saveDraft,
  subjectOptions,
  tabOfField,
  tabsWithErrors,
} from './plans.js'

const memory = () => {
  const m = new Map()
  return { getItem: (k) => (m.has(k) ? m.get(k) : null), setItem: (k, v) => m.set(k, String(v)), removeItem: (k) => m.delete(k), size: () => m.size }
}

test('conteúdo normalizado tem todas as seções, mesmo vindo vazio ou nulo', () => {
  const c = normalizeContent(null)
  assert.equal(c.summary, '')
  assert.deepEqual(c.objectives, [])
  assert.deepEqual(c.stages, [])
  const s = normalizeContent({ stages: [{ name: 'Abertura' }], skills: [{ code: 'EF06MA01' }] }).stages[0]
  assert.deepEqual(s, { name: 'Abertura', durationMinutes: 0, description: '', teacherScript: '', studentAction: '', skills: [] })
})

test('rascunho do plano: anual só quando existe', () => {
  assert.equal(draftFrom({ title: 'A', kind: 'LESSON' }).annual, null)
  const d = draftFrom({ title: 'B', annual: { periodKind: 'SEMESTRE', periods: [{ name: '1º semestre', units: [{ title: 'U' }] }] } })
  assert.equal(d.annual.periods[0].units[0].lessons, 0)
  assert.deepEqual(d.annual.periods[0].assessment, [])
})

test('divisão do ano tem um período por bimestre, trimestre ou semestre', () => {
  assert.deepEqual(
    emptyAnnual('TRIMESTRE', 3).periods.map((p) => p.name),
    ['1º trimestre', '2º trimestre', '3º trimestre'],
  )
  assert.equal(emptyAnnual('BIMESTRE').periods.length, 4)
  assert.equal(emptyAnnual('SEMESTRE').periods.length, 2)
  assert.equal(emptyAnnual('TRIMESTRE', 3).lessonsPerWeek, 3)
  assert.equal(periodName('X', 2), '2º período')
})

test('linhas vazias não vão para o backend, que recusa item em branco', () => {
  const c = cleanContent(
    normalizeContent({
      objectives: ['Somar frações', '  ', ''],
      resources: [''],
      stages: [{ name: '' }, { name: 'Abertura' }, { name: '', description: 'só a descrição' }],
      activities: [{ title: '' }, { title: 'Lista', description: '' }],
      competencies: [{ code: '', description: '' }, { code: 'CG1' }],
    }),
  )
  assert.deepEqual(c.objectives, ['Somar frações'])
  assert.deepEqual(c.resources, [])
  assert.deepEqual(
    c.stages.map((s) => s.name || s.description),
    ['Abertura', 'só a descrição'],
  )
  assert.deepEqual(
    c.activities.map((a) => a.title),
    ['Lista'],
  )
  assert.deepEqual(
    c.competencies.map((r) => r.code),
    ['CG1'],
  )
})

test('unidade e conteúdo vazios do anual saem antes de enviar', () => {
  const a = cleanAnnual({
    periodKind: 'BIMESTRE',
    periodNumber: 0,
    lessonsPerWeek: 2,
    periods: [
      {
        name: '1º bimestre',
        assessment: ['', 'Prova'],
        units: [
          { title: '', contents: [''] },
          { title: 'Frações', contents: ['', 'Soma'] },
        ],
      },
    ],
  })
  assert.deepEqual(a.periods[0].assessment, ['Prova'])
  assert.deepEqual(a.periods[0].units, [{ title: 'Frações', contents: ['Soma'] }])
  assert.equal(cleanAnnual(null), null)
})

test('o PATCH leva só o que mudou e a versão em que a edição começou', () => {
  const base = draftFrom({ title: 'A', durationMinutes: 50, content: { summary: 'x' } })
  assert.equal(patchFor(base, base, 3), null)
  assert.equal(isDirty(base, base), false)
  const d = { ...base, title: 'B' }
  assert.ok(isDirty(d, base))
  assert.deepEqual(patchFor(d, base, 3), { expectedVersion: 3, title: 'B' })
  const d2 = { ...base, durationMinutes: '45', content: { ...base.content, objectives: ['', 'Ler'] } }
  const body = patchFor(d2, base, 1)
  assert.equal(body.durationMinutes, 45)
  assert.deepEqual(body.content.objectives, ['Ler'])
  assert.equal('title' in body, false)
  assert.equal('annual' in body, false)
})

test('o anual vai no PATCH quando muda', () => {
  const base = draftFrom({ title: 'A', kind: 'ANNUAL', annual: emptyAnnual('SEMESTRE') })
  const d = { ...base, annual: { ...base.annual, lessonsPerWeek: 4 } }
  assert.equal(patchFor(d, base, 2).annual.lessonsPerWeek, 4)
})

test('erros do 422: campos pelo caminho e habilidade fora da série pelo código', () => {
  const r = planErrors(
    [
      { field: 'content.stages[1].name', reason: 'required' },
      { field: 'content.stages[1].name', reason: 'too_long' },
      { field: 'bnccSkills.EF09MA01', reason: 'NOT_IN_GRADE_SUBJECT' },
      { reason: 'x' },
    ],
    (x) => `t:${x}`,
  )
  assert.deepEqual(r.fields, { 'content.stages[1].name': 't:required' })
  assert.deepEqual(r.skills, { EF09MA01: 't:NOT_IN_GRADE_SUBJECT' })
  assert.deepEqual(planErrors(undefined, String), { fields: {}, skills: {} })
})

test('erro de um bloco acha o campo dentro dele, sem confundir índices', () => {
  const f = { 'content.stages[1].name': 'Preencha', 'content.stages[10].name': 'Outro' }
  assert.equal(errorUnder(f, 'content.stages[1]'), 'Preencha')
  assert.equal(errorUnder(f, 'content.stages[2]'), undefined)
  assert.equal(errorUnder({ title: 'Longo' }, 'title'), 'Longo')
  assert.equal(errorUnder({ titles: 'x' }, 'title'), undefined)
})

test('rascunho fica na aba com a versão e some ao limpar', () => {
  const st = memory()
  const d = draftFrom({ title: 'Rascunho', content: { summary: 'texto' } })
  saveDraft(st, 'p1', 4, d)
  const got = loadDraft(st, 'p1')
  assert.equal(got.version, 4)
  assert.equal(got.draft.content.summary, 'texto')
  assert.equal(loadDraft(st, 'p2'), null)
  clearDraft(st, 'p1')
  assert.equal(loadDraft(st, 'p1'), null)
})

test('rascunho estragado ou armazenamento bloqueado não derruba a tela', () => {
  const st = memory()
  st.setItem('didax.plan-draft.p1', '{quebrado')
  assert.equal(loadDraft(st, 'p1'), null)
  st.setItem('didax.plan-draft.p1', JSON.stringify({ draft: {} }))
  assert.equal(loadDraft(st, 'p1'), null)
  const broken = {
    setItem() {
      throw new Error('quota')
    },
    getItem() {
      throw new Error('blocked')
    },
    removeItem() {
      throw new Error('blocked')
    },
  }
  saveDraft(broken, 'p1', 1, draftFrom({}))
  assert.equal(loadDraft(broken, 'p1'), null)
  clearDraft(broken, 'p1')
  assert.equal(loadDraft(undefined, 'p1'), null)
})

test('texto para copiar tem o título e as seções preenchidas', () => {
  const d = draftFrom({
    title: 'Frações',
    content: { summary: 'Resumo da aula', objectives: ['Somar'], stages: [{ name: 'Abertura', durationMinutes: 10, description: 'Pergunta' }] },
  })
  const t = draftText(d)
  assert.match(t, /^Frações/)
  assert.match(t, /Resumo\nResumo da aula/)
  assert.match(t, /- Somar/)
  assert.match(t, /Etapa: Abertura \(10 min\)\nPergunta/)
  assert.doesNotMatch(t, /Metodologia/)
  const a = draftText(
    draftFrom({ title: 'Ano', annual: { periodKind: 'SEMESTRE', periods: [{ name: '1º semestre', units: [{ title: 'Números', lessons: 8 }] }] } }),
  )
  assert.match(a, /1º semestre\n- Números \(8 aulas\)/)
})

const groups = [
  {
    id: 'g1',
    name: '6º A',
    subjects: [
      { subjectId: 'mat', name: 'Matemática' },
      { subjectId: 'por', name: 'Língua Portuguesa' },
    ],
  },
  {
    id: 'g2',
    name: '7º A',
    subjects: [
      { subjectId: 'mat', name: 'Matemática' },
      { subjectId: 'art', name: 'Arte' },
    ],
  },
]

test('nomes de turma e disciplina a partir das turmas carregadas', () => {
  const dir = directory(groups)
  assert.equal(dir.group('g2').name, '7º A')
  assert.equal(dir.subjectName('art'), 'Arte')
  assert.equal(dir.group('zz'), undefined)
  assert.equal(directory(undefined).subjectName('mat'), undefined)
})

test('disciplinas do filtro: as da turma escolhida ou todas, sem repetir e por nome', () => {
  assert.deepEqual(
    subjectOptions(groups, '').map((s) => s.name),
    ['Arte', 'Língua Portuguesa', 'Matemática'],
  )
  assert.deepEqual(
    subjectOptions(groups, 'g1').map((s) => s.id),
    ['por', 'mat'],
  )
  assert.deepEqual(subjectOptions(undefined, ''), [])
})

test('só o autor edita; apagar é do autor ou da direção', () => {
  const plan = { authorUserId: 'u1' }
  assert.deepEqual(planRights(plan, { id: 'u1', role: 'TEACHER' }), { edit: true, remove: true })
  assert.deepEqual(planRights(plan, { id: 'u2', role: 'COORDINATOR' }), { edit: false, remove: false })
  assert.deepEqual(planRights(plan, { id: 'u2', role: 'SCHOOL_ADMIN' }), { edit: false, remove: true })
  assert.deepEqual(planRights(plan, { role: 'TEACHER' }), { edit: false, remove: false })
  assert.deepEqual(planRights(null, { id: 'u1', role: 'TEACHER' }), { edit: false, remove: false })
})

test('409: o que eu não mexi fica com a versão nova; o que mexi fica meu', () => {
  const v1 = draftFrom({ title: 'A', durationMinutes: 50, content: { summary: 'original', homework: '' } })
  const mine = { ...v1, content: { ...v1.content, notes: 'meu texto' } }
  const theirs = { ...v1, title: 'A (outra aba)', content: { ...v1.content, homework: 'da outra aba' } }
  const r = rebase(mine, v1, theirs)
  assert.equal(r.draft.content.homework, 'da outra aba')
  assert.equal(r.draft.content.notes, 'meu texto')
  assert.equal(r.draft.title, 'A (outra aba)')
  assert.deepEqual(r.both, [])
})

test('409: seção que as duas abas mexeram fica com o meu e entra no aviso', () => {
  const v1 = draftFrom({ title: 'A', content: { summary: 'original' } })
  const mine = { ...v1, title: 'Meu', content: { ...v1.content, summary: 'meu' } }
  const theirs = { ...v1, title: 'Deles', content: { ...v1.content, summary: 'deles' } }
  const r = rebase(mine, v1, theirs)
  assert.equal(r.draft.content.summary, 'meu')
  assert.equal(r.draft.title, 'Meu')
  assert.deepEqual(r.both, ['título', 'resumo'])
  // As duas fizeram a mesma mudança: não é conflito.
  const same = rebase({ ...v1, title: 'X' }, v1, { ...v1, title: 'X' })
  assert.deepEqual(same.both, [])
})

test('409 sem a versão em que comecei: fica tudo meu', () => {
  const mine = draftFrom({ title: 'Meu' })
  assert.equal(rebase(mine, null, draftFrom({ title: 'Deles' })).draft, mine)
})

test('o rascunho guardado leva a versão em que a edição começou, para o rebase', () => {
  const st = memory()
  const v1 = draftFrom({ title: 'A', content: { summary: 'x' } })
  saveDraft(st, 'p1', 2, { ...v1, title: 'B' }, v1)
  const got = loadDraft(st, 'p1')
  assert.equal(got.base.content.summary, 'x')
  assert.equal(got.draft.title, 'B')
  saveDraft(st, 'p2', 2, v1)
  assert.equal(loadDraft(st, 'p2').base, null)
})

test('anual que não mudou não vai no PATCH', () => {
  const base = draftFrom({ title: 'A', kind: 'ANNUAL', annual: emptyAnnual('SEMESTRE') })
  const body = patchFor({ ...base, title: 'B' }, base, 1)
  assert.deepEqual(body, { expectedVersion: 1, title: 'B' })
})

test('sem id na sessão ninguém edita, nem plano sem autor', () => {
  assert.deepEqual(planRights({ authorUserId: undefined }, { role: 'TEACHER' }), { edit: false, remove: false })
})

test('divisão nova vale para o ano inteiro (periodNumber 0)', () => {
  assert.equal(emptyAnnual('BIMESTRE').periodNumber, 0)
})

test('cada campo com erro cai na aba certa, como as abas da main', () => {
  assert.equal(tabOfField('content.summary'), 'visao')
  assert.equal(tabOfField('content.stages[2].name'), 'roteiro')
  assert.equal(tabOfField('content.homework'), 'roteiro')
  assert.equal(tabOfField('content.assessment[0]'), 'avaliacao')
  assert.equal(tabOfField('content.notes'), 'recursos')
  assert.equal(tabOfField('durationMinutes'), 'roteiro')
  assert.equal(tabOfField('bnccSkills.EF06MA01'), 'visao')
  assert.equal(tabOfField('title'), null)
  assert.equal(tabOfField('content.desconhecido'), null)
})

test('abas com erro saem na ordem das abas, sem repetir', () => {
  assert.deepEqual(tabsWithErrors({ 'content.notes': 'x', 'content.stages[0].name': 'y', 'content.stages[1].name': 'z' }, { EF06MA01: 'w' }), [
    'visao',
    'roteiro',
    'recursos',
  ])
  assert.deepEqual(tabsWithErrors({}, {}), [])
  assert.deepEqual(tabsWithErrors(undefined, undefined), [])
})
