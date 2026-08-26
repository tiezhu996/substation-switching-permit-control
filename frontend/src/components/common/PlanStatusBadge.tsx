import { Chip } from '@mui/material'
import { PlanStatusText } from '@/constants/plan'

const colors: Record<string, 'default' | 'warning' | 'info' | 'primary' | 'success' | 'error'> = {
  draft: 'default', review: 'warning', approved: 'info', executing: 'primary', completed: 'success', aborted: 'error',
}

export default function PlanStatusBadge({ status }: { status: string }) {
  return <Chip size="small" color={colors[status] ?? 'default'} label={PlanStatusText[status] ?? status} />
}
