import request from '@/utils/request'

export function listExecutions(params: Record<string, unknown>) {
  return request.get('/execution', { params })
}

export function getExecution(id: number) {
  return request.get(`/execution/${id}`)
}

export function reportExecution(data: Record<string, unknown>) {
  return request.post('/execution', data)
}

export function assignExecution(id: number) {
  return request.post(`/execution/${id}/assign`)
}

export function rectifyExecution(id: number, data: { measures: string; deadline?: string }) {
  return request.post(`/execution/${id}/rectify`, data)
}

export function closeExecution(id: number) {
  return request.post(`/execution/${id}/close`)
}
