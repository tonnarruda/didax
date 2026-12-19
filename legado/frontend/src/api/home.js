import { request } from './client.js'

export function getHome(signal) {
  return request('/home', { signal })
}
