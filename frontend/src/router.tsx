import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom"
import { getToken } from "@/hooks/useToken"
import LoginPage from "@/features/auth/LoginPage"
import AppLayout from "@/components/layout/AppLayout"
import CoaPage from "@/features/coa/CoaPage"

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const token = getToken()
  if (!token) return <Navigate to="/login" replace />
  return <>{children}</>
}

function DashboardPage() {
  return (
    <div className="space-y-2">
      <h1 className="text-2xl font-semibold text-gray-900">Dashboard</h1>
      <p className="text-gray-500">Selamat datang di GassBooks.</p>
    </div>
  )
}

function SettingsPage() {
  return (
    <div>
      <h1 className="text-2xl font-semibold text-gray-900">Settings</h1>
    </div>
  )
}

export function AppRouter() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route
          path="/"
          element={
            <ProtectedRoute>
              <AppLayout />
            </ProtectedRoute>
          }
        >
          <Route index element={<Navigate to="/dashboard" replace />} />
          <Route path="dashboard" element={<DashboardPage />} />
          <Route path="coa" element={<CoaPage />} />
          <Route path="settings" element={<SettingsPage />} />
          {/* Placeholder for plan 01-04 */}
          <Route path="bank-accounts" element={<div className="text-gray-400">Bank Accounts — coming in 01-04</div>} />
        </Route>
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Routes>
    </BrowserRouter>
  )
}
