import { emptyActivity, emptyAnnual, emptyStage, emptyUnit, errorUnder, LIMITS, PERIOD_KINDS } from '../../lib/plans.js'
import { Button, Field, PanelState } from '../ui'
import { ListEditor, move, NumberField, RepeatItem, Section, SkillPicker, SkillToggles, TextBlock } from './PlanParts.jsx'

/**
 * Plano de aula (SPEC-004 §5; SPEC-005 FR-89): todas as seções editáveis pelo
 * autor, ou só leitura. change(fn) recebe o conteúdo e devolve o novo.
 * fields: erros do 422 por caminho; skillErrors: {código: texto}.
 */
export function LessonEditor({ tab, draft, change, onDuration, durationError, readOnly, fields = {}, skillErrors = {}, classGroupId, subjectId }) {
  const c = draft.content
  const set = (key) => (v) => change((x) => ({ ...x, [key]: v }))
  const at = (path) => fields[`content.${path}`]
  const stagesTotal = c.stages.reduce((n, s) => n + (Number(s.durationMinutes) || 0), 0)
  const setStage = (i, patch) => change((x) => ({ ...x, stages: x.stages.map((s, j) => (j === i ? { ...s, ...patch } : s)) }))
  const setActivity = (i, patch) => change((x) => ({ ...x, activities: x.activities.map((a, j) => (j === i ? { ...a, ...patch } : a)) }))

  return (
    <>
      {tab === 'visao' && (
        <>
          <Section title="Resumo" empty={!c.summary.trim()} readOnly={readOnly}>
            <TextBlock label="Resumo da aula" hideLabel value={c.summary} onChange={set('summary')} readOnly={readOnly} error={at('summary')} rows={3} />
          </Section>

          <Section title="Objetivos de aprendizagem" empty={!c.objectives.length} readOnly={readOnly}>
            <ListEditor
              label="Objetivos"
              itemLabel="Objetivo"
              items={c.objectives}
              onChange={set('objectives')}
              readOnly={readOnly}
              err={(i) => at(`objectives[${i}]`)}
              addLabel="Adicionar objetivo"
            />
          </Section>

          <Section
            title="Habilidades BNCC relacionadas"
            hint="Só as da série e disciplina da turma."
            empty={!c.skills.length}
            readOnly={readOnly}
            aside={c.skills.length ? `${c.skills.length}` : null}
          >
            <SkillPicker
              skills={c.skills}
              onChange={set('skills')}
              classGroupId={classGroupId}
              subjectId={subjectId}
              readOnly={readOnly}
              errors={skillErrors}
              max={LIMITS.skills}
            />
            {at('skills') && <p className="field__error">{at('skills')}</p>}
          </Section>

          <Section title="Objetos de conhecimento" empty={!c.syllabus.trim()} readOnly={readOnly}>
            <TextBlock
              label="Objetos de conhecimento"
              hideLabel
              value={c.syllabus}
              onChange={set('syllabus')}
              readOnly={readOnly}
              error={at('syllabus')}
              rows={3}
            />
          </Section>

          <Section title="Metodologia" empty={!c.methodology.trim()} readOnly={readOnly}>
            <TextBlock
              label="Metodologia"
              hideLabel
              value={c.methodology}
              onChange={set('methodology')}
              readOnly={readOnly}
              error={at('methodology')}
              rows={3}
            />
          </Section>

          <Section title="Competências" empty={!c.competencies.length} readOnly={readOnly}>
            {readOnly ? (
              <ul className="plan-list">
                {c.competencies.map((r, i) => (
                  <li key={i}>
                    {r.code && <strong>{r.code} </strong>}
                    {r.description}
                  </li>
                ))}
              </ul>
            ) : (
              <div className="plan-repeat">
                {c.competencies.map((r, i) => (
                  <div key={i} className="plan-items__row">
                    <div className="plan-item__grid plan-item__grid--ref">
                      <Field
                        label={`Competência ${i + 1}: descrição`}
                        control="textarea"
                        rows={2}
                        maxLength={LIMITS.item}
                        value={r.description}
                        error={at(`competencies[${i}].description`)}
                        onChange={(e) => set('competencies')(c.competencies.map((x, j) => (j === i ? { ...x, description: e.target.value } : x)))}
                      />
                      <Field
                        label="Código"
                        maxLength={40}
                        value={r.code}
                        error={at(`competencies[${i}].code`)}
                        onChange={(e) => set('competencies')(c.competencies.map((x, j) => (j === i ? { ...x, code: e.target.value } : x)))}
                      />
                    </div>
                    <Button
                      variant="ghost"
                      icon="close"
                      iconOnly
                      aria-label={`Remover competência ${i + 1}`}
                      onClick={() => set('competencies')(c.competencies.filter((_, j) => j !== i))}
                    />
                  </div>
                ))}
                <Button size="sm" variant="ghost" icon="plus" onClick={() => set('competencies')([...c.competencies, { code: '', description: '' }])}>
                  Adicionar competência
                </Button>
              </div>
            )}
          </Section>
        </>
      )}
      {tab === 'roteiro' && (
        <>
          <Section
            title="Etapas"
            empty={!c.stages.length}
            readOnly={readOnly}
            aside={c.stages.length ? `${stagesTotal} de ${Number(draft.durationMinutes) || 0} min` : null}
          >
            {!readOnly && (
              <div className="plan-duration">
                <NumberField label="Duração da aula (min)" value={draft.durationMinutes} max={LIMITS.minutes} error={durationError} onChange={onDuration} />
              </div>
            )}
            <div className="plan-repeat">
              {c.stages.map((st, i) => {
                const heading = st.name.trim() || `Etapa ${i + 1}`
                const base = `stages[${i}]`
                return (
                  <RepeatItem
                    key={i}
                    heading={heading}
                    meta={readOnly ? `${st.durationMinutes} min` : null}
                    index={i}
                    count={c.stages.length}
                    readOnly={readOnly}
                    error={errorUnder(fields, `content.${base}`)}
                    onMove={(a, b) => set('stages')(move(c.stages, a, b))}
                    onRemove={(a) => set('stages')(c.stages.filter((_, j) => j !== a))}
                  >
                    {!readOnly && (
                      <div className="plan-item__grid">
                        <Field
                          label="Nome da etapa"
                          maxLength={LIMITS.title}
                          value={st.name}
                          error={at(`${base}.name`)}
                          onChange={(e) => setStage(i, { name: e.target.value })}
                        />
                        <NumberField
                          label="Minutos"
                          value={st.durationMinutes}
                          max={LIMITS.minutes}
                          error={at(`${base}.durationMinutes`)}
                          onChange={(v) => setStage(i, { durationMinutes: v })}
                        />
                      </div>
                    )}
                    <StageText
                      label="O que acontece"
                      value={st.description}
                      readOnly={readOnly}
                      error={at(`${base}.description`)}
                      onChange={(v) => setStage(i, { description: v })}
                    />
                    <StageText
                      label="Fala do professor"
                      value={st.teacherScript}
                      readOnly={readOnly}
                      error={at(`${base}.teacherScript`)}
                      onChange={(v) => setStage(i, { teacherScript: v })}
                    />
                    <StageText
                      label="O que os alunos fazem"
                      value={st.studentAction}
                      readOnly={readOnly}
                      error={at(`${base}.studentAction`)}
                      onChange={(v) => setStage(i, { studentAction: v })}
                    />
                    <SkillToggles
                      label="Habilidades trabalhadas"
                      planSkills={c.skills}
                      value={st.skills}
                      readOnly={readOnly}
                      onChange={(v) => setStage(i, { skills: v })}
                    />
                  </RepeatItem>
                )
              })}
              {!readOnly && c.stages.length < LIMITS.stages && (
                <Button size="sm" variant="ghost" icon="plus" onClick={() => set('stages')([...c.stages, emptyStage()])}>
                  Adicionar etapa
                </Button>
              )}
            </div>
          </Section>

          <Section title="Atividades em classe" empty={!c.activities.length} readOnly={readOnly}>
            <div className="plan-repeat">
              {c.activities.map((a, i) => {
                const base = `activities[${i}]`
                return (
                  <RepeatItem
                    key={i}
                    heading={a.title.trim() || `Atividade ${i + 1}`}
                    meta={readOnly && a.durationMinutes ? `${a.durationMinutes} min` : null}
                    index={i}
                    count={c.activities.length}
                    readOnly={readOnly}
                    error={errorUnder(fields, `content.${base}`)}
                    onMove={(x, y) => set('activities')(move(c.activities, x, y))}
                    onRemove={(x) => set('activities')(c.activities.filter((_, j) => j !== x))}
                  >
                    {!readOnly && (
                      <div className="plan-item__grid">
                        <Field
                          label="Título"
                          maxLength={LIMITS.title}
                          value={a.title}
                          error={at(`${base}.title`)}
                          onChange={(e) => setActivity(i, { title: e.target.value })}
                        />
                        <NumberField
                          label="Minutos"
                          value={a.durationMinutes}
                          max={LIMITS.minutes}
                          error={at(`${base}.durationMinutes`)}
                          onChange={(v) => setActivity(i, { durationMinutes: v })}
                        />
                      </div>
                    )}
                    <StageText
                      label="Descrição"
                      value={a.description}
                      readOnly={readOnly}
                      error={at(`${base}.description`)}
                      onChange={(v) => setActivity(i, { description: v })}
                    />
                  </RepeatItem>
                )
              })}
              {!readOnly && c.activities.length < LIMITS.activities && (
                <Button size="sm" variant="ghost" icon="plus" onClick={() => set('activities')([...c.activities, emptyActivity()])}>
                  Adicionar atividade
                </Button>
              )}
            </div>
          </Section>

          <Section title="Tarefa de casa" empty={!c.homework.trim()} readOnly={readOnly}>
            <TextBlock label="Tarefa de casa" hideLabel value={c.homework} onChange={set('homework')} readOnly={readOnly} error={at('homework')} rows={2} />
          </Section>
        </>
      )}
      {tab === 'avaliacao' && (
        <>
          <Section title="Critérios e instrumentos de avaliação" empty={!c.assessment.length} readOnly={readOnly}>
            <ListEditor
              label="Avaliação"
              itemLabel="Critério"
              items={c.assessment}
              onChange={set('assessment')}
              readOnly={readOnly}
              err={(i) => at(`assessment[${i}]`)}
              addLabel="Adicionar critério"
            />
          </Section>
        </>
      )}
      {tab === 'recursos' && (
        <>
          <Section title="Materiais e recursos da aula" empty={!c.resources.length} readOnly={readOnly}>
            <ListEditor
              label="Recursos"
              itemLabel="Recurso"
              items={c.resources}
              onChange={set('resources')}
              readOnly={readOnly}
              err={(i) => at(`resources[${i}]`)}
              addLabel="Adicionar recurso"
            />
          </Section>

          <Section title="Observações" empty={!c.notes.trim()} readOnly={readOnly}>
            <TextBlock label="Observações" hideLabel value={c.notes} onChange={set('notes')} readOnly={readOnly} error={at('notes')} rows={2} />
          </Section>
        </>
      )}
    </>
  )
}

