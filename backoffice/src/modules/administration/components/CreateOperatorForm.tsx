import { useState, type FormEvent } from 'react'
import { Button, Card, FormField } from '@/components'
import { ROLE_LABELS, type Role } from '@/types/auth'
import { hasErrors, validateOperator, type OperatorFormErrors, type OperatorFormValues } from '../validations/operator'

const ROLES = Object.keys(ROLE_LABELS) as Role[]

/** Cadastro de administrador: e-mail, nome e perfil (obrigatório, sem padrão). */
export function CreateOperatorForm({ busy, onSubmit, onCancel }: { busy: boolean; onSubmit: (v: { email: string; name: string; role: Role }) => void; onCancel: () => void }) {
  const [values, setValues] = useState<OperatorFormValues>({ email: '', name: '', role: '' })
  const [errors, setErrors] = useState<OperatorFormErrors>({})

  function set<K extends keyof OperatorFormValues>(k: K, v: OperatorFormValues[K]) {
    setValues((s) => ({ ...s, [k]: v }))
    if (errors[k]) setErrors((e) => ({ ...e, [k]: undefined }))
  }

  function submit(e: FormEvent) {
    e.preventDefault()
    const errs = validateOperator(values)
    setErrors(errs)
    if (hasErrors(errs) || !values.role) return
    onSubmit({ email: values.email.trim().toLowerCase(), name: values.name.trim(), role: values.role })
  }

  return (
    <Card title="Cadastrar administrador">
      <form onSubmit={submit} noValidate aria-label="Cadastrar administrador">
        <div className="form-grid">
          <FormField label="Nome" required error={errors.name}>
            <input className="input" value={values.name} onChange={(e) => set('name', e.target.value)} maxLength={120} autoComplete="off" />
          </FormField>
          <FormField label="E-mail" required error={errors.email} hint="Somente pessoas da equipe DIDAX.">
            <input className="input" type="email" value={values.email} onChange={(e) => set('email', e.target.value)} autoComplete="off" />
          </FormField>
          <FormField label="Perfil" required error={errors.role}>
            <select className="input" value={values.role} onChange={(e) => set('role', e.target.value as Role | '')}>
              <option value="">Escolha o perfil</option>
              {ROLES.map((r) => (
                <option key={r} value={r}>
                  {ROLE_LABELS[r]}
                </option>
              ))}
            </select>
          </FormField>
        </div>
        <div className="form-actions">
          <Button variant="ghost" onClick={onCancel} disabled={busy}>
            Cancelar
          </Button>
          <Button type="submit" variant="primary" busy={busy}>
            Cadastrar
          </Button>
        </div>
      </form>
    </Card>
  )
}
