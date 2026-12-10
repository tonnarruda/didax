import { useEffect, useRef, useState } from 'react'

import { searchBNCCSkills } from '../api/lessonPlans.js'

import AICost from './AICost.jsx'
import GenerateExamForm, { canSubmitGenerate } from './GenerateExamForm.jsx'
import { IconClose, IconSparkles } from './icons/Icons.jsx'
import Tuco from './Tuco.jsx'
import { Banner, Spinner } from './ui.jsx'
import { useAIBlocked } from '../hooks/useAICredits.jsx'
import './WizardModal.css'
import './GenerateAssessmentWizard.css'

/**
 * Gerar avaliação com IA, na moldura do assistente de criação do plano
 * (WizardModal: cabeçalho, etapas, quadro do Tuco, rodapé com o custo colado
 * ao botão). São duas etapas, não três: a avaliação não tem o "Alinhamento com
 * o Tuco" do plano (o backend não pergunta antes de gerar), e uma etapa vazia
 * só atrasaria o professor.
 *
 * Os campos continuam sendo os do GenerateExamForm (o Banco de Questões usa o
 * mesmo formulário); o visual dele aqui dentro vem de GenerateAssessmentWizard.css.
 */

/**
 * O mesmo assistente gera uma prova (Avaliações) ou questões soltas para o
 * Banco de Questões: muda o texto, o custo e os campos de turma e rubrica,
 * que só servem à prova.
 */
const COPY = {
  prova: {
    formId: 'generate-assessment',
    title: 'Nova avaliação com IA',
    steps: ['Briefing da prova', 'Geração da prova'],
    hello: 'Me conte a disciplina, a série e o assunto, ou escolha os planos de aula que a prova deve cobrir. Eu monto a prova com gabarito e habilidades da BNCC, e você revisa tudo antes de publicar.',
    noBNCC: 'A prova sai sem código BNCC; o resto funciona igual.',
    feature: 'prova',
    submit: 'Gerar prova',
    generating: 'Gerando sua prova…',
    saving: 'Conferindo o gabarito e salvando a prova',
    withClasses: true,
  },
  questoes: {
    formId: 'generate-questions',
    title: 'Gerar questões com IA',
    steps: ['Briefing das questões', 'Geração das questões'],
    hello: 'Me conte a disciplina, a série e o assunto. Eu escrevo as questões com gabarito e habilidades da BNCC, e elas vão para o seu banco, prontas para usar nas avaliações.',
    noBNCC: 'As questões saem sem código BNCC; o resto funciona igual.',
    feature: 'questoes',
    submit: 'Gerar questões',
    generating: 'Gerando suas questões…',
    saving: 'Conferindo o gabarito e salvando no banco',
    withClasses: false,
  },
}

