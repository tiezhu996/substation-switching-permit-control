import { Box, Stack, Typography } from '@mui/material'
import { StepStatusText } from '@/constants/plan'
import type { PermitStep } from '@/types'

export default function StepTimeline({ steps }: { steps: PermitStep[] }) {
  return (
    <Stack spacing={1.5} sx={{ mb: 2 }}>
      {steps.map((step, index) => (
        <Stack direction="row" spacing={1.5} key={step.id || step.item_name}>
          <Box sx={{ width: 10, height: 10, mt: 0.8, borderRadius: '50%', bgcolor: step.status === 'failed' ? 'error.main' : step.status === 'acknowledged' ? 'success.main' : 'primary.main' }} />
          <Box><Typography fontWeight={600}>{step.sequence || index + 1}. {step.item_name}</Typography><Typography variant="caption">{StepStatusText[step.status] ?? step.status}</Typography></Box>
        </Stack>
      ))}
    </Stack>
  )
}
