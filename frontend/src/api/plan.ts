import request from '@/utils/request'

export function listPlans(params: Record<string, unknown>) {
  return request.get('/plans', { params })
}

export function getPlan(id: number) {
  return request.get(`/plans/${id}`)
}

export function createPlan(data: Record<string, unknown>) {
  return request.post('/plans', data)
}

export function submitPlan(id: number) {
  return request.post(`/plans/${id}/submit`)
}

export function reviewPlan(id: number, decision: 'approved' | 'aborted', comment: string) {
  return request.post(`/plans/${id}/review`, { decision, comment })
}

export function startPlan(id: number) {
  return request.post(`/plans/${id}/start`)
}

export function getPlanReport(id: number) {
  return request.get(`/plans/${id}/report`)
}
