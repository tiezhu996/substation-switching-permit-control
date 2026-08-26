import { create } from 'zustand'
import { createJSONStorage, persist, type StateStorage } from 'zustand/middleware'
import { login as apiLogin } from '@/api/user'
import { getMe } from '@/api/user'
import type { User } from '@/types'

interface AuthState {
  token: string
  user: User | null
  ready: boolean
  initializing: boolean
  login: (phone: string, password: string) => Promise<void>
  fetchMe: () => Promise<void>
  initialize: () => Promise<void>
  logout: () => void
}

const safeLocalStorage: StateStorage = {
  getItem(name) {
    try {
      const value = window.localStorage.getItem(name)
      if (value !== null) JSON.parse(value)
      return value
    } catch {
      window.localStorage.removeItem(name)
      return null
    }
  },
  setItem(name, value) {
    try {
      window.localStorage.setItem(name, value)
    } catch {
      // Authentication still works for this tab when storage is unavailable.
    }
  },
  removeItem(name) {
    try {
      window.localStorage.removeItem(name)
    } catch {
      // Ignore browser storage restrictions during sign-out.
    }
  },
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      token: '',
      user: null,
      ready: false,
      initializing: false,
      async login(phone: string, password: string) {
        const res: any = await apiLogin({ phone, password })
        set({ token: res.data.token, user: res.data.user })
      },
      async fetchMe() {
        const res: any = await getMe()
        set({ user: res.data })
      },
      async initialize() {
        if (get().ready || get().initializing) return
        set({ initializing: true })
        try {
          if (get().token) {
            const res: any = await getMe()
            set({ user: res.data })
          }
        } catch {
          set({ token: '', user: null })
        } finally {
          set({ ready: true, initializing: false })
        }
      },
      logout() {
        set({ token: '', user: null })
      },
    }),
    {
      name: 'safety-auth',
      storage: createJSONStorage(() => safeLocalStorage),
      partialize: (state) => ({ token: state.token, user: state.user }),
    },
  ),
)
