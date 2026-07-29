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

const Svg = ({ children, ...rest }) => (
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

export const IconLessonPlan = (p) => (
  <Svg {...p}>
    <rect x="4.2" y="3.2" width="15.6" height="17.6" rx="3.2" />
    <path d="M8.6 12.1l2 2 4.8-4.8" />
  </Svg>
)

export const IconAssessment = (p) => (
  <Svg {...p}>
    <rect x="4.2" y="3.2" width="15.6" height="17.6" rx="3.2" />
    <path d="M8.4 11.4l2.2 2.2 4.6-5" />
    <path d="M9.6 3.2h4.8" />
  </Svg>
)

export const IconQuestionBank = (p) => (
  <Svg {...p}>
    <rect x="4.2" y="3.2" width="15.6" height="17.6" rx="3.2" />
    <path d="M9.6 8.2h4.8M9.6 8.2v3.4h3.6M9.6 11.6l4.4 4.2" />
  </Svg>
)

export const IconMaterials = (p) => (
  <Svg {...p}>
    <rect x="4.2" y="3.2" width="15.6" height="17.6" rx="3.2" />
    <path d="M10.1 9.4a1.95 1.95 0 1 1 2.8 1.8c-.6.3-.9.8-.9 1.5" />
    <path d="M12 16.1h.01" />
  </Svg>
)

export const IconClasses = (p) => (
  <Svg {...p}>
    <path d="M14.6 20.4v-1.6a4 4 0 0 0-4-4H7a4 4 0 0 0-4 4v1.6" />
    <circle cx="8.8" cy="7.6" r="3.4" />
    <path d="M17.4 20.4v-1.4a4 4 0 0 0-2.6-3.7M15.4 4.6a3.4 3.4 0 0 1 0 6" />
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
