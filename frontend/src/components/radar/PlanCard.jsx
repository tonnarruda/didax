import { useState } from 'react'

import { discardSuggestion } from '../../api/radar.js'
import { formToPlan, planEmpty, planToForm } from '../../lib/radar.js'
import { Button, SectionCard } from '../planEditor/PlanEditorParts.jsx'
import { Spinner } from '../ui.jsx'
import PlanFields, { PlanView } from './PlanFields.jsx'

/** O plano na página da intervenção: ler e, para quem conduz, editar. */
export default function PlanCard({ it, manage, busy, onSave }) {
  const [form, setForm] = useState(null)
  const [suggestion, setSuggestion] = useState('')
  const empty = planEmpty(it.plan)
  if (empty && !manage) return null
  const cancel = () => {
    if (suggestion) discardSuggestion(suggestion).catch(() => {})
    setSuggestion('')
    setForm(null)
  }
  const save = async () => {
    const plan = formToPlan(form) ?? { objective: '', strategies: [], activities: [], success_criteria: '' }
    if (await onSave({ plan, suggestion_id: suggestion || undefined })) {
      setSuggestion('')
      setForm(null)
    }
  }
  return (
    <SectionCard title="Plano" action={manage && !form && !empty ? <Button variant="ghost" disabled={busy} onClick={() => setForm(planToForm(it.plan))}>Editar</Button> : null}>
      {form ? (
        <>
          <PlanFields form={form} onChange={setForm} suggestionId={suggestion} onSuggestion={setSuggestion} disabled={busy}
            ask={{ classId: it.class_id, subject: it.subject, skillCodes: it.skill_codes, studentIds: (it.students ?? []).map((s) => s.id) }} />
          <div className="rd-actions">
            <Button disabled={busy} onClick={save}>{busy ? <Spinner /> : null} Salvar plano</Button>
            <Button variant="ghost" disabled={busy} onClick={cancel}>Cancelar</Button>
          </div>
        </>
      ) : empty ? (
        <>
          <p className="rd-muted">Sem plano ainda. Diga o objetivo, o que vai ser feito e como saber que deu certo.</p>
          <div className="rd-actions"><Button variant="secondary" disabled={busy} onClick={() => setForm(planToForm(null))}>Montar o plano</Button></div>
        </>
      ) : <PlanView plan={it.plan} />}
    </SectionCard>
  )
}
