import logoPng from '/didax-logo.png'

/**
 * Wordmark Didax, acima do menu.
 *
 * Asset oficial: imagens/didax.png, processado para public/didax-logo.png
 * (fundo branco removido — inclusive os contornos internos de "d", "a" e "x" —
 * recortado na bounding box e reamostrado para 2x a altura de render).
 *
 * Os atributos width/height passam o aspecto 320x96 ao navegador para evitar
 * layout shift; o tamanho real vem do CSS (.logo), que a sidebar recolhida
 * sobrescreve.
 */
export default function Logo() {
  return (
    <img className="logo" src={logoPng} alt="Didax" width={320} height={96} />
  )
}
