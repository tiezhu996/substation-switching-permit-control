import { create } from 'zustand'
import { listPlans } from '@/api/plan'
import type { SwitchingPlan } from '@/types'

interface PlanState {
  list: SwitchingPlan[]
  total: number
  fetchList: (params?: Record<string, unknown>) => Promise<void>
}

export const usePlanStore = create<PlanState>((set) => ({
  list: [],
  total: 0,
  async fetchList(params = {}) {
    const res: any = await listPlans(params)
    set({ list: res.data.list, total: res.data.total })
  },
}))
