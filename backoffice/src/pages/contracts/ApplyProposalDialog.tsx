import { useState } from 'react'
import type { ContractRow } from '@/api/commercial'
import { contractOpsApi, type Proposal } from '@/api/contractOps'
import { ApiError, errorMessage } from '@/services/errors'
import { Button, Field, FormGrid, Modal, useToast } from '@/ui'
import { formatCents } from '@/utils/format'
import { isISODate } from '../finance/money'
import { SchoolAddressContactFields } from '../schools/SchoolAddressContactFields'
import { emptyProfile, maskCNPJ, maskPhone, profilePayload, serverErrors, suggestSchoolId, validateProfile, type ProfileErrors, type ProfileForm } from '../schools/profile'
import { packageLabel, proposalNumber } from './labels'

function todayISO(): string {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

/** Cadastro da escola nova a partir dos dados do cliente da proposta. */
export function profileFromProposal(p: Proposal): ProfileForm {
  const c = p.customer
  const base = emptyProfile()
  return {
    ...base,
    id: suggestSchoolId(c.name),
    name: c.name,
    legal_name: c.legal_name,
    cnpj: maskCNPJ(c.cnpj),
    address: { ...base.address, city: c.city, uf: c.uf },
    contact: { name: c.contact_name, email: c.contact_email, phone: maskPhone(c.contact_phone) },
  }
}

type Target = 'new' | 'existing'

/**
 * Gerar contrato da proposta aceita. Proposta de escola já cadastrada vai
 * direto para ela; cliente ainda sem cadastro (lead) tem a escola cadastrada
 * no mesmo passo, com o que a proposta já sabe preenchido.
 */
export function ApplyProposalDialog({ proposal: p, schools, onClose, onApplied }: { proposal: Proposal; schools: ContractRow[]; onClose: () => void; onApplied: (schoolId: string) => void }) {
  const toast = useToast()
  const linked = p.customer.school_id ? schools.find((s) => s.school_id === p.customer.school_id) : undefined
  const free = schools.filter((s) => s.status !== 'active')
  const [target, setTarget] = useState<Target>('new')
  const [schoolId, setSchoolId] = useState('')
  const [profile, setProfile] = useState<ProfileForm>(() => profileFromProposal(p))
  const [startsOn, setStartsOn] = useState(todayISO())
  const [day, setDay] = useState('10')
  const [errors, setErrors] = useState<ProfileErrors>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)

  const setP = (k: 'name' | 'legal_name' | 'cnpj', v: string) => setProfile((x) => ({ ...x, [k]: v, ...(k === 'name' ? { id: suggestSchoolId(v) } : {}) }))
  const setAddr = (k: keyof ProfileForm['address'], v: string) => setProfile((x) => ({ ...x, address: { ...x.address, [k]: v } }))
  const setContact = (k: keyof ProfileForm['contact'], v: string) => setProfile((x) => ({ ...x, contact: { ...x.contact, [k]: v } }))
  const creating = !linked && target === 'new'

  async function submit() {
    const e: ProfileErrors = {}
    if (!linked && target === 'existing' && !schoolId) e.school = 'Escolha a escola.'
    if (!isISODate(startsOn)) e.starts = 'Informe o início.'
    const d = Number(day)
    if (!/^\d+$/.test(day) || d < 1 || d > 28) e.day = 'Use um dia de 1 a 28.'
    if (creating) Object.assign(e, validateProfile(profile))
    setErrors(e)
    if (Object.keys(e).length) {
      setFormError('Confira os campos destacados.')
      return
    }
    setFormError(undefined)
    setBusy(true)
    try {
      const base = { version: p.version, starts_on: startsOn, billing_day: d }
      const v = await contractOpsApi.applyProposal(
        p.id,
        creating ? { ...base, new_school: { ...profilePayload(profile), id: '' } } : { ...base, school_id: linked?.school_id ?? schoolId },
      )
      toast.success(creating ? 'Escola cadastrada e contrato gerado.' : 'Contrato gerado.')
      onApplied(v.school_id)
    } catch (err) {
      if (err instanceof ApiError && err.details.length) setErrors(serverErrors(err.details))
      setFormError(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  const monthly = p.totals.annual_cents > 0 ? `${formatCents(p.totals.annual_cents)} por ano` : `${formatCents(p.totals.monthly_cents)} por mês`
  return (
    <Modal
      wide={creating}
      title={`Gerar contrato · proposta nº ${proposalNumber(p.number)}`}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void submit()}>
            {creating ? 'Cadastrar escola e gerar contrato' : 'Gerar contrato'}
          </Button>
        </>
      }
    >
      <form
        className="stack"
        noValidate
        aria-label="Gerar contrato"
        onSubmit={(e) => {
          e.preventDefault()
          void submit()
        }}
      >
        <p className="muted">
          {p.terms.level_label || packageLabel(p.terms.package)} · {monthly}
          {p.terms.pilot ? ' · escola-piloto' : ''}. As mensalidades da vigência são geradas na hora.
        </p>
        {formError && (
          <p className="notice notice--danger" role="alert">
            {formError}
          </p>
        )}

        {linked ? (
          <p className="notice">
            Escola: <strong>{linked.school_name}</strong>
            {linked.status === 'active' && ' — já tem contrato ativo; o servidor recusa. Edite o contrato existente.'}
          </p>
        ) : (
          <fieldset className="flag-mode">
            <legend className="field__label">{p.customer.name} ainda não é escola no Didax</legend>
            <label className="check">
              <input type="radio" name="target" checked={target === 'new'} onChange={() => setTarget('new')} />
              <span>Cadastrar a escola agora (recomendado)</span>
            </label>
            <label className="check">
              <input type="radio" name="target" checked={target === 'existing'} onChange={() => setTarget('existing')} />
              <span>Já está cadastrada com outro nome</span>
            </label>
          </fieldset>
        )}

        <FormGrid>
          {!linked && target === 'existing' && (
            <Field label="Escola" required error={errors.school} hint="Só aparecem escolas sem contrato ativo." wide>
              <select className="input" value={schoolId} onChange={(e) => setSchoolId(e.target.value)}>
                <option value="">Escolha…</option>
                {free.map((s) => (
                  <option key={s.school_id} value={s.school_id}>
                    {s.school_name}
                    {s.organization_name && s.organization_name !== s.school_name ? ` · ${s.organization_name}` : ''}
                  </option>
                ))}
              </select>
            </Field>
          )}
          <h3 className="form-section">Vigência</h3>
          <Field label="Início da vigência" required error={errors.starts}>
            <input className="input" type="date" value={startsOn} onChange={(e) => setStartsOn(e.target.value)} />
          </Field>
          <Field label="Dia do vencimento" required error={errors.day} hint="De 1 a 28.">
            <input className="input" inputMode="numeric" value={day} onChange={(e) => setDay(e.target.value.replace(/\D/g, ''))} />
          </Field>

          {creating && (
            <>
              <h3 className="form-section">Cadastro da escola</h3>
              <p className="muted small field--wide">Veio da proposta o que ela já tinha. Complete o que falta: o cadastro da escola é obrigatório.</p>
              <Field label="Nome da escola" required error={errors.name}>
                <input className="input" value={profile.name} maxLength={120} onChange={(e) => setP('name', e.target.value)} />
              </Field>
              <Field label="Razão social" required error={errors.legal_name}>
                <input className="input" value={profile.legal_name} maxLength={160} onChange={(e) => setP('legal_name', e.target.value)} />
              </Field>
              <Field label="CNPJ" required error={errors.cnpj}>
                <input className="input" inputMode="numeric" value={profile.cnpj} onChange={(e) => setP('cnpj', maskCNPJ(e.target.value))} />
              </Field>
              <SchoolAddressContactFields p={profile} errors={errors} setAddr={setAddr} setContact={setContact} />
            </>
          )}
        </FormGrid>
        <button type="submit" hidden />
      </form>
    </Modal>
  )
}
