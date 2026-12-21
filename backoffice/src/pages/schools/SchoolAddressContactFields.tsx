import { Field } from '@/ui'
import { maskCEP, maskPhone, UFS, type ProfileErrors, type ProfileForm } from './profile'

/**
 * Endereço e responsável do cadastro completo da escola. Usado no cadastro
 * da escola e no "Gerar contrato" de proposta para cliente ainda sem cadastro.
 * Vai dentro de um FormGrid.
 */
export function SchoolAddressContactFields({
  p,
  errors,
  setAddr,
  setContact,
}: {
  p: ProfileForm
  errors: ProfileErrors
  setAddr: (k: keyof ProfileForm['address'], v: string) => void
  setContact: (k: keyof ProfileForm['contact'], v: string) => void
}) {
  return (
    <>
      <h3 className="form-section">Endereço</h3>
      <Field label="CEP" required error={errors.cep}>
        <input className="input" inputMode="numeric" value={p.address.cep} onChange={(e) => setAddr('cep', maskCEP(e.target.value))} />
      </Field>
      <Field label="Logradouro" required error={errors.street}>
        <input className="input" value={p.address.street} maxLength={160} onChange={(e) => setAddr('street', e.target.value)} />
      </Field>
      <Field label="Número" required error={errors.number}>
        <input className="input" value={p.address.number} maxLength={20} onChange={(e) => setAddr('number', e.target.value)} />
      </Field>
      <Field label="Complemento" error={errors.complement}>
        <input className="input" value={p.address.complement} maxLength={80} onChange={(e) => setAddr('complement', e.target.value)} />
      </Field>
      <Field label="Bairro" required error={errors.district}>
        <input className="input" value={p.address.district} maxLength={80} onChange={(e) => setAddr('district', e.target.value)} />
      </Field>
      <Field label="Cidade" required error={errors.city}>
        <input className="input" value={p.address.city} maxLength={80} onChange={(e) => setAddr('city', e.target.value)} />
      </Field>
      <Field label="UF" required error={errors.uf}>
        <select className="input" value={p.address.uf} onChange={(e) => setAddr('uf', e.target.value)}>
          <option value="">Escolha</option>
          {UFS.map((u) => (
            <option key={u} value={u}>
              {u}
            </option>
          ))}
        </select>
      </Field>

      <h3 className="form-section">Responsável pela escola</h3>
      <Field label="Nome do responsável" required error={errors.contact_name}>
        <input className="input" value={p.contact.name} maxLength={120} onChange={(e) => setContact('name', e.target.value)} />
      </Field>
      <Field label="E-mail do responsável" required error={errors.contact_email}>
        <input className="input" type="email" value={p.contact.email} onChange={(e) => setContact('email', e.target.value)} />
      </Field>
      <Field label="Telefone do responsável" required error={errors.contact_phone}>
        <input className="input" type="tel" value={p.contact.phone} onChange={(e) => setContact('phone', maskPhone(e.target.value))} />
      </Field>
    </>
  )
}
