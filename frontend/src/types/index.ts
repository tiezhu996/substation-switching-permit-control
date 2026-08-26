export interface User {
  id: number
  phone: string
  name: string
  avatar: string
  role: string
  active: boolean
  created_at: string
}

export interface ExecutionAck {
  id: number
  plan_id: number
  step_id: number
  operator_id: number
  result: 'acknowledged' | 'failed'
  abnormal_detail: string
  request_id: string
  created_at: string
}

export interface SwitchingPlan {
  id: number
  substation_id: number
  version: number
  risk_level: string
  reviewer_ids: string[]
  request_id: string
  created_by: number
  submitted_by: number
  reviewed_by: number
  review_comment: string
  submitted_at: string | null
  approved_at: string | null
  name: string
  plan_type: string
  area: string
  plan_date: string
  inspector_id: number
  total_score: number
  status: string
  issue_count: number
  passed_count: number
  created_at: string
}

export interface PermitStep {
  id: number
  plan_id: number
  sequence: number
  item_name: string
  prerequisite_step_id: number | null
  status: string
  passed: boolean
  remark: string
  photo_url: string
  acknowledged_by: number
  acknowledged_at: string | null
}

export interface Substation {
  id: number
  code: string
  name: string
  voltage_level: string
  bay: string
  operational_state: 'available' | 'maintenance' | 'isolated'
  created_at: string
}

export interface StepTransition {
  id: number
  plan_id: number
  step_id: number
  from_status: string
  to_status: string
  actor_id: number
  request_id: string
  detail: string
  created_at: string
}

export interface OperatorCertification {
  id: number
  user_id: number
  cert_type: string
  cert_no: string
  issue_org: string
  issue_date: string | null
  valid_until: string | null
  cert_photo_url: string
  status: string
  reviewed_by: number
  reviewed_at: string | null
  created_at: string
}

export interface AuditLog {
  id: number
  operator_id: number
  operator_name: string
  action: string
  entity_type: string
  entity_id: string
  detail: string
  ip: string
  request_id: string
  created_at: string
}

export interface PageResult<T> {
  list: T[]
  total: number
  page: number
  page_size: number
}
