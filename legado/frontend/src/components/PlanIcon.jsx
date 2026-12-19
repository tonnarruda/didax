import {
  IconBookText,
  IconColumn,
  IconFlask,
  IconGlobe,
  IconLanguage,
  IconMath,
  IconPalette,
  IconLessonPlan,
} from './icons/Icons.jsx'
import { subjectTone } from '../lib/format.js'
import './PlanIcon.css'

/**
 * Ícone do plano, escolhido pela disciplina.
 *
 * A disciplina é texto livre no backend, então a correspondência é por trecho do
 * nome; o que não casa cai no ícone genérico de plano — melhor um ícone neutro
 * que um ícone errado.
 */
const BY_SUBJECT = [
  [/matem/i, IconMath],
  [/portug/i, IconBookText],
  [/hist/i, IconColumn],
  [/ciên|cien|quím|quim|fís|fis|biolog/i, IconFlask],
  [/geo/i, IconGlobe],
  [/ingl|espanh|idioma/i, IconLanguage],
  [/arte|música|musica/i, IconPalette],
]

export function PlanIcon({ subject = '', size = 'md' }) {
  const found = BY_SUBJECT.find(([pattern]) => pattern.test(subject))
  const Icon = found?.[1] ?? IconLessonPlan
  return (
    <span className={`plan-icon plan-icon--${subjectTone(subject)} plan-icon--${size}`}>
      <Icon />
    </span>
  )
}
