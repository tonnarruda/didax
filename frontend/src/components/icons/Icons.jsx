/**
 * Biblioteca de ícones do Didax.
 * Traço de 1.75px, grid 24x24, cantos arredondados — mesma taxonomia do mockup.
 */

const base = {
  width: 24,
  height: 24,
  viewBox: '0 0 24 24',
  fill: 'none',
  stroke: 'currentColor',
  strokeWidth: 1.75,
  strokeLinecap: 'round',
  strokeLinejoin: 'round',
}

// `solid` é do menu lateral (item ativo); só o IconHome tem versão cheia, os
// demais ignoram a prop em vez de jogá-la no <svg>.
// eslint-disable-next-line no-unused-vars
const Svg = ({ children, solid, ...rest }) => (
  <svg {...base} {...rest}>
    {children}
  </svg>
)

/* ---------------------------------------------------------------- Menu ---- */

export const IconHome = ({ solid = false, ...p }) =>
  solid ? (
    <svg {...base} fill="currentColor" stroke="none" {...p}>
      <path d="M11.36 2.6a1 1 0 0 1 1.28 0l7.5 6.2a1 1 0 0 1 .36.77v10.18a1.25 1.25 0 0 1-1.25 1.25h-4.5v-5.4a1 1 0 0 0-1-1h-2.5a1 1 0 0 0-1 1V21h-4.5A1.25 1.25 0 0 1 4.5 19.75V9.57a1 1 0 0 1 .36-.77Z" />
    </svg>
  ) : (
    <Svg {...p}>
      <path d="M4.5 9.6 12 3.4l7.5 6.2v10.15a1 1 0 0 1-1 1h-4.2V14.6H9.7v6.15H5.5a1 1 0 0 1-1-1Z" />
    </Svg>
  )

export const IconAiDidax = (p) => (
  <Svg {...p}>
    <path d="M9.6 4.6h4.8a5 5 0 0 1 5 5v4.8a5 5 0 0 1-5 5H9.6a5 5 0 0 1-5-5V9.6a5 5 0 0 1 5-5Z" />
    <circle cx="12" cy="12" r="2.4" />
    <path d="M12 4.6V2.6M12 21.4v2M4.6 12h-2M21.4 12h2M6.9 6.9 5.4 5.4M17.1 17.1l1.5 1.5M17.1 6.9l1.5-1.5M6.9 17.1 5.4 18.6" />
  </Svg>
)

export const IconClasses = (p) => (
  <Svg {...p}>
    <path d="M14.6 20.4v-1.6a4 4 0 0 0-4-4H7a4 4 0 0 0-4 4v1.6" />
    <circle cx="8.8" cy="7.6" r="3.4" />
    <path d="M17.4 20.4v-1.4a4 4 0 0 0-2.6-3.7M15.4 4.6a3.4 3.4 0 0 1 0 6" />
  </Svg>
)

// Aluno: capelo (cadastro de alunos, SPEC-025).
export const IconStudents = (p) => (
  <Svg {...p}>
    <path d="M2.8 9.2L12 4.8l9.2 4.4L12 13.6z" />
    <path d="M6.6 11.2v4.4c0 1.4 2.4 2.8 5.4 2.8s5.4-1.4 5.4-2.8v-4.4M21.2 9.2v5" />
  </Svg>
)

// Professor: pessoa diante do quadro (convites de professor, SPEC-025).
export const IconTeachers = (p) => (
  <Svg {...p}>
    <path d="M9.6 4.4h10.6v9.4h-6" />
    <circle cx="7" cy="9.2" r="2.6" />
    <path d="M2.8 20v-1.6a4 4 0 0 1 4-4h2.6l3.6-3" />
  </Svg>
)

export const IconCorrections = (p) => (
  <Svg {...p}>
    <circle cx="12" cy="12" r="8.6" />
    <path d="M8.4 12.2l2.4 2.4 4.8-5" />
  </Svg>
)

export const IconReports = (p) => (
  <Svg {...p}>
    <path d="M4.4 20.2V4.6a1.4 1.4 0 0 1 1.4-1.4h12.4a1.4 1.4 0 0 1 1.4 1.4v15.6" />
    <path d="M8.4 16.4V11M12 16.4V7.8M15.6 16.4v-3.2" />
    <path d="M3.4 20.4h17.2" />
  </Svg>
)

