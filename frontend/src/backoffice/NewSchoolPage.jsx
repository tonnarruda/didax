import { useNavigate } from 'react-router-dom'

import { createSchool } from './api.js'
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
        onSubmit={async (body) => {
          const created = await createSchool(body)
          navigate(`/backoffice/escolas/${created.id}/usuarios`)
        }}
        onCancel={() => navigate('/backoffice/escolas')}
      />
    </section>
  )
}
