import { isSmallSample, smallSampleHelp } from '../lib/indicatorTerms.js'
import './InfoTip.css'

/** Marca "amostra pequena" (F04-5). Sem students, quem chama já decidiu. */
export default function SmallSample({ students, cut, block = false }) {
  if (students !== undefined && !isSmallSample(students, cut)) return null
  // O espaço separa a marca do nome para quem ouve ou copia a linha.
  return <>{' '}<span className={`small-sample${block ? ' small-sample--block' : ''}`} title={smallSampleHelp(cut)}>amostra pequena</span></>
}