export const IconLibrary = (p) => (
  <Svg {...p}>
    <path d="M2.8 5.4a26 26 0 0 1 8 1.6v11.6a26 26 0 0 0-8-1.6Z" />
    <path d="M21.2 5.4a26 26 0 0 0-8 1.6v11.6a26 26 0 0 1 8-1.6Z" />
    <path d="M11.9 7v11.6" />
  </Svg>
)

export const IconCalendar = (p) => (
  <Svg {...p}>
    <rect x="3.6" y="5.2" width="16.8" height="15.2" rx="2.8" />
    <path d="M3.6 10h16.8M8.4 3.4v3.4M15.6 3.4v3.4" />
    <path d="M7.6 13.6h2M7.6 16.8h2" />
  </Svg>
)

export const IconSettings = (p) => (
  <Svg {...p}>
    <circle cx="12" cy="12" r="3.1" />
    <path d="M19.2 14.6a1.5 1.5 0 0 0 .3 1.65l.06.06a1.8 1.8 0 1 1-2.55 2.55l-.06-.06a1.5 1.5 0 0 0-1.65-.3 1.5 1.5 0 0 0-.9 1.37v.17a1.8 1.8 0 0 1-3.6 0v-.09a1.5 1.5 0 0 0-.98-1.37 1.5 1.5 0 0 0-1.65.3l-.06.06a1.8 1.8 0 1 1-2.55-2.55l.06-.06a1.5 1.5 0 0 0 .3-1.65 1.5 1.5 0 0 0-1.37-.9H4.3a1.8 1.8 0 0 1 0-3.6h.09a1.5 1.5 0 0 0 1.37-.98 1.5 1.5 0 0 0-.3-1.65l-.06-.06A1.8 1.8 0 1 1 7.95 4.4l.06.06a1.5 1.5 0 0 0 1.65.3h.07a1.5 1.5 0 0 0 .9-1.37V3.2a1.8 1.8 0 0 1 3.6 0v.09a1.5 1.5 0 0 0 .9 1.37 1.5 1.5 0 0 0 1.65-.3l.06-.06a1.8 1.8 0 1 1 2.55 2.55l-.06.06a1.5 1.5 0 0 0-.3 1.65v.07a1.5 1.5 0 0 0 1.37.9h.17a1.8 1.8 0 0 1 0 3.6h-.09a1.5 1.5 0 0 0-1.37.9Z" />
  </Svg>
)

/* ------------------------------------------------------- Ações rápidas ---- */

/** Documento + faíscas de IA — "Criar plano de aula com IA" */
export const IconPlanAi = (p) => (
  <Svg {...p}>
    <path d="M13.6 2.9H7.2A2.2 2.2 0 0 0 5 5.1v13.8a2.2 2.2 0 0 0 2.2 2.2h9.6a2.2 2.2 0 0 0 2.2-2.2v-6.4" />
    <path d="M8.6 8.4h5.2M8.6 11.8h4M8.6 15.2h3.2" />
    <path d="M17.4 2.2l.7 1.9 1.9.7-1.9.7-.7 1.9-.7-1.9-1.9-.7 1.9-.7Z" />
    <path d="M16.1 15.4l.45 1.15 1.15.45-1.15.45-.45 1.15-.45-1.15-1.15-.45 1.15-.45Z" />
  </Svg>
)

/** Checklist + faísca — "Gerar avaliação personalizada" */
export const IconAssessmentAi = (p) => (
  <Svg {...p}>
    <path d="M14 2.9H7.2A2.2 2.2 0 0 0 5 5.1v13.8a2.2 2.2 0 0 0 2.2 2.2h9.6a2.2 2.2 0 0 0 2.2-2.2v-6" />
    <path d="M8.2 8.3l1.1 1.1 1.9-1.9M8.2 12.1l1.1 1.1 1.9-1.9M8.2 15.9l1.1 1.1 1.9-1.9" />
    <path d="M13.1 8.6h2.6M13.1 12.4h2.2" />
    <path d="M17.6 2.2l.7 1.9 1.9.7-1.9.7-.7 1.9-.7-1.9-1.9-.7 1.9-.7Z" />
    <path d="M15.6 15.6l.45 1.15 1.15.45-1.15.45-.45 1.15-.45-1.15-1.15-.45 1.15-.45Z" />
  </Svg>
)

