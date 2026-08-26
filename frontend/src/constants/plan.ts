export const PlanStatus = {
  DRAFT: 'draft',
  REVIEW: 'review',
  APPROVED: 'approved',
  EXECUTING: 'executing',
  COMPLETED: 'completed',
  ABORTED: 'aborted',
} as const

export const StepStatus = {
  BLOCKED: 'blocked',
  READY: 'ready',
  ACKNOWLEDGED: 'acknowledged',
  FAILED: 'failed',
} as const

export const PlanStatusText: Record<string, string> = {
  draft: '草稿',
  review: '复核中',
  approved: '已批准',
  executing: '执行中',
  completed: '已完成',
  aborted: '已中止',
}

export const StepStatusText: Record<string, string> = {
  blocked: '被阻断',
  ready: '可执行',
  acknowledged: '已确认',
  failed: '异常',
}
