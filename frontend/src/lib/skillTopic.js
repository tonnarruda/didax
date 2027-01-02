/**
 * O assunto de uma habilidade BNCC, tirado do texto oficial: sem os verbos do
 * começo ("Resolver e elaborar problemas que envolvam…") e até a primeira
 * oração. É um recorte, nunca uma reescrita: a base não tem nome curto. Quando
 * a regra não acha um assunto claro, devolve o começo da descrição.
 */
const MAX = 72
// Infinitivo no começo: "Compreender, comparar e ordenar", "(Re)elaborar".
const VERB = /^(?:\(?re\)?-?)?[a-zà-ú]+(?:ar|er|ir|or|ôr)(?:-se)?$/i
// Terminam como verbo e não são.
const NOT_VERB = new Set(['lugar', 'escolar', 'familiar', 'popular', 'particular', 'valor', 'cor', 'autor', 'leitor', 'caráter', 'poder', 'mar', 'ar', 'por'])
const LINK = /^(?:e|ou|e\/ou)$/i
const ADVERB = /mente$/i
const FILLER = /^(?:(?:diferentes |diversos |novos )?problemas? (?:que envolvam?|envolvendo|com|de|do|da|sobre|cujos? .*? (?:envolvam|envolva))|situações-problema (?:que envolvam|envolvendo|de|com)|(?:o |a )?(?:significado|conceito|noção|ideia|importância|uso)s? (?:de|do|da|dos|das))\s+/i
const LEAD = /^(?:os|as|o|a|em|ao|aos|à|às|no|na|nos|nas|de|do|da|dos|das|com|sobre|que|um|uma|por|para|entre)\s+/i
const CLAUSE = /(?:[;:.]|,(?=\s)| (?:cujas?|cujos?|utilizando|identificando|reconhecendo|considerando|por meio de|com base em|a fim de|para que|de modo a|tais como|como [oa]s? que|levando em conta|com e sem|com ou sem)(?=\s))/i

// Sem a vírgula: para "Palavras, frases, textos curtos".
const WIDE = /[;:.]|,? (?:cujas?|cujos?|[a-zà-ú]+ndo|como [oa]s? que|por meio de|com base em|a fim de|para que|de modo a|com e sem|com ou sem)(?=\s)/i
const VAGUE = /^(?:meio|forma|modo|maneira|apoio|autonomia|partir|seu|sua|que|ou|verbal)\b/i

export function skillTopic(description = '') {
  const text = String(description ?? '').replace(/^\([^)]*\)\s*/, '').replace(/\s*\([^)]*\)/g, '').replace(/\s+/g, ' ').trim()
  if (!text) return ''
  const words = text.split(' ')
  let i = 0
  let verbs = 0
  while (i < words.length) {
    const w = words[i].replace(/[,;]$/, '')
    if (isVerb(w)) verbs += 1
    else if (!(verbs > 0 && (LINK.test(w) || ADVERB.test(w)))) break
    i += 1
  }
  let rest = words.slice(i).join(' ')
  // "Ler e compreender, com autonomia, cartas": o aparte entre vírgulas sai.
  if (i > 0 && /,$/.test(words[i - 1])) rest = rest.replace(/^(?:com|por|em|de)\s[^,]*,\s*/i, '')
  rest = rest.replace(FILLER, '')
  while (LEAD.test(rest)) rest = rest.replace(LEAD, '')
  const topic = cut(rest)
  if (verbs === 0 || topic.length < 6 || VAGUE.test(topic)) return clip(text)
  return clip(topic.charAt(0).toUpperCase() + topic.slice(1))
}

const isVerb = (w) => VERB.test(w) && !NOT_VERB.has(w.toLowerCase())

/** Até a primeira oração ou o segundo verbo; palavra sozinha leva a lista. */
function cut(rest) {
  const next = [...rest.matchAll(/ e ([a-zà-ú]+(?:-\S+)?)/gi)].find((m) => isVerb(m[1]) || /[áêí]-l[oa]s?$/i.test(m[1]))
  const base = (next ? rest.slice(0, next.index) : rest).replace(/ e (?:de|do|da) /gi, ' e ')
  const at = base.search(CLAUSE)
  const head = (at > 0 ? base.slice(0, at) : base).trim()
  if (head.length >= 14 || at < 0) return head
  const wide = base.search(WIDE)
  return (wide > 0 ? base.slice(0, wide) : base).trim()
}

/** Corta na palavra, sem terminar em "de" ou "e". */
function clip(s) {
  const clean = s.replace(/[.,;:]$/, '')
  if (clean.length <= MAX) return clean
  return `${clean.slice(0, MAX + 1).replace(/\s+\S*$/, '').replace(/(?:\s+(?:e|ou|de|do|da|dos|das|em|no|na|com|a|o|à|ao|por|para))+$/i, '')}…`
}
