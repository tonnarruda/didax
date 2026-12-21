/**
 * Defesa extra na tela (RF-010: não expor tokens, senhas, segredos nem dado
 * pessoal desnecessário). O backend já limpa a causa (ops.ScrubDetail); aqui
 * mascaramos o que ainda parecer e-mail, token, chave ou CPF antes de mostrar.
 */
const PATTERNS: [RegExp, string][] = [
  [/Bearer\s+[A-Za-z0-9._~+/=-]+/gi, 'Bearer [oculto]'],
  [/\bsk-[A-Za-z0-9_-]{8,}/g, '[chave oculta]'],
  [/\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+/g, '[token oculto]'],
  [/((?:password|senha|token|secret|api[_-]?key|authorization)\s*["']?\s*[=:]\s*["']?)[^\s"',}]+/gi, '$1[oculto]'],
  [/(mongodb(?:\+srv)?:\/\/)[^@\s]+@/gi, '$1[oculto]@'],
  [/[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}/g, '[e-mail oculto]'],
  [/\b\d{3}\.\d{3}\.\d{3}-\d{2}\b/g, '[CPF oculto]'],
]

export function redact(text: string | null | undefined): string {
  let s = text ?? ''
  for (const [re, rep] of PATTERNS) s = s.replace(re, rep)
  return s
}
