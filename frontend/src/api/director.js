import { request } from './client.js'

/** Tela inicial da direção (F1-01): visão da escola, só leitura. */
export function getDirectorHome(signal) {
  return request('/diretor/home', { signal })
}
