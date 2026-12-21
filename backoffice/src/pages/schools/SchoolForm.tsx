import { useState } from 'react'
import { organizationsApi } from '@/api/organizations'
import type { School, SchoolProfileInput } from '@/api/schools'
import { useAsync } from '@/hooks/useAsync'
import { ApiError, errorMessage } from '@/services/errors'
import { Button, Field, FormGrid, Modal } from '@/ui'
import { SchoolAddressContactFields } from './SchoolAddressContactFields'
import {
  emptyProfile, maskCNPJ, PACKAGES, profileFromSchool, profilePayload, serverErrors, suggestSchoolId, validateProfile,
  type ProfileErrors, type ProfileForm,
} from './profile'

/**
 * Cadastro e edição da escola (RF-003). O backend exige o cadastro completo
 * (school.Profile.ValidateComplete). Na criação: organização (vazio = cria uma
 * com o nome da escola), nível de módulos e Letramento.
 */
export function SchoolForm({ school, onSave, onClose }: {
  school?: School
  onSave: (body: SchoolProfileInput) => Promise<unknown>
  onClose: () => void
}) {
  const creating = !school
  const [p, setP] = useState<ProfileForm>(() => (school ? profileFromSchool(school) : emptyProfile()))
  const [idTouched, setIdTouched] = useState(false)
  const [orgId, setOrgId] = useState('')
  const [pkg, setPkg] = useState('core')
  const [fluency, setFluency] = useState(false)
  const [errors, setErrors] = useState<ProfileErrors>({})
  const [formError, setFormError] = useState<string>()
  const [busy, setBusy] = useState(false)
  const orgs = useAsync(() => (creating ? organizationsApi.list().then((r) => r.items.filter((o) => o.status !== 'canceled')) : Promise.resolve([])), [creating])

  const effective: ProfileForm = creating && !idTouched ? { ...p, id: suggestSchoolId(p.name) } : p
  const set = (k: 'id' | 'name' | 'legal_name' | 'cnpj', v: string) => setP((x) => ({ ...x, [k]: v }))
  const setAddr = (k: keyof ProfileForm['address'], v: string) => setP((x) => ({ ...x, address: { ...x.address, [k]: v } }))
  const setContact = (k: keyof ProfileForm['contact'], v: string) => setP((x) => ({ ...x, contact: { ...x.contact, [k]: v } }))

  async function submit() {
    const found = validateProfile(effective, { requireId: creating })
    setErrors(found)
    if (Object.keys(found).length) {
      setFormError('Confira os campos destacados.')
      return
    }
    setBusy(true)
    setFormError(undefined)
    try {
      const body = profilePayload(effective)
      await onSave(creating ? { ...body, organization_id: orgId || undefined, package: pkg, fluency } : { ...body, id: undefined })
      onClose()
    } catch (e) {
      if (e instanceof ApiError && e.details.length) setErrors(serverErrors(e.details))
      setFormError(e instanceof ApiError && e.isConflict ? `${e.message} Confira o ID e o CNPJ.` : errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      wide
      title={creating ? 'Nova escola' : 'Editar cadastro da escola'}
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancelar
          </Button>
          <Button variant="primary" busy={busy} onClick={() => void submit()}>
            {creating ? 'Cadastrar escola' : 'Salvar'}
          </Button>
        </>
      }
    >
      <form
        className="stack"
        noValidate
        aria-label={creating ? 'Nova escola' : 'Cadastro da escola'}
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
          <Field label="Nome da escola" required error={errors.name}>
            <input className="input" value={p.name} maxLength={120} onChange={(e) => set('name', e.target.value)} />
          </Field>
          {creating ? (
            <Field label="ID da escola" required error={errors.id} hint="Gerado pelo nome; não muda depois. Ex.: sch_colegio-sao-jose.">
              <input
                className="input"
                value={effective.id}
                maxLength={48}
                onChange={(e) => {
                  setIdTouched(true)
                  set('id', e.target.value.trim().toLowerCase())
                }}
              />
            </Field>
          ) : (
            <Field label="ID da escola" hint="Não muda depois do cadastro.">
              <input className="input" value={p.id} readOnly />
            </Field>
          )}
          <Field label="Razão social" required error={errors.legal_name}>
            <input className="input" value={p.legal_name} maxLength={160} onChange={(e) => set('legal_name', e.target.value)} />
          </Field>
          <Field label="CNPJ" required error={errors.cnpj}>
            <input className="input" inputMode="numeric" value={p.cnpj} onChange={(e) => set('cnpj', maskCNPJ(e.target.value))} />
          </Field>

          {creating && (
            <>
              <h3 className="form-section">Organização e produto</h3>
              <Field label="Organização" error={errors.organization_id} hint="Vazio cria uma organização com o nome da escola.">
                <select className="input" value={orgId} onChange={(e) => setOrgId(e.target.value)} disabled={!orgs.data}>
                  <option value="">Criar organização com o nome da escola</option>
                  {(orgs.data ?? []).map((o) => (
                    <option key={o.id} value={o.id}>
                      {o.name}
                    </option>
                  ))}
                </select>
              </Field>
              <Field label="Nível de módulos" error={errors.package}>
                <select className="input" value={pkg} onChange={(e) => setPkg(e.target.value)}>
                  {PACKAGES.map((x) => (
                    <option key={x.id} value={x.id}>
                      {x.label}
                    </option>
                  ))}
                </select>
              </Field>
              <div className="field field--wide">
                <label className="check">
                  <input type="checkbox" checked={fluency} onChange={(e) => setFluency(e.target.checked)} />
                  Letramento (vendido à parte)
                </label>
              </div>
              {orgs.error && <p className="notice notice--warn field--wide">Não foi possível carregar as organizações: {orgs.error}</p>}
            </>
          )}

          <SchoolAddressContactFields p={p} errors={errors} setAddr={setAddr} setContact={setContact} />
        </FormGrid>
        <button type="submit" hidden />
      </form>
    </Modal>
  )
}
