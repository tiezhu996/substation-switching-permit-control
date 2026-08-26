// 严重等级/事件状态枚举（与后端 backend/internal/constants/execution.go 保持一致）
export const SeverityLevel = {
  NEAR_MISS: 'near_miss',
  MINOR: 'minor',
  MODERATE: 'moderate',
  MAJOR: 'major',
  FATAL: 'fatal',
} as const

export const SeverityText: Record<string, string> = {
  [SeverityLevel.NEAR_MISS]: '未遂',
  [SeverityLevel.MINOR]: '轻微',
  [SeverityLevel.MODERATE]: '一般',
  [SeverityLevel.MAJOR]: '较大',
  [SeverityLevel.FATAL]: '重大',
}

export const ExecutionStatus = {
  REPORTED: 'reported',
  INVESTIGATING: 'investigating',
  RESOLVED: 'resolved',
  CLOSED: 'closed',
} as const

export const ExecutionStatusText: Record<string, string> = {
  [ExecutionStatus.REPORTED]: '已上报',
  [ExecutionStatus.INVESTIGATING]: '调查中',
  [ExecutionStatus.RESOLVED]: '已整改',
  [ExecutionStatus.CLOSED]: '已关闭',
}

export const ExecutionCategories = ['坠落', '触电', '物体打击', '坍塌', '机械伤害', '其他']
export const SeverityOptions = Object.entries(SeverityText).map(([value, label]) => ({ label, value }))
export const ExecutionStatusOptions = Object.entries(ExecutionStatusText).map(([value, label]) => ({ label, value }))