export default function GenerateAssessmentWizard({
  variant = 'prova',
  form,
  setForm,
  classes,
  classesLoading,
  busy,
  progress,
  feedback,
  onDismissFeedback,
  onClose,
  onSubmit,
}) {
  const aiBlocked = useAIBlocked()
  const copy = COPY[variant]
  const STEPS = copy.steps.map((label, i) => ({ id: i === 0 ? 'briefing' : 'generate', label }))
  const step = busy ? 1 : 0
  const dialogRef = useRef(null)
  const formId = copy.formId
  const noBNCC = useNoBNCC(form.subject, form.grade)

  // Escape fecha, menos durante a geração (não há como cancelar a IA no meio).
  useEffect(() => {
    const onKey = (e) => {
      if (e.key === 'Escape' && !busy) onClose()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [busy, onClose])

  // Foco no primeiro campo ao abrir (só no desktop: no celular o teclado
  // cobriria o quadro do Tuco antes de o professor ler).
  useEffect(() => {
    if (!window.matchMedia?.('(min-width: 640px)').matches) return
    dialogRef.current?.querySelector('select, input')?.focus()
  }, [])

  return (
    <div className="wz-overlay" onMouseDown={(e) => e.target === e.currentTarget && !busy && onClose()}>
      <div ref={dialogRef} className="ac ag" role="dialog" aria-modal="true" aria-labelledby="ag-title">
        <header className="ac__head">
          <div className="ac__heading">
            <h2 className="ac__title" id="ag-title">{copy.title}</h2>
            <p className="ac__step-mobile">
              Etapa {step + 1} de {STEPS.length} · {STEPS[step].label}
            </p>
          </div>
          <button type="button" className="ac__close" onClick={onClose} disabled={busy} aria-label="Fechar">
            <IconClose />
          </button>
        </header>

        <nav className="ac-stepper" aria-label="Etapas da criação">
          {STEPS.map((s, i) => {
            const on = i === step
            const done = i < step
            return (
              <div
                key={s.id}
                aria-current={on ? 'step' : undefined}
                className={`ac-stepper__item${on ? ' ac-stepper__item--on' : ''}${done ? ' ac-stepper__item--done' : ''}`}
              >
                {i > 0 && (
                  <span className="ac-stepper__sep" aria-hidden="true">
                    <span className="ac-stepper__line" />
                    <span className="ac-stepper__line" />
                  </span>
                )}
                <span className="ac-stepper__dot" aria-hidden="true">{done ? '✓' : i + 1}</span>
                <span className="ac-stepper__label">{s.label}</span>
              </div>
            )
          })}
        </nav>

        <div className="ac__body">
          {/* Erro da IA não some sozinho: é a única explicação de por que nada foi criado. */}
          {feedback && (
            <Banner tone={feedback.tone} onClose={onDismissFeedback} autoCloseMs={0}>
              {feedback.text}
            </Banner>
          )}

          {busy && <GeneratingStep progress={progress} total={form.count} copy={copy} />}

          {/* Escondido, não desmontado: um erro devolve o briefing como estava. */}
          <div className="ac-brief" hidden={busy}>
            <div className="ac-hello">
              <Tuco className="ac-hello__img" />
              <div className="ac-hello__text">
                <p className="ac-hello__name">Tuco</p>
                <p className="ac-hello__msg">{copy.hello}</p>
              </div>
            </div>
            {noBNCC && (
              <p className="ag-note" role="status">
                A BNCC não tem habilidades de {form.subject} para o {form.grade}. {copy.noBNCC}
              </p>
            )}
            <GenerateExamForm
              id={formId}
              form={form}
              setForm={setForm}
              classes={classes}
              classesLoading={classesLoading}
              showClasses={copy.withClasses}
              showRubric={copy.withClasses}
              showPlans={copy.withClasses}
              onSubmit={onSubmit}
            />
          </div>
        </div>

        {!busy && (
          <footer className="ac__foot">
            <button type="button" className="btn btn--secondary" onClick={onClose}>
              Cancelar
            </button>
            <AICost feature={copy.feature} quantity={form.count} className="ai-cost--push" />
            <button
              type="submit"
              form={formId}
              className="btn btn--primary"
              disabled={aiBlocked || !canSubmitGenerate(form)}
            >
              {copy.submit}
              <IconSparkles />
            </button>
          </footer>
        )}
      </div>
    </div>
  )
}

/**
 * A BNCC tem habilidade para a disciplina e a série? Toda questão gerada sai
 * com código da lista oficial; sem lista, a prova sai sem código e o professor
 * precisa saber disso antes de gerar. Erro de rede não vira aviso.
 */
function useNoBNCC(subject, grade) {
  const [empty, setEmpty] = useState(null)
  useEffect(() => {
    setEmpty(null)
    if (!subject || !grade) return undefined
    const ctrl = new AbortController()
    searchBNCCSkills('', { subject, grade, limit: 1, signal: ctrl.signal })
      .then((res) => setEmpty((res?.items ?? []).length === 0 ? `${subject}|${grade}` : null))
      .catch(() => {})
    return () => ctrl.abort()
  }, [subject, grade])
  return empty === `${subject}|${grade}`
}

/**
 * Etapa 2, no lugar do GenerateStep do plano. As linhas seguem o progresso
 * real que o stream manda (questão N de total), não um relógio.
 */
function GeneratingStep({ progress, total, copy }) {
  const all = progress?.total || total || 0
  const done = Math.min(progress?.done ?? 0, all)
  const writing = Boolean(progress) && all > 0 && done < all
  const finishing = Boolean(progress) && all > 0 && done >= all
  // Antes do primeiro aviso do stream a barra já mostra que começou.
  const pct = progress && all ? Math.max(4, Math.min(96, Math.round((done / all) * 100))) : 4
  const rows = [
    { label: 'Preparando o pedido para a IA', state: progress ? 'done' : 'active' },
    {
      label: all ? `Escrevendo as questões (${done} de ${all})` : 'Escrevendo as questões',
      state: finishing ? 'done' : writing ? 'active' : 'pending',
    },
    { label: copy.saving, state: finishing ? 'active' : 'pending' },
  ]
  return (
    <div className="ac-gen" role="status" aria-live="polite">
      <div className="ac-gen__main">
        <h3 className="ac-gen__title">{copy.generating}</h3>
        <p className="ac-gen__sub">O Tuco está escrevendo cada questão com o gabarito e a habilidade da BNCC.</p>
        <ul className="ac-gen__list">
          {rows.map((row) => (
            <li key={row.label} className={`ac-gen__item ac-gen__item--${row.state}`}>
              <span className="ac-gen__icon" aria-hidden="true">
                {row.state === 'done' && '✓'}
                {row.state === 'active' && <Spinner />}
                {row.state === 'pending' && '⏳'}
              </span>
              {row.label}
            </li>
          ))}
        </ul>
        <div
          className="ac-gen__bar"
          role="progressbar"
          aria-label="Progresso da geração"
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={pct}
        >
          <div className="ac-gen__bar-fill" style={{ width: `${pct}%` }} />
        </div>
        <p className="ac-gen__pct">{pct}% concluído</p>
        {progress?.retried && (
          <p className="ac-gen__sub">A IA está refazendo as questões para seguir exatamente o formato pedido.</p>
        )}
      </div>
      <aside className="ac-gen__tip">
        <Tuco className="ac-gen__mascot" />
        <div className="ac-gen__bubble">
          A lista acompanha a IA em tempo real: cada questão conta assim que fica pronta.
        </div>
        <p className="ac-gen__eta">Isso costuma levar menos de 1 minuto.</p>
      </aside>
    </div>
  )
}
