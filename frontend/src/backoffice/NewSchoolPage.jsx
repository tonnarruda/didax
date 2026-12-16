import { useEffect, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'

import { IconChevronLeft } from '../components/icons/Icons.jsx'

import { applyProposal, createSchool, getProposal, setTeacherLimit } from './api.js'
import { todayISO } from './contracts.js'
import { emptyProfile, maskCNPJ, maskPhone } from './format.js'
import { PageHead } from './Page.jsx'
import SchoolForm from './SchoolForm.jsx'

/** Cadastro inicial a partir do cliente da proposta (SPEC-024 ON-01). */
function profileFromProposal(p) {
  const base = emptyProfile()
  const c = p.customer
  return {
    ...base,
    name: c.name ?? '',
    legal_name: c.legal_name ?? '',
    cnpj: maskCNPJ(c.cnpj ?? ''),
    address: { ...base.address, city: c.city ?? '', uf: c.uf ?? '' },
    contact: { name: c.contact_name ?? '', email: c.contact_email ?? '', phone: maskPhone(c.contact_phone ?? '') },
  }
}

/**
 * Cadastro de escola nova (BO-11). Vindo de uma proposta aceita
 * (?proposta=ID), já sai com o contrato: vagas, créditos de IA, módulos e
 * cobranças (SPEC-024 ON-01).
 */
export default function NewSchoolPage() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const proposalId = params.get('proposta') ?? ''
  const [proposal, setProposal] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    if (!proposalId) return
    getProposal(proposalId)
      .then((p) => {
        if (p.status !== 'aceita' || p.contract_id) setError('Esta proposta não está aceita ou já virou contrato. Cadastre a escola sem ela ou volte à proposta.')
        else setProposal(p)
      })
      .catch((err) => setError(err.message))
  }, [proposalId])

  const fromProposal = Boolean(proposalId)
  if (fromProposal && !proposal && !error) return <p className="bo__muted">Carregando a proposta…</p>

  return (
    <section className="bo-page">
      <PageHead
        title="Nova escola"
        sub={
          proposal
            ? `Com o contrato da proposta Nº ${String(proposal.number).padStart(4, '0')}: ${proposal.terms.teachers} vagas e ${proposal.terms.credits_per_teacher} créditos de IA por professor.`
            : 'Depois de criar, importe as turmas e as pessoas da escola.'
        }
      >
        <Link to={proposal ? `/propostas/${proposal.id}` : '/escolas'} className="bo-back bo-back--top">
          <IconChevronLeft aria-hidden="true" /> {proposal ? 'Proposta' : 'Escolas'}
        </Link>
      </PageHead>
      {error && (
        <p className="bo__alert" role="alert">
          {error}
        </p>
      )}
      <SchoolForm
        mode="create"
        initial={proposal ? profileFromProposal(proposal) : emptyProfile()}
        plan={proposal ? { package: proposal.terms.package, fluency: proposal.terms.fluency, teacherLimit: proposal.terms.teachers } : null}
        onSubmit={async (body, plan) => {
          const created = await createSchool({ ...body, package: plan.package, fluency: plan.fluency })
          if (proposal) {
            // O contrato grava vagas, franquia, liberação padrão e módulos (CT-03).
            await applyProposal(proposal.id, { version: proposal.version, school_id: created.id, starts_on: todayISO() })
            navigate(`/escolas/${created.id}/contrato`)
            return
          }
          // Limite de professores (LP-01): só grava se o operador informou.
          if (plan.teacherLimit > 0) await setTeacherLimit(created.id, { teacher_limit: plan.teacherLimit })
          navigate(`/escolas/${created.id}/usuarios`)
        }}
        onCancel={() => navigate(proposal ? `/propostas/${proposal.id}` : '/escolas')}
      />
    </section>
  )
}
