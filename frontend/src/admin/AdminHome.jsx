import { useEffect, useState } from 'react'

import {
  IconArrowRight, IconClipboardCheck, IconLogout, IconReports, IconStudents, IconTeachers,
} from '../components/icons/Icons.jsx'
import Logo from '../components/Logo.jsx'
import { Banner, Spinner } from '../components/ui.jsx'
import { useDocumentTitle } from '../hooks/useDocumentTitle.js'
import { getLastSchool, isSuspended, saveLastSchool, startSchool, VIEW_ROLES } from '../lib/adminSession.js'
import { greetingName } from '../lib/format.js'
import SchoolCombo from './SchoolCombo.jsx'

const ROLE_ICON = { diretor: IconReports, coordenador: IconClipboardCheck, professor: IconTeachers, aluno: IconStudents }

/** Página inicial do admin: a escola no topo e o papel no centro. */
export default function AdminHome({ operator, schools, notice, onOpen, onLeave }) {
  useDocumentTitle('Admin')
  const { items, error, load } = schools
  const [schoolId, setSchoolId] = useState(getLastSchool)
  const [choosing, setChoosing] = useState(false)
  const school = startSchool(items ?? [], schoolId)
  const blocked = !school || isSuspended(school)

  useEffect(load, [load])

  const pick = (s) => {
    saveLastSchool(s.id)
    setSchoolId(s.id)
  }
  const name = greetingName(operator?.name ?? '')

  return (
    <div className="admin-page">
      <header className="admin-head">
        <Logo />
        <div className="admin-head__right">
          <SchoolCombo schools={schools} value={school?.id} label={school?.name} open={choosing} onOpenChange={setChoosing} onPick={pick} />
          <button type="button" className="admin-head__leave" title="Sair" aria-label="Sair" onClick={onLeave}>
            <IconLogout aria-hidden="true" />
          </button>
        </div>
      </header>
      <main className="admin-main">
        {notice && <Banner tone="error">{notice}</Banner>}
        {!items && !error && <div className="admin-empty"><Spinner label="Carregando escolas" /></div>}
        {!items && error && (
          <div className="admin-empty" role="alert">
            <p>{error}</p>
            <button type="button" className="btn btn--ghost" onClick={load}>Tentar de novo</button>
          </div>
        )}
        {items && (
          <>
            <section className="card admin-hello">
              <h1 className="admin-hello__title">{name ? `Olá, ${name}!` : 'Olá!'}</h1>
              <Intro school={school} hasSchools={items.length > 0} onChoose={() => setChoosing(true)} />
            </section>
            {items.length > 0 && (
              <section aria-labelledby="admin-roles">
                <h2 className="admin-h2" id="admin-roles">Com qual papel você quer entrar?</h2>
                <ul className="admin-roles">
                  {VIEW_ROLES.map(({ role, label, about }) => {
                    const Icon = ROLE_ICON[role]
                    return (
                      <li key={role}>
                        <button
                          type="button"
                          className="card admin-role"
                          disabled={blocked}
                          onClick={() => onOpen({ role, schoolId: school.id, schoolName: school.name })}
                        >
                          <span className="admin-role__tile"><Icon aria-hidden="true" /></span>
                          <span className="admin-role__text">
                            <strong>{label}</strong>
                            <span>{about}</span>
                          </span>
                          <IconArrowRight className="admin-role__go" aria-hidden="true" />
                        </button>
                      </li>
                    )
                  })}
                </ul>
              </section>
            )}
            {school && <Numbers school={school} />}
          </>
        )}
      </main>
    </div>
  )
}

function Intro({ school, hasSchools, onChoose }) {
  if (!hasSchools) return <p className="admin-hello__text">Nenhuma escola cadastrada. Cadastre a primeira no backoffice.</p>
  if (!school) {
    return (
      <>
        <p className="admin-hello__text">Escolha uma escola para começar.</p>
        <button type="button" className="btn btn--primary" onClick={onChoose}>Escolher escola</button>
      </>
    )
  }
  if (isSuspended(school)) {
    return <p className="admin-hello__text"><strong>{school.name}</strong> está suspensa. Reative no backoffice ou escolha outra escola.</p>
  }
  return <p className="admin-hello__text">Você está em <strong>{school.name}</strong>. O que você alterar vale para a escola.</p>
}

/** Tamanho da escola: diz de antemão se há o que ver nela. */
function Numbers({ school }) {
  const pending = school.teachers_pending
  const numbers = [
    ['Alunos com login', school.students],
    ['Turmas', school.classes],
    ['Professores ativos', school.teachers_active, pending > 0 && `${pending} ${pending === 1 ? 'convite pendente' : 'convites pendentes'}`],
  ]
  return (
    <section aria-labelledby="admin-numbers">
      <h2 className="admin-h2" id="admin-numbers">A escola hoje</h2>
      <dl className="card admin-numbers">
        {numbers.map(([label, n, note]) => (
          <div key={label}>
            <dt>{label}</dt>
            <dd>{(n ?? 0).toLocaleString('pt-BR')}{note && <span>{note}</span>}</dd>
          </div>
        ))}
      </dl>
    </section>
  )
}
