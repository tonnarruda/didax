import tucoPng from '/tuco.png'

/**
 * Tuco — mascote do Didax.
 *
 * Asset oficial: imagens/dica-do-tuco.png, processado para public/tuco.png
 * (moldura removida e fundo branco tornado transparente via flood fill, para
 * assentar sobre o lilás do banner).
 */
export default function Tuco({ className = '' }) {
  return (
    <img
      className={className}
      src={tucoPng}
      alt="Tuco, mascote do Didax"
      width={574}
      height={720}
    />
  )
}
