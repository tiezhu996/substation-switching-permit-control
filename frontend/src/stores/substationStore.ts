import { create } from 'zustand'
import { listSubstations } from '@/api/substation'
import type { Substation } from '@/types'

interface SubstationState {
  list: Substation[]
  total: number
  fetchList: (params?: Record<string, unknown>) => Promise<void>
}

export const useSubstationStore = create<SubstationState>((set) => ({
  list: [],
  total: 0,
  async fetchList(params = {}) {
    const res: any = await listSubstations(params)
    set({ list: res.data.list, total: res.data.total })
  },
}))
