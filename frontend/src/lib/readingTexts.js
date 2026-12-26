// Biblioteca de textos da Fluência Leitora. Funções puras, testadas em
// readingTexts.test.js.
import { GRADES, genresFor, gradeStage } from './literacy.js'

/** A leitura em voz alta vai do 1º ao 9º ano. */
export const READING_GRADES = GRADES.slice(0, 9)
export const DIFFICULTY_LABEL = { facil: 'Fácil', media: 'Média', dificil: 'Difícil' }
// Os mesmos limites do backend.
const MIN_WORDS = 5
const MAX_BYTES = 20000

export const countWords = (text) => text.split(/\s+/).filter((w) => /[\p{L}\p{N}]/u.test(w)).length

export const emptyText = (grade = 'EF2') => ({ title: '', content: '', author: '', source: '', genre: '', grade, difficulty: '' })

export const textToForm = (t) => Object.fromEntries(Object.keys(emptyText()).map((k) => [k, t[k] ?? '']))

/** Gêneros da série; o já gravado continua na lista. */
export const genreOptions = (form) => [...new Set([...genresFor(gradeStage(form.grade)), ...(form.genre ? [form.genre] : [])])]

/** O primeiro problema do formulário; vazio quando dá para salvar. */
export function textProblem(form, { isNew = false } = {}) {
  if (!form.title.trim()) return 'Escreva o título.'
  if (countWords(form.content) < MIN_WORDS) return `O texto precisa ter pelo menos ${MIN_WORDS} palavras.`
  if (new TextEncoder().encode(form.content.trim()).length > MAX_BYTES) return 'O texto é longo demais.'
  if (isNew && !form.difficulty) return 'Escolha a dificuldade.'
  return ''
}

/** Há pelo menos dois textos da mesma série e dificuldade: dá para comparar início e fim sem reler. */
export function hasComparablePair(items) {
  const seen = new Set()
  return items.some((t) => {
    const key = `${t.grade}|${t.difficulty}`
    if (t.difficulty && seen.has(key)) return true
    seen.add(key)
    return false
  })
}
