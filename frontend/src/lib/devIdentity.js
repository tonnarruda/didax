import { areaFromPath } from './rolePath.js'

/**
 * Cabeçalhos de identidade a partir do pathname e do mapa de env (puro — testável).
 * Em `/coordenador/*` envia papel coordenador; em `/aluno/*` envia aluno; no restante, professor.
 */
export function identityHeadersForPath(pathname = '', env = {}) {
  const tenant = env.VITE_DEV_TENANT ?? 'sch_a'
  const area = areaFromPath(pathname)
  if (area === 'coordenador') {
    return {
      'X-Didax-User': env.VITE_DEV_COORD_USER ?? 'usr_coord',
      'X-Didax-Name': env.VITE_DEV_COORD_NAME ?? 'Coord. Célia',
      'X-Didax-Role': 'coordenador',
      'X-Didax-Tenant': tenant,
      'X-Didax-Classes': env.VITE_DEV_COORD_CLASSES ?? '',
    }
  }
  if (area === 'aluno') {
    return {
      'X-Didax-User': env.VITE_DEV_STUDENT_USER ?? 'stu_e582edf5eced3b15',
      'X-Didax-Name': env.VITE_DEV_STUDENT_NAME ?? 'Ana Beatriz',
      'X-Didax-Role': 'aluno',
      'X-Didax-Tenant': tenant,
      'X-Didax-Classes': env.VITE_DEV_STUDENT_CLASSES ?? 'cls_51b630a6ad43a2df',
    }
  }
  return {
    'X-Didax-User': env.VITE_DEV_USER ?? 'usr_ana',
    'X-Didax-Name': env.VITE_DEV_NAME ?? 'Prof. Ana Silva',
    'X-Didax-Role': env.VITE_DEV_ROLE ?? 'professor',
    'X-Didax-Tenant': tenant,
    'X-Didax-Classes': env.VITE_DEV_CLASSES ?? 'cls_9a',
  }
}
