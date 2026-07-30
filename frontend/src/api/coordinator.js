import { request } from './client.js'

/** Home agregada da visão coordenador. */
export function getCoordinatorHome(signal) {
  return request('/coordenador/home', { signal })
}
