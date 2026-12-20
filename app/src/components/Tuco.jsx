import tucoPng from '/tuco.png'

/** Tuco, mascote do Didax. */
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
