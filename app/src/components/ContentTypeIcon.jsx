import {
  IconLibrary,
  IconTypeAssessment,
  IconTypeMaterial,
  IconTypePlan,
  IconTypeQuestion,
} from './icons/Icons.jsx'
import './PlanIcon.css'

export const CONTENT_TYPES = {
  plan: { Icon: IconTypePlan, tone: 'violet' },
  assessment: { Icon: IconTypeAssessment, tone: 'teal' },
  material: { Icon: IconTypeMaterial, tone: 'amber' },
  question: { Icon: IconTypeQuestion, tone: 'indigo' },
}

const FALLBACK = { Icon: IconLibrary, tone: 'violet' }

export function ContentTypeIcon({ type, size = 'md' }) {
  const { Icon, tone } = CONTENT_TYPES[type] ?? FALLBACK
  return (
    <span className={`plan-icon plan-icon--${tone} plan-icon--${size}`} aria-hidden="true">
      <Icon />
    </span>
  )
}
