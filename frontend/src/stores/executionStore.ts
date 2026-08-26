import { create } from 'zustand'
import { listExecutions } from '@/api/execution'
import type { ExecutionAck } from '@/types'

interface ExecutionState {
  list: ExecutionAck[]
  total: number
  fetchList: (params?: Record<string, unknown>) => Promise<void>
}

export const useExecutionStore = create<ExecutionState>((set) => ({
  list: [],
  total: 0,
  async fetchList(params = {}) {
    const res: any = await listExecutions(params)
    set({ list: res.data.list, total: res.data.total })
  },
}))