/** Tela de apresentação com "G" — "Criar slides inteligentes" */
export const IconSlidesAi = (p) => (
  <Svg {...p}>
    <rect x="3.2" y="4" width="17.6" height="12.4" rx="2" />
    <path d="M12 16.4v3.4M8.6 20.6h6.8" />
    <path d="M14.3 9.1a2.9 2.9 0 1 0 .5 2.6h-2.3" />
  </Svg>
)

/** Cérebro — "Explorar conteúdos" */
export const IconBrain = (p) => (
  <Svg {...p}>
    <path d="M12 4.4a2.6 2.6 0 0 0-2.6 2.6 2.4 2.4 0 0 0-2.6 2.4 2.5 2.5 0 0 0-1.4 4.4 2.6 2.6 0 0 0 1.5 3.9A2.5 2.5 0 0 0 12 19.4Z" />
    <path d="M12 4.4A2.6 2.6 0 0 1 14.6 7a2.4 2.4 0 0 1 2.6 2.4 2.5 2.5 0 0 1 1.4 4.4 2.6 2.6 0 0 1-1.5 3.9A2.5 2.5 0 0 1 12 19.4Z" />
    <path d="M12 4.4v15M9.2 9.6h1.6M13.2 9.6h1.6M9.2 14.2h1.6M13.2 14.2h1.6" />
  </Svg>
)

/* ------------------------------------------------- Tipos de conteúdo ---- */
/* Um ícone por tipo; o mesmo desenho aparece na ação rápida, nos Recentes
   e na Biblioteca, para o professor reconhecer o tipo sem ler o rótulo. */

/** Caderno com espiral — plano de aula. */
export const IconTypePlan = (p) => (
  <Svg {...p}>
    <rect x="5" y="3" width="14.4" height="18" rx="2.4" />
    <path d="M8.8 3v18" />
    <path d="M3.4 7.4h3M3.4 12h3M3.4 16.6h3" />
    <path d="M12 8h4.4M12 11.6h4.4M12 15.2h2.6" />
  </Svg>
)

/** Prancheta com checks — avaliação. */
export const IconTypeAssessment = (p) => (
  <Svg {...p}>
    <path d="M8.6 4.4H7a2.4 2.4 0 0 0-2.4 2.4v11.8A2.4 2.4 0 0 0 7 21h10a2.4 2.4 0 0 0 2.4-2.4V6.8A2.4 2.4 0 0 0 17 4.4h-1.6" />
    <rect x="8.6" y="2.8" width="6.8" height="3.2" rx="1.1" />
    <path d="M8.2 11l1.2 1.2 2.1-2.1M8.2 16l1.2 1.2 2.1-2.1" />
    <path d="M13.6 11.2h2.4M13.6 16.2h2.4" />
  </Svg>
)

/** Quadro de apresentação — material (slides, folha de atividades). */
export const IconTypeMaterial = (p) => (
  <Svg {...p}>
    <rect x="3" y="3.8" width="18" height="12.6" rx="2" />
    <path d="M12 16.4v3.8M8.4 20.6h7.2" />
    <path d="M8 12.8v-2M12 12.8V7.6M16 12.8V9.6" />
  </Svg>
)

/** Balão com interrogação — questão do banco. */
export const IconTypeQuestion = (p) => (
  <Svg {...p}>
    <path d="M6 3.8h12a2.4 2.4 0 0 1 2.4 2.4v8.6a2.4 2.4 0 0 1-2.4 2.4h-5.4L8 21v-3.8H6a2.4 2.4 0 0 1-2.4-2.4V6.2A2.4 2.4 0 0 1 6 3.8Z" />
    <path d="M10.1 8.7a1.95 1.95 0 1 1 2.7 1.8c-.5.25-.8.7-.8 1.3" />
    <path d="M12 14.4h.01" />
  </Svg>
)

/* Nomes usados pelo menu lateral e pelas listas: apontam para o mesmo desenho
   do tipo, para o menu não mostrar um ícone e a Home outro. */
export const IconLessonPlan = IconTypePlan
export const IconAssessment = IconTypeAssessment
export const IconQuestionBank = IconTypeQuestion
export const IconMaterials = IconTypeMaterial

