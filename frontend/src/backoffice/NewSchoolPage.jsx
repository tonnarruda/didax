import { useNavigate } from 'react-router-dom'

import { createSchool, setTeacherLimit } from './api.js'
import { emptyProfile } from './format.js'
import SchoolForm from './SchoolForm.jsx'

/** Cadastro de escola nova (BO-11). */
export default function NewSchoolPage() {
  const navigate = useNavigate()
  return (
    <section>
      <div className="bo__titlebar">
        <h1 className="bo__title">Nova escola</h1>
      </div>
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
