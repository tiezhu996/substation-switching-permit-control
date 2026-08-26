import { Suspense, useEffect } from 'react'
import { Spin } from 'antd'
import { RouterProvider } from 'react-router-dom'
import router from './router'
import { useAuthStore } from '@/stores/authStore'

export default function App() {
  const ready = useAuthStore((state) => state.ready)
  const initialize = useAuthStore((state) => state.initialize)

  useEffect(() => {
    void initialize()
  }, [initialize])

  if (!ready) return <div className="app-loading"><Spin size="large" /></div>
  return <Suspense fallback={<div className="app-loading"><Spin size="large" /></div>}><RouterProvider router={router} /></Suspense>
}
