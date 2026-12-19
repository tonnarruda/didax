import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import {
  completeness,
  countsByDefault,
  countsForGrade,
  gradeHint,
  durationLabel,
  greetingFor,
  greetingName,
  initials,
  originLabel,
  scoreLabel,
  statusLabel,
  subjectTone,
} from './format.js'

describe('durationLabel', () => {
  it('trata ausência e frações de aula', () => {
    assert.equal(durationLabel(0), '—')
    assert.equal(durationLabel(null), '—')
    assert.equal(durationLabel(20), '20 min')
  })

  it('converte minutos em aulas de 50 min', () => {
    assert.equal(durationLabel(50), '1 aula (50 min)')
    assert.equal(durationLabel(100), '2 aulas (100 min)')
  })
})

describe('completeness', () => {
  it('retorna 0 sem plano', () => {
    assert.equal(completeness(null), 0)
    assert.equal(completeness(undefined), 0)
  })

  it('sobe com campos editoriais preenchidos', () => {
    const empty = completeness({ info: {}, content: {} })
    const filled = completeness({
      info: {
        title: 'Aula',
        subject: 'História',
        grade: '9º ano',
        duration_minutes: 50,
      },
      content: {
        objectives: ['Obj'],
        competencies: ['C'],
        skills: ['S'],
        syllabus: 'Conteúdo',
        methodology: 'Expositiva',
        stages: [{ name: 'A' }],
        resources: ['Livro'],
        assessment: ['Prova'],
      },
    })
    assert.equal(empty, 0)
    assert.equal(filled, 100)
  })
})

describe('rótulos e tom', () => {
  it('traduz status e origem do backend', () => {
    assert.equal(statusLabel.draft, 'Rascunho')
    assert.equal(statusLabel.published, 'Publicado')
    assert.equal(originLabel.ai, 'Gerado com IA')
  })

  it('escolhe tom visual por disciplina', () => {
    assert.equal(subjectTone('História'), 'amber')
    assert.equal(subjectTone('Matemática'), 'violet')
    assert.equal(subjectTone(''), 'violet')
  })
})

describe('scoreLabel', () => {
  it('usa vírgula decimal e uma casa', () => {
    assert.equal(scoreLabel(7.5), '7,5')
    assert.equal(scoreLabel(10), '10,0')
    assert.equal(scoreLabel(0), '0,0')
    assert.equal(scoreLabel('8.25'), '8,3')
  })
  it('mostra traço quando não há nota', () => {
    assert.equal(scoreLabel(null), '—')
    assert.equal(scoreLabel(undefined), '—')
    assert.equal(scoreLabel(''), '—')
    assert.equal(scoreLabel('abc'), '—')
  })
})

describe('greetingName', () => {
  it('usa o primeiro nome e preserva o título do diretório', () => {
    assert.equal(greetingName('Prof. Ana Silva'), 'Prof. Ana')
    assert.equal(greetingName('Dir. Helena Prado'), 'Dir. Helena') // F1-01
    assert.equal(greetingName('Professora Márcia Souza'), 'Professora Márcia')
    assert.equal(greetingName('  João   Pereira '), 'João')
    assert.equal(greetingName('Márcia'), 'Márcia')
  })

  it('devolve vazio sem nome', () => {
    assert.equal(greetingName(''), '')
    assert.equal(greetingName(undefined), '')
    assert.equal(greetingName(null), '')
  })
})

describe('greetingFor', () => {
  it('usa o nome de exibição escolhido, como a pessoa escreveu', () => {
    assert.equal(greetingFor({ name: 'Joao Sales', display_name: 'John' }), 'John')
    assert.equal(greetingFor({ name: 'Joao Sales', display_name: 'Dr. John Smith' }), 'Dr. John Smith')
  })

  it('sem escolha, usa o nome curto do backoffice', () => {
    assert.equal(greetingFor({ name: 'Prof. Ana Silva', display_name: 'Prof. Ana Silva' }), 'Prof. Ana')
    assert.equal(greetingFor({ name: 'Joao Sales' }), 'Joao')
    assert.equal(greetingFor({ name: 'Joao Sales', display_name: '  ' }), 'Joao')
    assert.equal(greetingFor(null), '')
  })
})

describe('initials', () => {
  it('pega primeira e última inicial, sem o título', () => {
    assert.equal(initials('Prof. Ana Silva'), 'AS')
    assert.equal(initials('Coord. Célia Mendes'), 'CM')
    assert.equal(initials('márcia de souza'), 'MS')
    assert.equal(initials('Márcia'), 'M')
    assert.equal(initials(''), '')
  })
})

describe('countsForGrade', () => {
  it('simulado fica fora da média por padrão; os demais contam', () => {
    assert.equal(countsByDefault('simulado'), false)
    for (const kind of ['prova', 'trabalho', 'atividade', '', undefined]) assert.equal(countsByDefault(kind), true)
  })

  it('a escolha do professor vence o padrão do tipo', () => {
    assert.equal(countsForGrade('simulado', null), false)
    assert.equal(countsForGrade('simulado', true), true)
    assert.equal(countsForGrade('prova', false), false)
    assert.equal(countsForGrade('prova', undefined), true)
  })
})

describe('gradeHint', () => {
  it('segue a escolha do professor, não só o tipo', () => {
    assert.equal(gradeHint('prova', null), 'A nota entra na média do aluno.')
    // Recuperação (F2-07): atividade marcada como fora da média.
    assert.equal(gradeHint('atividade', false), 'A nota não entra na média do aluno.')
    assert.equal(gradeHint('simulado', null), 'Simulado é treino: por padrão a nota não entra na média.')
    assert.equal(gradeHint('simulado', true), 'A nota entra na média do aluno.')
  })
})
