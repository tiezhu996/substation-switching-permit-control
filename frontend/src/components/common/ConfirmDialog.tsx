import { Button, Dialog, DialogActions, DialogContent, DialogContentText, DialogTitle } from '@mui/material'

interface Props {
  open: boolean
  title: string
  detail: string
  danger?: boolean
  onConfirm: () => void
  onCancel: () => void
}

export default function ConfirmDialog({ open, title, detail, danger, onConfirm, onCancel }: Props) {
  return <Dialog open={open} onClose={onCancel}><DialogTitle>{title}</DialogTitle><DialogContent><DialogContentText>{detail}</DialogContentText></DialogContent><DialogActions><Button onClick={onCancel}>取消</Button><Button color={danger ? 'error' : 'primary'} variant="contained" onClick={onConfirm}>确认</Button></DialogActions></Dialog>
}
