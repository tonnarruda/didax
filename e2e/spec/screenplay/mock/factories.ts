import type { Page, Request } from '@playwright/test'

export type Role = 'professor' | 'coordenador' | 'aluno'

export type User = {
  id: string
  email?: string
  username?: string
  name: string
  role: Role
  tenant_id: string
}

export type Plan = {
  id: string
  owner_id: string
  status: 'draft' | 'published'
  origin: string
  version: number
  favorite: boolean
  year: number
  info: {
    title: string
    subject: string
    grade: string
    class_ids: string[]
    duration_minutes: number
  }
  content: {
    objectives: string[]
    competencies: unknown[]
    skills: unknown[]
    syllabus: string
    methodology: string
    stages: { name: string; duration_minutes: number; description: string }[]
    resources: string[]
    assessment: string[]
    activities: unknown[]
    homework: string
    notes: string
  }
  shares: unknown[]
  created_at: string
  updated_at: string
  review_comment?: string
  /** Enviado pelo professor para a fila (BACKLOG P0-4). */
  submitted_at?: string
  review_due_at?: string
}

export type Notification = {
  id: string
  title: string
  body: string
  created_at: string
  read: boolean
}

export type HandoffSeed = {
  source_plan_id: string
  title: string
  subject: string
  grade: string
  duration_minutes: number
  objectives: string[]
  competencies: { code: string; description: string }[]
  skills: { code: string; description: string }[]
  outline: string[]
  syllabus: string
}

export type Assessment = {
  id: string
  title: string
  subject: string
  grade: string
  class_ids: string[]
  status: string
  origin: string
  source_plan_id?: string
  rubric: string
  items: unknown[]
  created_at: string
  updated_at: string
}

export type Material = {
  id: string
  title: string
  type: string
  subject: string
  grade: string
  class_ids: string[]
  status: string
  origin: string
  source_plan_id?: string
  outline: string[]
  body: string
  created_at: string
  updated_at: string
}

export type Coverage = {
  covered: { code: string; description: string; plan_count: number }[]
  covered_count: number
  plan_count: number
}

export type MockRequest = Pick<Request, 'url' | 'method' | 'postDataJSON'>
export type MockPage = Page

export function newId(): string {
  return crypto.randomUUID()
}

export const USERS: Record<string, { password: string; user: User }> = {
  'ana@escola.didax': {
    password: 'Didax!demo',
    user: { id: 'usr_ana', email: 'ana@escola.didax', name: 'Ana', role: 'professor', tenant_id: 'sch_a' },
  },
  'celia@escola.didax': {
    password: 'Didax!demo',
    user: { id: 'usr_coord', email: 'celia@escola.didax', name: 'Célia', role: 'coordenador', tenant_id: 'sch_a' },
  },
  'ana.beatriz@aluno.didax': {
    password: 'Didax!demo',
    user: {
      id: 'stu_e582edf5eced3b15',
      email: 'ana.beatriz@aluno.didax',
      name: 'Ana Beatriz',
      role: 'aluno',
      tenant_id: 'sch_a',
    },
  },
}

export function publishedMaterial(title: string): Material {
  const now = '2026-09-13T12:00:00Z'
  return {
    id: newId(),
    title,
    type: 'slides',
    subject: 'História',
    grade: '9º ano',
    class_ids: ['cls_9a'],
    status: 'published',
    origin: 'manual',
    outline: ['Introdução'],
    body: 'Revolução Francesa',
    created_at: now,
    updated_at: now,
  }
}

/** Rascunho já enviado para aprovação — é o que entra na fila da coordenação. */
export function draftPlan(title: string, homework = 'Ler o capítulo 3'): Plan {
  return { ...unsubmittedDraft(title, homework), submitted_at: '2026-09-13T12:00:00Z' }
}

/** Rascunho que o professor ainda não enviou: não aparece na fila. */
export function unsubmittedDraft(title: string, homework = 'Ler o capítulo 3'): Plan {
  const now = '2026-09-13T12:00:00Z'
  return {
    id: newId(),
    owner_id: 'usr_ana',
    status: 'draft',
    origin: 'manual',
    version: 1,
    favorite: false,
    year: 2026,
    info: {
      title,
      subject: 'História',
      grade: '9º ano',
      class_ids: ['cls_9a'],
      duration_minutes: 50,
    },
    content: {
      objectives: ['Identificar as causas'],
      competencies: [],
      skills: [],
      syllabus: 'Revolução Francesa',
      methodology: 'Expositiva',
      stages: [{ name: 'Introdução', duration_minutes: 50, description: 'Repertório' }],
      resources: [],
      assessment: [],
      activities: [],
      homework,
      notes: '',
    },
    shares: [],
    created_at: now,
    updated_at: now,
  }
}