/* ------------------------------------------------ Conteúdos recentes ---- */

export const IconDocRecent = (p) => (
  <Svg {...p}>
    <path d="M13.4 3.2H7.4A2.2 2.2 0 0 0 5.2 5.4v13.2a2.2 2.2 0 0 0 2.2 2.2h9.2a2.2 2.2 0 0 0 2.2-2.2V8.6Z" />
    <path d="M13.4 3.2v5.4h5.4" />
    <path d="M8.6 12.6h5M8.6 15.8h3.4" />
  </Svg>
)

export const IconProvaRecent = (p) => (
  <Svg {...p}>
    <rect x="3.4" y="6.6" width="12" height="14" rx="2.2" />
    <path d="M7.4 6.6V5.6a2.2 2.2 0 0 1 2.2-2.2h8.8a2.2 2.2 0 0 1 2.2 2.2v8.8a2.2 2.2 0 0 1-2.2 2.2h-1" />
    <path d="M6.8 11.2h5M6.8 14.6h3.4" />
  </Svg>
)

export const IconSlidesRecent = (p) => (
  <Svg {...p}>
    <path d="M13.4 3.2H7.4A2.2 2.2 0 0 0 5.2 5.4v13.2a2.2 2.2 0 0 0 2.2 2.2h9.2a2.2 2.2 0 0 0 2.2-2.2v-7" />
    <path d="M8.4 9.2l.9.9 1.6-1.6M8.4 13l.9.9 1.6-1.6M8.4 16.8l.9.9 1.6-1.6" />
    <path d="M12.8 9.4h2M12.8 13.2h1.8" />
    <path d="M17.4 2.6l.55 1.5 1.5.55-1.5.55-.55 1.5-.55-1.5-1.5-.55 1.5-.55Z" />
  </Svg>
)

/* ---------------------------------------------------------------- UI ---- */

export const IconSearch = (p) => (
  <Svg strokeWidth={2} {...p}>
    <circle cx="11" cy="11" r="6.6" />
    <path d="M20 20l-4.3-4.3" />
  </Svg>
)

export const IconBell = (p) => (
  <Svg strokeWidth={1.9} {...p}>
    <path d="M18.2 15.4c-.9-1-1.3-2.1-1.3-3.4V10a4.9 4.9 0 0 0-9.8 0v2c0 1.3-.4 2.4-1.3 3.4a.6.6 0 0 0 .43 1h11.54a.6.6 0 0 0 .43-1Z" />
    <path d="M10.1 19.4a2.1 2.1 0 0 0 3.8 0" />
  </Svg>
)

export const IconChevronRight = (p) => (
  <Svg strokeWidth={2} {...p}>
    <path d="M9.4 5.6 15.8 12l-6.4 6.4" />
  </Svg>
)

export const IconChevronDown = (p) => (
  <Svg strokeWidth={2} {...p}>
    <path d="M5.6 9.4 12 15.8l6.4-6.4" />
  </Svg>
)

export const IconCalendarEvent = (p) => (
  <Svg strokeWidth={1.6} {...p}>
    <rect x="3.8" y="5.4" width="16.4" height="14.8" rx="2.6" />
    <path d="M3.8 9.8h16.4M8.4 3.6v3.4M15.6 3.6v3.4" />
    <path d="M7.6 13.2h2.2M7.6 16.4h2.2" />
  </Svg>
)

/* ------------------------------------------------- ícones do módulo Planos --- */

export const IconClose = (p) => (
  <Svg strokeWidth={2} {...p}>
    <path d="M18 6 6 18M6 6l12 12" />
  </Svg>
)

export const IconPlus = (p) => (
  <Svg strokeWidth={2} {...p}>
    <path d="M12 5v14M5 12h14" />
  </Svg>
)

export const IconChevronLeft = (p) => (
  <Svg strokeWidth={2} {...p}>
    <path d="M14.6 5.6 8.2 12l6.4 6.4" />
  </Svg>
)

export const IconArrowRight = (p) => (
  <Svg strokeWidth={2} {...p}>
    <path d="M4.5 12h15M13.5 6l6 6-6 6" />
  </Svg>
)

