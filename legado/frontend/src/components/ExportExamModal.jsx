import { useState } from 'react'

import { IconDownload } from './icons/Icons.jsx'
import { Modal, ModalFeedback, Spinner } from './ui.jsx'
import { sheetSummary, sheetSupport } from '../lib/answerSheet.js'
import './ExportExamModal.css'

const LAYOUTS = [
  { id: 'one_column', title: 'Uma coluna' },
  { id: 'two_column', title: 'Duas colunas' },
]

/**
 * Imprimir a prova. A primeira escolha é o que sai: o caderno de cada aluno
 * (folha de respostas com QR, prova e página das discursivas, com o nome
 * impresso) ou uma prova sem identificação para fotocopiar. O caderno é o
 * padrão quando a prova aceita folha e tem turma: é o que corrige sozinho.
 *
 * A ordem das questões (embaralhar por aluno) é da avaliação, não só da
 * impressão: vale também na prova digital. Por isso mudar aqui salva na hora
 * (onShuffleChange) e só faz sentido no caderno, que tem um aluno por cópia.
 */
export default function ExportExamModal({
  assessment,
  classes = [],
  onOpenSheets,
  busy = false,
  onClose,
  onDownloadDocx,
  onDownloadPdf,
  onShuffleChange,
  shuffleBusy = false,
  feedback = null,
  onDismissFeedback,
}) {
  const support = sheetSupport(assessment?.items ?? [])
  const classOptions = classes.filter((c) => (assessment?.class_ids ?? []).includes(c.id))
  const bookletAvailable = support.ok && classOptions.length > 0
  const [mode, setMode] = useState(bookletAvailable ? 'booklet' : 'plain')
  const [classId, setClassId] = useState(classOptions.length === 1 ? classOptions[0].id : '')
  const [layout, setLayout] = useState('one_column')
  const [includePoints, setIncludePoints] = useState(true)
  const [includeSource, setIncludeSource] = useState(false)
  const [includeHeader, setIncludeHeader] = useState(true)
  const booklet = mode === 'booklet' && bookletAvailable
  const shuffled = Boolean(assessment?.shuffle_items)
  const blocked = booklet && !classId

  const options = {
    include_header: includeHeader,
    header_variant: 0,
    layout,
    include_points: includePoints,
    include_source: includeSource,
    include_answer_key: false,
  }
  const pdfOptions = booklet ? { ...options, with_sheets: true, class_id: classId } : options

  const unavailableReason = !support.ok
    ? `O caderno com QR não serve para esta prova: ${support.reason}`
    : 'Vincule uma turma à avaliação e salve para imprimir o caderno de cada aluno.'

  return (
    <Modal
      wide
      title="Imprimir prova"
      onClose={onClose}
      footer={(
        <>
          {!booklet && (
            <button
              className="btn btn--ghost"
              type="button"
              disabled={busy}
              onClick={() => onDownloadDocx(options)}
            >
              Baixar em Word
            </button>
          )}
          <button
            className="btn btn--primary"
            type="button"
            disabled={busy || blocked}
            title={blocked ? 'Escolha a turma.' : undefined}
            onClick={() => onDownloadPdf(pdfOptions)}
          >
            {busy ? <Spinner /> : <IconDownload />} {booklet ? 'Baixar cadernos em PDF' : 'Baixar PDF'}
          </button>
        </>
      )}
    >
      <ModalFeedback feedback={feedback} onDismiss={onDismissFeedback} />
      <div className="xp">
        <fieldset className="xp-section">
          <legend className="xp-heading">O que imprimir</legend>
          <div className="xp-modes">
            <label className={`xp-mode${booklet ? ' is-on' : ''}${bookletAvailable ? '' : ' is-disabled'}`}>
              <input
                type="radio"
                name="xp-mode"
                checked={booklet}
                disabled={!bookletAvailable}
                onChange={() => setMode('booklet')}
              />
              <span className="xp-mode__text">
                <span className="xp-mode__title">
                  Caderno de cada aluno <span className="xp-mode__badge">Correção automática</span>
                </span>
                <span className="xp-mode__desc">
                  {bookletAvailable
                    ? `Folha de respostas com QR, a prova e a página das discursivas, com o nome do aluno. ${sheetSummary(support)}.`
                    : unavailableReason}
                </span>
              </span>
            </label>
            <label className={`xp-mode${!booklet ? ' is-on' : ''}`}>
              <input type="radio" name="xp-mode" checked={!booklet} onChange={() => setMode('plain')} />
              <span className="xp-mode__text">
                <span className="xp-mode__title">Prova sem identificação</span>
                <span className="xp-mode__desc">
                  Uma cópia para fotocopiar, em PDF ou Word. Sem folha de respostas, a correção não é automática.
                </span>
              </span>
            </label>
          </div>

          {booklet && classOptions.length > 1 && (
            <label className="xp-field">
              <span className="xp-field__label">Turma</span>
              <select className="module-select xp-select" value={classId} onChange={(e) => setClassId(e.target.value)}>
                <option value="">Escolha a turma…</option>
                {classOptions.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
              </select>
            </label>
          )}
          {booklet && (
            <p className="xp-hint">
              Os cadernos saem em ordem alfabética. Depois da prova, em Correções, abra a avaliação e envie as fotos
              das páginas com QR.
              {onOpenSheets && (
                <>
                  {' '}
                  <button type="button" className="xp-link" onClick={onOpenSheets}>Baixar só as folhas de resposta</button>
                </>
              )}
            </p>
          )}
        </fieldset>

        <section className="xp-section" aria-labelledby="xp-order-title">
          <h3 className="xp-heading" id="xp-order-title">Ordem das questões</h3>
          <label className={`xp-switch${!booklet ? ' is-disabled' : ''}`}>
            <input
              type="checkbox"
              role="switch"
              checked={booklet && shuffled}
              disabled={!booklet || shuffleBusy || !onShuffleChange}
              onChange={(e) => onShuffleChange?.(e.target.checked)}
            />
            <span className="xp-switch__track" aria-hidden="true" />
            <span className="xp-switch__text">
              <span className="xp-switch__title">
                Embaralhar por aluno {shuffleBusy && <Spinner label="Salvando" />}
              </span>
              <span className="xp-switch__desc">
                {!booklet
                  ? 'Só no caderno de cada aluno: a prova sem identificação sai na ordem da avaliação.'
                  : shuffled
                    ? 'Cada aluno recebe as mesmas questões em outra ordem, com a folha de respostas na ordem dele. Vale também na prova digital.'
                    : 'Todos recebem as questões na ordem da avaliação.'}
              </span>
            </span>
          </label>
        </section>

        <section className="xp-section" aria-labelledby="xp-format-title">
          <h3 className="xp-heading" id="xp-format-title">Formato</h3>
          <div className="xp-seg" role="radiogroup" aria-label="Colunas da prova">
            {LAYOUTS.map((item) => (
              <button
                key={item.id}
                type="button"
                role="radio"
                aria-checked={layout === item.id}
                className={`xp-seg__opt${layout === item.id ? ' is-on' : ''}`}
                onClick={() => setLayout(item.id)}
              >
                {item.title}
              </button>
            ))}
          </div>
          <div className="xp-checks">
            <label className="xp-check">
              <input type="checkbox" checked={includeHeader} onChange={(e) => setIncludeHeader(e.target.checked)} />
              {booklet ? 'Cabeçalho com escola, aluno, turma e data' : 'Cabeçalho para nome, turma e data'}
            </label>
            <label className="xp-check">
              <input type="checkbox" checked={includePoints} onChange={(e) => setIncludePoints(e.target.checked)} />
              Pontos de cada questão
            </label>
            <label className="xp-check">
              <input type="checkbox" checked={includeSource} onChange={(e) => setIncludeSource(e.target.checked)} />
              Habilidade BNCC de cada questão
            </label>
          </div>
        </section>
      </div>
    </Modal>
  )
}
