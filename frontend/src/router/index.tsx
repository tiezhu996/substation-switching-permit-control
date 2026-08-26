import { lazy } from 'react'
import { createBrowserRouter, Navigate } from 'react-router-dom'
import { RequireAuth, RequireRole } from './guards'

const Layout = lazy(() => import('@/pages/Layout'))
const Login = lazy(() => import('@/pages/Login'))
const Dashboard = lazy(() => import('@/pages/Dashboard'))
const ExecutionManage = lazy(() => import('@/pages/ExecutionManage'))
const PlanManage = lazy(() => import('@/pages/PlanManage'))
const SubstationManage = lazy(() => import('@/pages/SubstationManage'))
const PermitReview = lazy(() => import('@/pages/PermitReview'))
const Profile = lazy(() => import('@/pages/Profile'))
const AuditLogs = lazy(() => import('@/pages/AuditLogs'))

const router = createBrowserRouter([
  { path: '/login', element: <Login /> },
  {
    path: '/',
    element: (
      <RequireAuth>
        <Layout />
      </RequireAuth>
    ),
    children: [
      { index: true, element: <Navigate to="/dashboard" replace /> },
      { path: 'dashboard', element: <Dashboard /> },
      { path: 'execution', element: <ExecutionManage /> },
      { path: 'plans', element: <PlanManage /> },
      { path: 'substations', element: <SubstationManage /> },
      { path: 'permits', element: <PermitReview /> },
      { path: 'profile', element: <Profile /> },
      {
        path: 'audit',
        element: (
          <RequireRole roles={['admin', 'safety_manager']}>
            <AuditLogs />
          </RequireRole>
        ),
      },
    ],
  },
])

export default router