/** Play — apresentar material em tela cheia. */
export const IconPresent = (p) => (
  <Svg {...p}>
    <path d="M7.6 5.2v13.6a1.1 1.1 0 0 0 1.68.93l10.6-6.8a1.1 1.1 0 0 0 0-1.86L9.28 4.27A1.1 1.1 0 0 0 7.6 5.2Z" />
  </Svg>
)

/** Olho — mostrar senha. */
export const IconEye = (p) => (
  <Svg {...p}>
    <path d="M2.6 12s3.4-6.4 9.4-6.4 9.4 6.4 9.4 6.4-3.4 6.4-9.4 6.4S2.6 12 2.6 12Z" />
    <circle cx="12" cy="12" r="2.8" />
  </Svg>
)

/** Olho riscado — ocultar senha. */
export const IconEyeOff = (p) => (
  <Svg {...p}>
    <path d="M10.2 5.8A9.6 9.6 0 0 1 12 5.6c6 0 9.4 6.4 9.4 6.4a16 16 0 0 1-2.4 3.2M6.5 7.6A15.6 15.6 0 0 0 2.6 12s3.4 6.4 9.4 6.4a9 9 0 0 0 4.4-1.1" />
    <path d="M10 10a2.8 2.8 0 0 0 4 4" />
    <path d="M3.4 3.4l17.2 17.2" />
  </Svg>
)

/** Alerta — mensagem de erro. */
export const IconAlert = (p) => (
  <Svg {...p}>
    <circle cx="12" cy="12" r="8.6" />
    <path d="M12 7.8v4.8M12 16h.01" />
  </Svg>
)

/** Faíscas — marca as ações de IA. */
export const IconSparkles = (p) => (
  <Svg {...p}>
    <path d="M11 3.5l1.5 4 4 1.5-4 1.5-1.5 4-1.5-4-4-1.5 4-1.5Z" />
    <path d="M18 14l.8 2.2 2.2.8-2.2.8-.8 2.2-.8-2.2-2.2-.8 2.2-.8Z" />
  </Svg>
)

export const IconClock = (p) => (
  <Svg strokeWidth={1.6} {...p}>
    <circle cx="12" cy="12" r="8.6" />
    <path d="M12 7.4V12l3.4 2" />
  </Svg>
)

export const IconHistory = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <path d="M3.6 12a8.4 8.4 0 1 0 2.5-6" />
    <path d="M3.4 4.4v4.2h4.2" />
    <path d="M12 8v4.2l3 1.8" />
  </Svg>
)

export const IconShare = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <circle cx="17.5" cy="6" r="2.6" />
    <circle cx="6.5" cy="12" r="2.6" />
    <circle cx="17.5" cy="18" r="2.6" />
    <path d="M15.2 7.3 8.8 10.7M8.8 13.3l6.4 3.4" />
  </Svg>
)

export const IconPrinter = (p) => (
  <Svg {...p}>
    <path d="M7 8.5V4h10v4.5" />
    <rect x="3.5" y="8.5" width="17" height="8" rx="2" />
    <path d="M7 14h10v6H7z" />
    <path d="M16.8 11.4h.01" />
  </Svg>
)

export const IconDownload = (p) => (
  <Svg strokeWidth={1.8} {...p}>
    <path d="M12 3.5v11M7.6 10.4l4.4 4.4 4.4-4.4" />
    <path d="M4.4 18.6h15.2" />
  </Svg>
)

export const IconStar = ({ filled = false, ...p }) =>
  filled ? (
    <svg {...base} fill="currentColor" stroke="none" {...p}>
      <path d="M12 3.2l2.6 5.5 6 .8-4.4 4.2 1.1 6-5.3-2.9-5.3 2.9 1.1-6L3.4 9.5l6-.8Z" />
    </svg>
  ) : (
    <Svg strokeWidth={1.7} {...p}>
      <path d="M12 3.2l2.6 5.5 6 .8-4.4 4.2 1.1 6-5.3-2.9-5.3 2.9 1.1-6L3.4 9.5l6-.8Z" />
    </Svg>
  )

export const IconTarget = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <circle cx="12" cy="12" r="8.4" />
    <circle cx="12" cy="12" r="4.6" />
    <circle cx="12" cy="12" r="1.2" fill="currentColor" stroke="none" />
  </Svg>
)

