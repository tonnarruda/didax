import { useState } from 'react'
import { emptyOrgProfile, ORG_STATUS_LABELS, type OrgProfile, type OrgStatus } from '@/api/organizations'
import { ApiError } from '@/services/errors'
import { Button, Field, FormGrid, Modal } from '@/ui'

const FIELD_ERRORS: Record<string, string> = {
  required: 'Obrigatório.',
  invalid: 'Valor inválido.',
  too_long: 'Texto longo demais.',
}

/** Cadastro e edição da organização (RF-002). Só o nome é obrigatório. */
export function OrgForm({ initial, creating, onSave, onClose }: {
  initial?: OrgProfile
  creating?: boolean
  onSave: (p: OrgProfile, status?: OrgStatus) => Promise<unknown>
  onClose: () => void
}) {
  const [p, setP] = useState<OrgProfile>(() => structuredClone(initial ?? emptyOrgProfile()))
  const [status, setStatus] = useState<OrgStatus>('prospect')
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)
  const [formError, setFormError] = useState<string>()

  const set = <K extends keyof OrgProfile>(k: K, v: OrgProfile[K]) => setP((x) => ({ ...x, [k]: v }))
  const setAddr = (k: keyof OrgProfile['address'], v: string) => setP((x) => ({ ...x, address: { ...x.address, [k]: v } }))
  const setContact = (which: 'commercial_contact' | 'admin_contact', k: 'name' | 'email' | 'phone', v: string) =>
    setP((x) => ({ ...x, [which]: { ...x[which], [k]: v } }))

  async function submit() {
    if (!p.name.trim()) {
      setErrors({ name: 'Obrigatório.' })
      return
    }
    setBusy(true)
    setFormError(undefined)
    try {
      await onSave(p, creating ? status : undefined)
      onClose()
    } catch (e) {
      if (e instanceof ApiError && e.details.length) {
        setErrors(Object.fromEntries(e.details.map((d) => [d.field, FIELD_ERRORS[d.reason] ?? d.reason])))
      }
      setFormError(e instanceof Error ? e.message : 'Erro ao salvar.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      wide
      title={creating ? 'Nova organização' : 'Editar organização'}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void submit()}>
            {creating ? 'Cadastrar' : 'Salvar'}
          </Button>
        </>
      }
    >
      <form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault()
          void submit()
        }}
      >
        {formError && (
          <p className="notice notice--danger" role="alert">
            {formError}
          </p>
        )}
        <FormGrid>
          <Field label="Nome" required error={errors.name}>
            <input className="input" value={p.name} onChange={(e) => set('name', e.target.value)} maxLength={160} />
          </Field>
          <Field label="Razão social" error={errors.legal_name}>
            <input className="input" value={p.legal_name} onChange={(e) => set('legal_name', e.target.value)} maxLength={160} />
          </Field>
          <Field label="CNPJ" hint="Quando aplicável." error={errors.cnpj}>
            <input className="input" inputMode="numeric" value={p.cnpj} onChange={(e) => set('cnpj', e.target.value)} />
          </Field>
          {creating && (
            <Field label="Status inicial">
              <select className="input" value={status} onChange={(e) => setStatus(e.target.value as OrgStatus)}>
                {(['prospect', 'onboarding', 'active'] as OrgStatus[]).map((s) => (
                  <option key={s} value={s}>
                    {ORG_STATUS_LABELS[s]}
                  </option>
                ))}
              </select>
            </Field>
          )}
          <Field label="E-mail institucional" error={errors.email}>
            <input className="input" type="email" value={p.email} onChange={(e) => set('email', e.target.value)} />
          </Field>
          <Field label="Telefone">
            <input className="input" type="tel" value={p.phone} onChange={(e) => set('phone', e.target.value)} />
          </Field>
          <h3 className="form-section">Endereço</h3>
          <Field label="CEP" error={errors['address.cep']}>
            <input className="input" inputMode="numeric" value={p.address.cep} onChange={(e) => setAddr('cep', e.target.value)} />
          </Field>
          <Field label="Logradouro">
            <input className="input" value={p.address.street} onChange={(e) => setAddr('street', e.target.value)} />
          </Field>
          <Field label="Número">
            <input className="input" value={p.address.number} onChange={(e) => setAddr('number', e.target.value)} />
          </Field>
          <Field label="Complemento">
            <input className="input" value={p.address.complement} onChange={(e) => setAddr('complement', e.target.value)} />
          </Field>
          <Field label="Bairro">
            <input className="input" value={p.address.district} onChange={(e) => setAddr('district', e.target.value)} />
          </Field>
          <Field label="Cidade">
            <input className="input" value={p.address.city} onChange={(e) => setAddr('city', e.target.value)} />
          </Field>
          <Field label="UF" error={errors['address.uf']}>
            <input className="input" maxLength={2} value={p.address.uf} onChange={(e) => setAddr('uf', e.target.value.toUpperCase())} />
          </Field>
          {(['commercial_contact', 'admin_contact'] as const).map((which) => (
            <div key={which} className="field--wide form-grid">
              <h3 className="form-section">{which === 'commercial_contact' ? 'Responsável comercial' : 'Responsável administrativo'}</h3>
              <Field label="Nome">
                <input className="input" value={p[which].name} onChange={(e) => setContact(which, 'name', e.target.value)} />
              </Field>
              <Field label="E-mail" error={errors[`${which}.email`]}>
                <input className="input" type="email" value={p[which].email} onChange={(e) => setContact(which, 'email', e.target.value)} />
              </Field>
              <Field label="Telefone">
                <input className="input" type="tel" value={p[which].phone} onChange={(e) => setContact(which, 'phone', e.target.value)} />
              </Field>
            </div>
          ))}
          <Field label="Observações internas" hint="Só a equipe DIDAX vê." wide error={errors.notes}>
            <textarea className="input" rows={3} value={p.notes} onChange={(e) => set('notes', e.target.value)} maxLength={4000} />
          </Field>
        </FormGrid>
        <button type="submit" hidden />
      </form>
    </Modal>
  )
}
