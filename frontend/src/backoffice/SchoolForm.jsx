import { cloneElement, useId, useState } from 'react'

import {
  FLUENCY_ADDON,
  MODULE_PACKAGES,
  productName,
  UFS,
  parseTeacherLimit,
  maskCEP,
  maskCNPJ,
  maskPhone,
  profilePayload,
  suggestSchoolId,
  validateProfile,
} from './format.js'

/**
 * Cadastro da escola (BO-11): identificação, endereço, responsável e plano.
 * Criar mostra tudo num formulário só (com ID). Editar mostra uma parte por
 * aba (`only`): 'plan' é o contrato (módulos e limite de professores),
 * 'profile' é o cadastro (identificação, endereço e responsável). O plano é
 * fechado (SPEC-022): o que cada um inclui fica na página Módulos. plan traz
 * o plano atual (null = fora dos planos), o limite de professores e a
 * ocupação, para a dica do campo.
 */
export default function SchoolForm({ initial, mode, onSubmit, onCancel, plan = null, only = null }) {
  const creating = mode === 'create'
  const showPlan = creating || only !== 'profile'
  const showProfile = creating || only !== 'plan'
  const [p, setP] = useState(initial)
  const [idTouched, setIdTouched] = useState(!creating)
  const [errors, setErrors] = useState({})
  const [serverError, setServerError] = useState('')
  const [busy, setBusy] = useState(false)
  // Plano (SPEC-022 MD-05): escola nova nasce no Core. Escola fora dos
  // planos mostra a combinação atual até o operador escolher um plano.
  const [pkg, setPkg] = useState(creating ? 'core' : (plan?.package ?? ''))
  // Letramento: vendido à parte, soma-se a qualquer nível.
  const [fluency, setFluency] = useState(Boolean(plan?.fluency))
  const [limit, setLimit] = useState(String(plan?.teacherLimit ?? 0))

  const effective = creating && !idTouched ? { ...p, id: suggestSchoolId(p.name) } : p
  const set = (patch) => setP((cur) => ({ ...cur, ...patch }))
  const setAddr = (patch) => setP((cur) => ({ ...cur, address: { ...cur.address, ...patch } }))
  const setContact = (patch) => setP((cur) => ({ ...cur, contact: { ...cur.contact, ...patch } }))

  const submit = async (event) => {
    event.preventDefault()
    // Sem mexer no cadastro, ele não é validado nem regravado: escola antiga
    // com cadastro incompleto ainda troca de plano.
    const profileChanged = showProfile && (creating || JSON.stringify(profilePayload(effective)) !== JSON.stringify(profilePayload(initial)))
    const found = profileChanged ? validateProfile(effective, { requireId: creating }) : {}
    const teacherLimit = showPlan ? parseTeacherLimit(limit) : null
    if (showPlan && teacherLimit === null) found.teacher_limit = 'Use um número de 0 (sem limite) a 100.000.'
    setErrors(found)
    setServerError('')
    if (Object.keys(found).length > 0) return
    setBusy(true)
    try {
      await onSubmit(profileChanged ? profilePayload(effective) : null, showPlan ? { package: pkg, fluency, teacherLimit } : null)
    } catch (err) {
      const fieldErrors = {}
      for (const d of err.details ?? []) fieldErrors[d.field] = 'Verifique este campo.'
      setErrors(fieldErrors)
      setServerError(
        err.code === 'conflict' && /CNPJ/.test(err.message)
          ? 'Já existe uma escola com este CNPJ.'
          : err.code === 'conflict'
            ? 'Já existe uma escola com este ID.'
            : err.message,
      )
    } finally {
      setBusy(false)
    }
  }

  const uid = useId()
  // Rótulo por htmlFor e mensagem por aria-describedby: o erro não entra no nome do campo.
  const field = (key, label, input, { wide = false, hint } = {}) => {
    const id = `${uid}-${key}`
    const note = errors[key] || hint
    return (
      <div className={`field${errors[key] ? ' field--error' : ''}${wide ? ' bo__wide' : ''}`}>
        <label className="field__label" htmlFor={id}>
          {label}
        </label>
        {cloneElement(input, {
          id,
          'aria-invalid': errors[key] ? 'true' : undefined,
          'aria-describedby': note ? `${id}-note` : undefined,
        })}
        {note && (
          <span id={`${id}-note`} className={errors[key] ? 'field__error' : 'field__hint'}>
            {note}
          </span>
        )}
      </div>
    )
  }

  const modulesFieldset = (
    <fieldset>
      <legend>Módulos</legend>
      <div className="bo__grid">
        {field(
          'package',
          'Módulos contratados',
          <select className="select" value={pkg} onChange={(e) => setPkg(e.target.value)}>
            {pkg === '' && (
              <option value="" disabled>
                Combinação antiga (escolha um nível)
              </option>
            )}
            {MODULE_PACKAGES.map((m) => (
              <option key={m.id} value={m.id}>
                {productName(m.label)}
              </option>
            ))}
          </select>,
          { hint: 'O Gestão inclui tudo do Core. O que cada um traz está em Módulos, no menu.' },
        )}
        <div className="field bo__wide">
          <label className="bo__check">
            <input type="checkbox" checked={fluency} onChange={(e) => setFluency(e.target.checked)} aria-describedby={`${uid}-fluency-note`} />
            {productName(FLUENCY_ADDON.label)}
          </label>
          <span id={`${uid}-fluency-note`} className="field__hint">
            Módulo adicional: combina com Core ou Gestão.
          </span>
        </div>
        {field(
          'teacher_limit',
          'Limite de professores',
          <input className="input" inputMode="numeric" value={limit} onChange={(e) => setLimit(e.target.value.replace(/\D/g, ''))} />,
          { hint: plan?.teachersHint ? `0 = sem limite. ${plan.teachersHint}` : '0 = sem limite. Convite conta desde o envio; desativar libera a vaga.' },
        )}
      </div>
    </fieldset>
  )

  return (
    <form className="bo__card bo__schoolform" onSubmit={submit} noValidate aria-label={creating ? 'Nova escola' : only === 'plan' ? 'Contrato da escola' : 'Cadastro da escola'}>
      {serverError && (
        <p className="bo__alert" role="alert">
          {serverError}
        </p>
      )}

      {!creating && showPlan && modulesFieldset}
      {showProfile && (
        <>
          <fieldset>
            <legend>Identificação</legend>
            <div className="bo__grid">
              {field('name', 'Nome da escola', <input className="input" value={p.name} maxLength={120} onChange={(e) => set({ name: e.target.value })} />, { wide: true })}
              {field('legal_name', 'Razão social', <input className="input" value={p.legal_name} maxLength={160} onChange={(e) => set({ legal_name: e.target.value })} />, { wide: true })}
              {field('cnpj', 'CNPJ', <input className="input" inputMode="numeric" value={p.cnpj} onChange={(e) => set({ cnpj: maskCNPJ(e.target.value) })} placeholder="00.000.000/0000-00" />)}
              {field(
                'id',
                'ID no sistema',
                <input
                  className="input bo__mono"
                  value={effective.id}
                  disabled={!creating}
                  onChange={(e) => {
                    setIdTouched(true)
                    set({ id: e.target.value.trim() })
                  }}
                />,
                { hint: creating ? 'Sugerido pelo nome. Não muda depois.' : 'Não pode ser alterado.' },
              )}
            </div>
          </fieldset>

          <fieldset>
            <legend>Endereço</legend>
            <div className="bo__grid">
              {field('street', 'Logradouro', <input className="input" value={p.address.street} maxLength={160} onChange={(e) => setAddr({ street: e.target.value })} />, { wide: true })}
              {field('number', 'Número', <input className="input" value={p.address.number} maxLength={20} onChange={(e) => setAddr({ number: e.target.value })} />)}
              {field('complement', 'Complemento (opcional)', <input className="input" value={p.address.complement} maxLength={80} onChange={(e) => setAddr({ complement: e.target.value })} />)}
              {field('district', 'Bairro', <input className="input" value={p.address.district} maxLength={80} onChange={(e) => setAddr({ district: e.target.value })} />)}
              {field('cep', 'CEP', <input className="input" inputMode="numeric" value={p.address.cep} onChange={(e) => setAddr({ cep: maskCEP(e.target.value) })} placeholder="00000-000" />)}
              {field('city', 'Cidade', <input className="input" value={p.address.city} maxLength={80} onChange={(e) => setAddr({ city: e.target.value })} />)}
              {field(
                'uf',
                'UF',
                <select className="select" value={p.address.uf} onChange={(e) => setAddr({ uf: e.target.value })}>
                  <option value="">Selecione</option>
                  {UFS.map((uf) => (
                    <option key={uf} value={uf}>
                      {uf}
                    </option>
                  ))}
                </select>,
              )}
            </div>
          </fieldset>

          <fieldset>
            <legend>Responsável na escola</legend>
            <div className="bo__grid">
              {field('contact_name', 'Nome', <input className="input" value={p.contact.name} maxLength={120} onChange={(e) => setContact({ name: e.target.value })} />, { wide: true })}
              {field('contact_email', 'E-mail', <input className="input" type="email" value={p.contact.email} onChange={(e) => setContact({ email: e.target.value })} />)}
              {field('contact_phone', 'Telefone', <input className="input" inputMode="tel" value={p.contact.phone} onChange={(e) => setContact({ phone: maskPhone(e.target.value) })} placeholder="(00) 00000-0000" />)}
            </div>
          </fieldset>
        </>
      )}

      {creating && modulesFieldset}

      <div className="bo__formactions">
        <button className="btn btn--primary" type="submit" disabled={busy}>
          {busy ? 'Salvando…' : creating ? 'Criar escola' : only === 'plan' ? 'Salvar contrato' : 'Salvar cadastro'}
        </button>
        {onCancel && (
          <button className="btn btn--ghost" type="button" onClick={onCancel} disabled={busy}>
            Cancelar
          </button>
        )}
      </div>
    </form>
  )
}