export const IconClipboardCheck = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <rect x="4.6" y="4.4" width="14.8" height="16" rx="2.6" />
    <path d="M9 4.4V3.2h6v1.2" />
    <path d="M8.8 12.4l2.2 2.2 4.2-4.4" />
  </Svg>
)

export const IconBox = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <path d="M12 3.2l8 4v9.6l-8 4-8-4V7.2Z" />
    <path d="M4 7.2l8 4 8-4M12 11.2v9.6" />
  </Svg>
)

export const IconFilter = (p) => (
  <Svg strokeWidth={1.8} {...p}>
    <path d="M3.6 5.6h16.8L14 13v6l-4-2v-4Z" />
  </Svg>
)

export const IconMessage = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <path d="M20.4 12.4a7.9 7.9 0 0 1-8.4 7.9 9 9 0 0 1-2.6-.4l-4.6 1.5 1.5-4.2a8 8 0 0 1-1.1-4 7.9 7.9 0 0 1 7.9-7.9 7.9 7.9 0 0 1 7.3 7.1Z" />
  </Svg>
)

export const IconTrendUp = (p) => (
  <Svg strokeWidth={2} {...p}>
    <path d="M3.6 16.4l5.2-5.2 3.4 3.4 6.6-6.6" />
    <path d="M14.4 8h4.4v4.4" />
  </Svg>
)

export const IconPencil = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <path d="M16.4 3.9a2 2 0 0 1 2.8 2.8L8.2 17.7l-4 1.2 1.2-4Z" />
    <path d="M14.8 5.5l3.7 3.7" />
  </Svg>
)

export const IconViewList = (p) => (
  <Svg strokeWidth={1.8} {...p}>
    <path d="M4.4 6.6h15.2M4.4 12h15.2M4.4 17.4h15.2" />
  </Svg>
)

export const IconTransfer = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <path d="M4 8h14" />
    <path d="M15 5l3 3-3 3" />
    <path d="M20 16H6" />
    <path d="M9 13l-3 3 3 3" />
  </Svg>
)

export const IconSliders = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <path d="M4 7h9" />
    <path d="M17 7h3" />
    <circle cx="15" cy="7" r="2" />
    <path d="M4 17h3" />
    <path d="M11 17h9" />
    <circle cx="9" cy="17" r="2" />
  </Svg>
)

export const IconViewGrid = (p) => (
  <Svg strokeWidth={1.6} {...p}>
    <rect x="4" y="4" width="7" height="7" rx="1.6" />
    <rect x="13" y="4" width="7" height="7" rx="1.6" />
    <rect x="4" y="13" width="7" height="7" rx="1.6" />
    <rect x="13" y="13" width="7" height="7" rx="1.6" />
  </Svg>
)

export const IconViewRows = (p) => (
  <Svg strokeWidth={1.6} {...p}>
    <rect x="4" y="5" width="16" height="5.5" rx="1.6" />
    <rect x="4" y="13.5" width="16" height="5.5" rx="1.6" />
  </Svg>
)

/* Disciplinas — usados no seletor do wizard e no ícone do card. */

export const IconMath = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <rect x="4.4" y="3.6" width="15.2" height="16.8" rx="2.6" />
    <path d="M8 8.4h3.2M9.6 6.8v3.2M13.2 8.4h3M8 15.4h3.2M13.2 14.4h3M13.2 16.4h3" />
  </Svg>
)

export const IconBookText = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <path d="M4.4 5.2A1.6 1.6 0 0 1 6 3.6h12a1.6 1.6 0 0 1 1.6 1.6v13.6A1.6 1.6 0 0 1 18 20.4H6a1.6 1.6 0 0 1-1.6-1.6Z" />
    <path d="M8 7.6h8M8 11.2h8M8 14.8h5" />
  </Svg>
)

/** Lista de palavras — leitura de fluência. */
export const IconWordList = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <rect x="3.6" y="4.4" width="7.2" height="6.4" rx="1.6" />
    <rect x="13.2" y="4.4" width="7.2" height="6.4" rx="1.6" />
    <rect x="3.6" y="13.2" width="7.2" height="6.4" rx="1.6" />
    <rect x="13.2" y="13.2" width="7.2" height="6.4" rx="1.6" />
  </Svg>
)

