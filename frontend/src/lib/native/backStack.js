/**
 * Quem responde ao botão voltar do Android antes da navegação: o que estiver
 * aberto por cima (câmera em rajada, painel). O último a entrar responde.
 */
const stack = []

/** Registra um "fechar" para o voltar; devolve a função que o remove. */
export function pushBack(handler) {
  stack.push(handler)
  return () => {
    const i = stack.lastIndexOf(handler)
    if (i >= 0) stack.splice(i, 1)
  }
}

/** Chama o "fechar" de cima. true se alguém respondeu. */
export function popBack() {
  const top = stack[stack.length - 1]
  if (!top) return false
  top()
  return true
}