const plural = (n, one, many) => `${n} ${n === 1 ? one : many}`

/** Texto de uma etapa ou atividade: em leitura, rótulo pequeno e o texto. */
function StageText({ label, value, onChange, readOnly, error }) {
  if (readOnly) {
    if (!value.trim()) return null
    return (
      <div>
        <p className="plan-item__label">{label}</p>
        <p className="plan-text">{value}</p>
      </div>
    )
  }
  return <TextBlock label={label} value={value} onChange={onChange} error={error} rows={2} />
}

/**
 * Plano anual (SPEC-004 FR-69; SPEC-005 FR-89): divisão do ano, aulas por
 * semana e, por período, unidades com conteúdos, habilidades e aulas.
 * change(fn) recebe o anual e devolve o novo.
 */
export function AnnualEditor({ annual, change, readOnly, fields = {}, skillErrors = {}, classGroupId, subjectId }) {
  const at = (path) => fields[`annual.${path}`]

  if (!annual) return <PanelState kind="empty" title="O ano ainda não foi dividido" />

  const hasUnits = annual.periods.some((p) => p.units.length)
  const setPeriod = (i, fn) => change((a) => ({ ...a, periods: a.periods.map((p, j) => (j === i ? fn(p) : p)) }))
  const setUnit = (pi, ui, patch) => setPeriod(pi, (p) => ({ ...p, units: p.units.map((u, j) => (j === ui ? { ...u, ...patch } : u)) }))
  const kindLabel = PERIOD_KINDS.find((k) => k.id === annual.periodKind)?.label ?? annual.periodKind

  return (
    <>
      <Section title="Divisão do ano" readOnly={readOnly}>
        {readOnly ? (
          <p className="plan-text">
            {kindLabel}
            {annual.lessonsPerWeek ? ` · ${annual.lessonsPerWeek} aulas por semana` : ''}
          </p>
        ) : (
          <div className="plan-item__grid">
            <Field
              label="Dividir em"
              control="select"
              value={annual.periodKind}
              disabled={hasUnits || annual.periodNumber > 0}
              hint={hasUnits ? 'Para mudar a divisão, tire as unidades dos períodos.' : undefined}
              error={at('periodKind')}
              onChange={(e) => change((a) => ({ ...emptyAnnual(e.target.value, a.lessonsPerWeek) }))}
            >
              {PERIOD_KINDS.map((k) => (
                <option key={k.id} value={k.id}>
                  {k.label}
                </option>
              ))}
            </Field>
            <NumberField
              label="Aulas por semana"
              value={annual.lessonsPerWeek}
              max={LIMITS.lessonsPerWeek}
              error={at('lessonsPerWeek')}
              onChange={(v) => change((a) => ({ ...a, lessonsPerWeek: v }))}
            />
          </div>
        )}
      </Section>

      {annual.periods.map((p, pi) => {
        const pbase = `periods[${pi}]`
        const lessons = p.units.reduce((n, u) => n + (Number(u.lessons) || 0), 0)
        return (
          <Section
            key={pi}
            title={p.name || `Período ${pi + 1}`}
            aside={p.units.length ? `${plural(p.units.length, 'unidade', 'unidades')} · ${plural(lessons, 'aula', 'aulas')}` : null}
          >
            {at(`${pbase}.name`) && <p className="field__error">{at(`${pbase}.name`)}</p>}
            <div className="plan-repeat">
              {p.units.map((u, ui) => {
                const ubase = `${pbase}.units[${ui}]`
                return (
                  <RepeatItem
                    key={ui}
                    heading={u.title.trim() || `Unidade ${ui + 1}`}
                    meta={readOnly ? plural(u.lessons, 'aula', 'aulas') : null}
                    index={ui}
                    count={p.units.length}
                    readOnly={readOnly}
                    error={errorUnder(fields, `annual.${ubase}`)}
                    onMove={(a, b) => setPeriod(pi, (x) => ({ ...x, units: move(x.units, a, b) }))}
                    onRemove={(a) => setPeriod(pi, (x) => ({ ...x, units: x.units.filter((_, j) => j !== a) }))}
                  >
                    {!readOnly && (
                      <div className="plan-item__grid">
                        <Field
                          label="Título da unidade"
                          maxLength={LIMITS.title}
                          value={u.title}
                          error={at(`${ubase}.title`)}
                          onChange={(e) => setUnit(pi, ui, { title: e.target.value })}
                        />
                        <NumberField
                          label="Aulas"
                          value={u.lessons}
                          max={LIMITS.lessonsPerUnit}
                          error={at(`${ubase}.lessons`)}
                          onChange={(v) => setUnit(pi, ui, { lessons: v })}
                        />
                      </div>
                    )}
                    {readOnly && u.contents.length > 0 && <p className="plan-item__label">Conteúdos</p>}
                    <ListEditor
                      label={`Conteúdos de ${u.title || `unidade ${ui + 1}`}`}
                      itemLabel="Conteúdo"
                      items={u.contents}
                      onChange={(v) => setUnit(pi, ui, { contents: v })}
                      readOnly={readOnly}
                      err={(i) => at(`${ubase}.contents[${i}]`)}
                      addLabel="Adicionar conteúdo"
                      max={50}
                    />
                    {(!readOnly || u.skills.length > 0) && <p className="plan-item__label">Habilidades BNCC</p>}
                    <SkillPicker
                      skills={u.skills}
                      onChange={(v) => setUnit(pi, ui, { skills: v })}
                      classGroupId={classGroupId}
                      subjectId={subjectId}
                      readOnly={readOnly}
                      errors={skillErrors}
                      max={30}
                    />
                    <StageText
                      label="Metodologia"
                      value={u.methodology}
                      readOnly={readOnly}
                      error={at(`${ubase}.methodology`)}
                      onChange={(v) => setUnit(pi, ui, { methodology: v })}
                    />
                  </RepeatItem>
                )
              })}
              {!readOnly && p.units.length < LIMITS.units && (
                <Button size="sm" variant="ghost" icon="plus" onClick={() => setPeriod(pi, (x) => ({ ...x, units: [...x.units, emptyUnit()] }))}>
                  Adicionar unidade
                </Button>
              )}
              {readOnly && !p.units.length && <p className="skills__muted">Sem unidades neste período.</p>}
            </div>
            {(!readOnly || p.assessment.length > 0) && <p className="plan-item__label">Avaliação do período</p>}
            <ListEditor
              label={`Avaliação de ${p.name}`}
              itemLabel="Critério"
              items={p.assessment}
              onChange={(v) => setPeriod(pi, (x) => ({ ...x, assessment: v }))}
              readOnly={readOnly}
              err={(i) => at(`${pbase}.assessment[${i}]`)}
              addLabel="Adicionar critério"
            />
          </Section>
        )
      })}
    </>
  )
}
