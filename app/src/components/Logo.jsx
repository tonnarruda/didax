import logoPng from '/didax-logo.png'

/** Wordmark Didax, acima do menu. */
export default function Logo() {
  return (
    <img className="logo" src={logoPng} alt="Didax" width={320} height={96} />
  )
}