export const IconColumn = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <path d="M3.4 20.4h17.2M5.6 20.4V9.2M10 20.4V9.2M14 20.4V9.2M18.4 20.4V9.2" />
    <path d="M3.4 9.2h17.2L12 3.6Z" />
  </Svg>
)

export const IconFlask = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <path d="M9.4 3.6h5.2v4.8l4.2 8.4a2.4 2.4 0 0 1-2.1 3.6H7.3a2.4 2.4 0 0 1-2.1-3.6l4.2-8.4Z" />
    <path d="M6.6 14.8h10.8" />
  </Svg>
)

export const IconGlobe = (p) => (
  <Svg strokeWidth={1.6} {...p}>
    <circle cx="12" cy="12" r="8.6" />
    <path d="M3.4 12h17.2" />
    <path d="M12 3.4c2.4 2.4 3.6 5.3 3.6 8.6S14.4 18.2 12 20.6c-2.4-2.4-3.6-5.3-3.6-8.6S9.6 5.8 12 3.4Z" />
  </Svg>
)

export const IconLanguage = (p) => (
  <Svg strokeWidth={1.7} {...p}>
    <rect x="3.6" y="3.6" width="16.8" height="16.8" rx="3" />
    <path d="M7.4 15.4l3-7 3 7M8.4 13.2h4" />
    <path d="M14.6 8.6h3" />
  </Svg>
)

export const IconPalette = (p) => (
  <Svg strokeWidth={1.6} {...p}>
    <path d="M12 3.6a8.4 8.4 0 0 0 0 16.8c1.2 0 1.8-.8 1.8-1.7 0-1.5-1.2-1.7-1.2-2.7 0-.8.7-1.4 1.7-1.4h1.3a4.8 4.8 0 0 0 4.8-4.8c0-3.4-3.6-6.2-8.4-6.2Z" />
    <circle cx="8.6" cy="9.4" r="1.1" fill="currentColor" stroke="none" />
    <circle cx="12" cy="7.4" r="1.1" fill="currentColor" stroke="none" />
    <circle cx="15.4" cy="9.6" r="1.1" fill="currentColor" stroke="none" />
  </Svg>
)

export const IconDots = (p) => (
  <Svg strokeWidth={2.2} {...p}>
    <path d="M6 12h.01M12 12h.01M18 12h.01" />
  </Svg>
)

export const IconTrash = (p) => (
  <Svg strokeWidth={1.8} {...p}>
    <path d="M4 6.6h16" />
    <path d="M9.4 6.6V4.8a1.4 1.4 0 0 1 1.4-1.4h2.4a1.4 1.4 0 0 1 1.4 1.4v1.8" />
    <path d="M5.8 6.6l.9 12.2a1.8 1.8 0 0 0 1.8 1.6h7a1.8 1.8 0 0 0 1.8-1.6l.9-12.2" />
    <path d="M10.2 10.6v6M13.8 10.6v6" />
  </Svg>
)

/** Liga/desliga — desativar ou reativar (backoffice). */
export const IconPower = (p) => (
  <Svg {...p}>
    <path d="M12 3v8" />
    <path d="M6.6 6.6a8 8 0 1 0 10.8 0" />
  </Svg>
)

/** Sair da conta. */
export const IconLogout = (p) => (
  <Svg {...p}>
    <path d="M14 4.8h3.6a2.4 2.4 0 0 1 2.4 2.4v9.6a2.4 2.4 0 0 1-2.4 2.4H14" />
    <path d="M10 8.4 6.4 12l3.6 3.6M6.6 12H15" />
  </Svg>
)

/** Menu (hambúrguer) — abre a navegação em telas estreitas. */
export const IconMenu = (p) => (
  <Svg {...p}>
    <path d="M4 7h16M4 12h16M4 17h16" />
  </Svg>
)

/** Link — gerar convite ou link de redefinição (backoffice). */
export const IconLink = (p) => (
  <Svg {...p}>
    <path d="M10 14a4 4 0 0 0 5.66 0l3-3a4 4 0 0 0-5.66-5.66l-1 1" />
    <path d="M14 10a4 4 0 0 0-5.66 0l-3 3a4 4 0 0 0 5.66 5.66l1-1" />
  </Svg>
)
