import { useId } from 'react'

/**
 * Chip de habilidade BNCC com a descrição oficial num tooltip próprio. O
 * tooltip nativo (title) demora, às vezes nem aparece e não funciona no toque
 * nem pelo teclado; este aparece na hora ao passar o mouse, ao focar (Tab) e
 * ao tocar no chip. children: ações dentro do chip (ex.: remover).
 */
export default function SkillChip({ code, description = '', className = '', children = null }) {
  const tipId = useId()
  return (
    <span className={`qcard__skill skill-chip ${className}`.trim()} tabIndex={0} aria-describedby={tipId}>
      {code}
      {children}
      <span role="tooltip" id={tipId} className="skill-chip__tip">
        <strong>{code}</strong>
        {description || 'Descrição indisponível no catálogo.'}
      </span>
    </span>
  )
}
