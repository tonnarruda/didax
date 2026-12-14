/**
 * Navegação do app do professor (build `--mode app`): para cada tela de
 * detalhe, o título do topo e para onde o "voltar" leva. As telas das abas
 * (Início, Planos, Provas, Correção) e o Banco de questões não têm voltar.
 */
const DETAIL = [
  { re: /^\/planos\/novo\/?$/, title: 'Novo plano', back: '/planos' },
  { re: /^\/planos\/[^/]+\/?$/, title: 'Plano de aula', back: '/planos' },
  { re: /^\/avaliacoes\/novo\/?$/, title: 'Nova avaliação', back: '/avaliacoes' },
  { re: /^\/avaliacoes\/[^/]+\/?$/, title: 'Avaliação', back: '/avaliacoes' },
  { re: /^\/correcoes\/lotes\/[^/]+\/?$/, title: 'Lote de correção', back: '/correcoes' },
  { re: /^\/banco-de-questoes\/?$/, title: 'Banco de questões', back: '/' },
  { re: /^\/ia-didax\/?$/, title: 'Tuco', back: '/' },
]

/** { title, back } da tela de detalhe, ou null nas telas das abas. */
export function appDetail(pathname = '/') {
  const hit = DETAIL.find((d) => d.re.test(pathname))
  return hit ? { title: hit.title, back: hit.back } : null
}

/**
 * O que o botão voltar do Android faz: 'exit' no Início, 'history' quando
 * há tela anterior no app, senão vai para a tela-mãe (ou o Início).
 */
export function backAction(pathname = '/', historyIdx = 0) {
  if (pathname === '/' || pathname === '') return { type: 'exit' }
  if (historyIdx > 0) return { type: 'history' }
  return { type: 'go', to: appDetail(pathname)?.back ?? '/' }
}
