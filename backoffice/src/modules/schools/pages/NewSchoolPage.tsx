import { Link, useNavigate } from 'react-router-dom'
import { Card, PageHeader, useToast } from '@/components'
import { SchoolForm } from '../components/SchoolForm'
import { schoolsApi } from '../services/api'

/**
 * Cadastro de escola (§3.2): POST /schools com o pacote; o limite de
 * professores, quando informado, vai em seguida (PATCH teacher-limit), como
 * no backoffice antigo.
 */
export function NewSchoolPage() {
  const navigate = useNavigate()
  const toast = useToast()
  return (
    <>
      <PageHeader
        title="Nova escola"
        subtitle="Depois de criar, cadastre a gestão da escola na aba Usuários."
        breadcrumb={<Link to="/escolas">Escolas</Link>}
      />
      <Card>
        <SchoolForm
          mode="create"
          onCancel={() => navigate('/escolas')}
          onSubmit={async (profile, plan) => {
            const created = await schoolsApi.create({ ...profile, package: plan?.package, fluency: plan?.fluency })
            if (plan && plan.teacherLimit > 0) {
              try {
                await schoolsApi.setTeacherLimit(created.id, plan.teacherLimit)
              } catch {
                toast.error('Escola criada, mas o limite de professores não foi gravado. Ajuste depois.')
              }
            }
            toast.success('Escola criada.')
            navigate(`/escolas/${created.id}?aba=usuarios`)
          }}
        />
      </Card>
    </>
  )
}
