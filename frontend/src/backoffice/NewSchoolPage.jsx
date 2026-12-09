import { Link, useNavigate } from 'react-router-dom'

import { IconChevronLeft } from '../components/icons/Icons.jsx'

import { createSchool, setTeacherLimit } from './api.js'
import { emptyProfile } from './format.js'
import { PageHead } from './Page.jsx'
import SchoolForm from './SchoolForm.jsx'

/** Cadastro de escola nova (BO-11). */
export default function NewSchoolPage() {
  const navigate = useNavigate()
  return (
    <section className="bo-page">
      <PageHead title="Nova escola" sub="Depois de criar, importe as turmas e as pessoas da escola.">
        <Link to="/backoffice/escolas" className="bo-back bo-back--top">
          <IconChevronLeft aria-hidden="true" /> Escolas
        </Link>
      </PageHead>
      <SchoolForm
        mode="create"
        initial={emptyProfile()}
        onSubmit={async (body, plan) => {
          const created = await createSchool({ ...body, package: plan.package, fluency: plan.fluency })
          // Limite de professores (LP-01): só grava se o operador informou.
          if (plan.teacherLimit > 0) await setTeacherLimit(created.id, { teacher_limit: plan.teacherLimit })
          navigate(`/backoffice/escolas/${created.id}/usuarios`)
        }}
        onCancel={() => navigate('/backoffice/escolas')}
      />
    </section>
  )
}
