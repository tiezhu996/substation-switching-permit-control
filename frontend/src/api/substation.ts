import request from '@/utils/request'

export function listSubstations(params: Record<string, unknown>) {
  return request.get('/substations', { params })
}

export function getSubstation(id: number) {
  return request.get(`/substations/${id}`)
}

export function createSubstation(data: Record<string, unknown>) {
  return request.post('/substations', data)
}

export function recordSubstation(id: number, data: { participant_ids?: string[]; pass_rate: number }) {
  return request.post(`/substations/${id}/record`, data)
}
