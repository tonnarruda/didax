import { useEffect, useId, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'

import { applyProposal, listSchools } from './api.js'
import { useConfirm } from './Confirm.jsx'
import { dateLabel, todayISO } from './contracts.js'
import { formatBRL, levelLabel } from './proposals.js'

/** Resumo do que o contrato grava na escola, para a confirmação (CT-03). */
export function applySummary(p, schoolName, startsOn) {
  const t = p.terms
  const franchise = t.teachers * t.credits_per_teacher
  const price = t.mode === 'valor_fechado' && t.fixed_period === 'ano' ? `${formatBRL(t.fixed_cents)} por ano` : `${formatBRL(p.totals.monthly_cents)} por mês`
  return `${schoolName} passa a ter ${t.teachers} vagas de professor, ${t.credits_per_teacher} créditos de IA por professor (${franchise.toLocaleString('pt-BR')} por mês) e ${levelLabel(t.package)}${t.fluency ? ' com Letramento' : ''}. Cada professor ativo recebe ${t.credits_per_teacher} créditos sem a coordenação precisar liberar. Valor de ${price} a partir de ${dateLabel(startsOn)}, já com todas as mensalidades da vigência.`
}

/**
 * Proposta aceita → contrato da escola (SPEC-024 CT-02, ON-01): escolhe uma
 * escola já cadastrada sem contrato ou cadastra a escola nova já com o
 * contrato.
 */
export default function ApplyProposal({ proposal }) {
  const uid = useId()
  const navigate = useNavigate()
  const confirm = useConfirm()
  const [schools, setSchools] = useState(null)
  const [schoolId, setSchoolId] = useState(proposal.customer.school_id ?? '')
  const [startsOn, setStartsOn] = useState(todayISO())
  const [billingDay, setBillingDay] = useState('10')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    listSchools()
      .then((list) => setSchools(list.filter((s) => !s.contract)))
      .catch((err) => setError(err.message))
  }, [])

  if (proposal.contract_id)
    return (
      <p className="bo__ok" role="status">
        Contrato criado a partir desta proposta.{' '}
        {proposal.customer.school_id && <Link to={`/escolas/${proposal.customer.school_id}/contrato`}>Ver o contrato da escola</Link>}
      </p>
    )

  const submit = async (e) => {
    e.preventDefault()
    const day = Number(billingDay)
    if (!schoolId) return setError('Escolha a escola ou cadastre uma escola nova.')
    if (!/^\d{4}-\d{2}-\d{2}$/.test(startsOn)) return setError('Informe a data de início.')
    if (!Number.isInteger(day) || day < 1 || day > 28) return setError('O vencimento deve ser um dia de 1 a 28.')
    const school = schools?.find((s) => s.id === schoolId)
    if (!(await confirm({ title: 'Criar o contrato desta escola?', message: applySummary(proposal, school?.name ?? 'A escola', startsOn), confirmLabel: 'Criar contrato' }))) return
    setBusy(true)
    setError('')
    try {
      await applyProposal(proposal.id, { version: proposal.version, school_id: schoolId, starts_on: startsOn, billing_day: day })
      navigate(`/escolas/${schoolId}/contrato`)
    } catch (err) {
      setError(err.status === 409 ? `${err.message} Recarregue a proposta.` : err.message)
      setBusy(false)
    }
  }

  return (
    <section className="bo__card bo-apply" aria-labelledby={`${uid}-title`}>
      <div>
        <h2 id={`${uid}-title`} className="bo-section__title">
          Criar o contrato da escola
        </h2>
        <p className="bo-section__sub">A proposta foi aceita. O contrato grava na escola as vagas, os créditos de IA e os módulos, e cria as mensalidades da vigência inteira.</p>
      </div>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      <form className="bo-apply" onSubmit={submit} noValidate>
        <div className="bo-apply__grid">
          <div className="field">
            <label className="field__label" htmlFor={`${uid}-school`}>
              Escola
            </label>
            <select id={`${uid}-school`} className="select" value={schoolId} onChange={(e) => setSchoolId(e.target.value)} disabled={!schools}>
              <option value="">{schools ? 'Escolha uma escola sem contrato' : 'Carregando…'}</option>
              {(schools ?? []).map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
          </div>
          <div className="field">
            <label className="field__label" htmlFor={`${uid}-start`}>
              Início
            </label>
            <input id={`${uid}-start`} className="input" type="date" value={startsOn} onChange={(e) => setStartsOn(e.target.value)} />
          </div>
          <div className="field">
            <label className="field__label" htmlFor={`${uid}-day`}>
              Dia do vencimento
            </label>
            <input id={`${uid}-day`} className="input" inputMode="numeric" value={billingDay} onChange={(e) => setBillingDay(e.target.value.replace(/\D/g, ''))} />
          </div>
        </div>
        <div className="bo-apply__actions">
          <button type="submit" className="btn btn--primary" disabled={busy || !schools}>
            {busy ? 'Criando…' : 'Criar contrato'}
          </button>
          <Link to={`/escolas/nova?proposta=${encodeURIComponent(proposal.id)}`} className="btn btn--ghost">
            Cadastrar escola nova com este contrato
          </Link>
        </div>
      </form>
    </section>
  )
}
