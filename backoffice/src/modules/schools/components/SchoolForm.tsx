import { useState, type FormEvent } from 'react'
import { Button, FormField } from '@/components'
import { ApiError, errorMessage } from '@/services/errors'
import type { SchoolProfileInput } from '../types'
import {
  PACKAGES,
  UFS,
  emptyProfile,
  maskCEP,
  maskCNPJ,
  maskPhone,
  parseTeacherLimit,
  profilePayload,
  suggestSchoolId,
  validateProfile,
  type ProfileErrors,
  type ProfileForm,
} from '../validations/schoolProfile'

export interface PlanInput {
  package: string
  fluency: boolean
  teacherLimit: number
}

interface SchoolFormProps {
  mode: 'create' | 'edit'
  initial?: ProfileForm
  onSubmit: (profile: SchoolProfileInput, plan: PlanInput | null) => Promise<void>
  onCancel: () => void
}

/**
 * Cadastro da escola: identificação, endereço, responsável e, ao criar, o
 * pacote (mesmos campos e validações do SchoolForm do backoffice antigo).
 */
export function SchoolForm({ mode, initial, onSubmit, onCancel }: SchoolFormProps) {
  const creating = mode === 'create'
  const [p, setP] = useState<ProfileForm>(initial ?? emptyProfile())
  const [idTouched, setIdTouched] = useState(!creating)
  const [pkg, setPkg] = useState('core')
  const [fluency, setFluency] = useState(false)
  const [limit, setLimit] = useState('0')
  const [errors, setErrors] = useState<ProfileErrors>({})
  const [serverError, setServerError] = useState('')
  const [busy, setBusy] = useState(false)

  const effective = creating && !idTouched ? { ...p, id: suggestSchoolId(p.name) } : p
  const set = (patch: Partial<ProfileForm>) => setP((c) => ({ ...c, ...patch }))
  const setAddr = (patch: Partial<ProfileForm['address']>) => setP((c) => ({ ...c, address: { ...c.address, ...patch } }))
  const setContact = (patch: Partial<ProfileForm['contact']>) => setP((c) => ({ ...c, contact: { ...c.contact, ...patch } }))

  async function submit(e: FormEvent) {
    e.preventDefault()
    const found = validateProfile(effective, { requireId: creating })
    const teacherLimit = creating ? parseTeacherLimit(limit) : 0
    if (creating && teacherLimit === null) found.teacher_limit = 'Use um número de 0 (sem limite) a 100.000.'
    setErrors(found)
    setServerError('')
    if (Object.keys(found).length) return
    setBusy(true)
    try {
      await onSubmit(profilePayload(effective), creating ? { package: pkg, fluency, teacherLimit: teacherLimit ?? 0 } : null)
    } catch (err) {
      if (err instanceof ApiError) {
        const fieldErrors: ProfileErrors = {}
        for (const d of err.details) fieldErrors[d.field] = 'Verifique este campo.'
        setErrors(fieldErrors)
        setServerError(
          err.code === 'conflict' && /CNPJ/.test(err.message)
            ? 'Já existe uma escola com este CNPJ.'
            : err.code === 'conflict'
              ? 'Já existe uma escola com este ID.'
              : errorMessage(err),
        )
      } else {
        setServerError(errorMessage(err))
      }
    } finally {
      setBusy(false)
    }
  }

  return (
    <form onSubmit={submit} noValidate aria-label={creating ? 'Nova escola' : 'Cadastro da escola'}>
      {serverError && (
        <p className="notice" role="alert">
          {serverError}
        </p>
      )}
      <h3 className="section-title">Identificação</h3>
      <div className="form-grid">
        <FormField label="Nome da escola" required error={errors.name}>
          <input className="input" value={p.name} maxLength={120} onChange={(e) => set({ name: e.target.value })} />
        </FormField>
        <FormField label="Razão social" required error={errors.legal_name}>
          <input className="input" value={p.legal_name} maxLength={160} onChange={(e) => set({ legal_name: e.target.value })} />
        </FormField>
        <FormField label="CNPJ" required error={errors.cnpj}>
          <input className="input" inputMode="numeric" placeholder="00.000.000/0000-00" value={p.cnpj} onChange={(e) => set({ cnpj: maskCNPJ(e.target.value) })} />
        </FormField>
        <FormField label="ID no sistema" error={errors.id} hint={creating ? 'Sugerido pelo nome. Não muda depois.' : 'Não pode ser alterado.'}>
          <input
            className="input"
            value={effective.id}
            disabled={!creating}
            onChange={(e) => {
              setIdTouched(true)
              set({ id: e.target.value.trim() })
            }}
          />
        </FormField>
      </div>

      <h3 className="section-title">Endereço</h3>
      <div className="form-grid">
        <FormField label="Logradouro" required error={errors.street}>
          <input className="input" value={p.address.street} maxLength={160} onChange={(e) => setAddr({ street: e.target.value })} />
        </FormField>
        <FormField label="Número" required error={errors.number}>
          <input className="input" value={p.address.number} maxLength={20} onChange={(e) => setAddr({ number: e.target.value })} />
        </FormField>
        <FormField label="Complemento (opcional)">
          <input className="input" value={p.address.complement} maxLength={80} onChange={(e) => setAddr({ complement: e.target.value })} />
        </FormField>
        <FormField label="Bairro" required error={errors.district}>
          <input className="input" value={p.address.district} maxLength={80} onChange={(e) => setAddr({ district: e.target.value })} />
        </FormField>
        <FormField label="CEP" required error={errors.cep}>
          <input className="input" inputMode="numeric" placeholder="00000-000" value={p.address.cep} onChange={(e) => setAddr({ cep: maskCEP(e.target.value) })} />
        </FormField>
        <FormField label="Cidade" required error={errors.city}>
          <input className="input" value={p.address.city} maxLength={80} onChange={(e) => setAddr({ city: e.target.value })} />
        </FormField>
        <FormField label="UF" required error={errors.uf}>
          <select className="input" value={p.address.uf} onChange={(e) => setAddr({ uf: e.target.value })}>
            <option value="">Selecione</option>
            {UFS.map((uf) => (
              <option key={uf} value={uf}>
                {uf}
              </option>
            ))}
          </select>
        </FormField>
      </div>

      <h3 className="section-title">Responsável na escola</h3>
      <div className="form-grid">
        <FormField label="Nome do responsável" required error={errors.contact_name}>
          <input className="input" value={p.contact.name} maxLength={120} onChange={(e) => setContact({ name: e.target.value })} />
        </FormField>
        <FormField label="E-mail" required error={errors.contact_email}>
          <input className="input" type="email" value={p.contact.email} onChange={(e) => setContact({ email: e.target.value })} />
        </FormField>
        <FormField label="Telefone" required error={errors.contact_phone}>
          <input className="input" inputMode="tel" placeholder="(00) 00000-0000" value={p.contact.phone} onChange={(e) => setContact({ phone: maskPhone(e.target.value) })} />
        </FormField>
      </div>

      {creating && (
        <>
          <h3 className="section-title">Pacote</h3>
          <div className="form-grid">
            <FormField label="Módulos contratados" hint="O Gestão inclui tudo do Core.">
              <select className="input" value={pkg} onChange={(e) => setPkg(e.target.value)}>
                {PACKAGES.map((o) => (
                  <option key={o.id} value={o.id}>
                    {o.label}
                  </option>
                ))}
              </select>
            </FormField>
            <FormField label="Limite de professores" hint="0 = sem limite." error={errors.teacher_limit}>
              <input className="input" inputMode="numeric" value={limit} onChange={(e) => setLimit(e.target.value.replace(/\D/g, ''))} />
            </FormField>
            <label className="field">
              <span className="field__label">Módulo adicional</span>
              <span>
                <input type="checkbox" checked={fluency} onChange={(e) => setFluency(e.target.checked)} /> DIDAX Letramento
              </span>
            </label>
          </div>
        </>
      )}

      <div className="form-actions">
        <Button variant="ghost" onClick={onCancel} disabled={busy}>
          Cancelar
        </Button>
        <Button variant="primary" type="submit" busy={busy}>
          {creating ? 'Criar escola' : 'Salvar cadastro'}
        </Button>
      </div>
    </form>
  )
}
