import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom"
import { getToken } from "@/hooks/useToken"
import LoginPage from "@/features/auth/LoginPage"
import SignupPage from "@/features/auth/SignupPage"
import AppLayout from "@/components/layout/AppLayout"
import CoaPage from "@/features/coa/CoaPage"
import BankPage from "@/features/bank/BankPage"
import ImportPage from "@/features/import/ImportPage"
import ImportHistoryPage from "@/features/import/ImportHistoryPage"
import ImportPreviewPage from "@/features/import/ImportPreviewPage"
import StagingPage from "@/features/import/StagingPage"
import TransactionListPage from "@/features/transactions/TransactionListPage"
import RulesPage from "@/features/rules/RulesPage"
import JournalListPage from "@/features/journal/JournalListPage"
import JournalLedgerPage from "@/features/journal/JournalLedgerPage"
import PeriodsPage from "@/features/periods/PeriodsPage"
import CategorizationPage from "@/features/categorization/CategorizationPage"
import ReportsPage from "@/features/reports/ReportsPage"
import LabaRugiPage from "@/features/reports/LabaRugiPage"
import NeracaPage from "@/features/reports/NeracaPage"
import ArusKasPage from "@/features/reports/ArusKasPage"
import TrialBalancePage from "@/features/reports/TrialBalancePage"
import ReconciliationPage from "@/features/reconciliation/ReconciliationPage"
import ReconciliationSession from "@/features/reconciliation/ReconciliationSession"
import PeriodClosePage from "@/features/period/PeriodClosePage"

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
        <Route path="/signup" element={<SignupPage />} />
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
          <Route path="bank-accounts" element={<BankPage />} />
          <Route path="import" element={<ImportPage />} />
          <Route path="imports" element={<ImportHistoryPage />} />
          <Route path="imports/:id/preview" element={<ImportPreviewPage />} />
          <Route path="staging" element={<StagingPage />} />
          <Route path="transactions" element={<TransactionListPage />} />
          <Route path="rules" element={<RulesPage />} />
          <Route path="journals" element={<JournalListPage />} />
          <Route path="ledger" element={<JournalLedgerPage />} />
          <Route path="periods" element={<PeriodsPage />} />
          <Route path="categorization" element={<CategorizationPage />} />
          <Route path="reports" element={<ReportsPage />} />
          <Route path="reports/laba-rugi" element={<LabaRugiPage />} />
          <Route path="reports/neraca" element={<NeracaPage />} />
          <Route path="reports/arus-kas" element={<ArusKasPage />} />
          <Route path="reports/trial-balance" element={<TrialBalancePage />} />
          <Route path="reconciliation" element={<ReconciliationPage />} />
          <Route path="reconciliation/:id" element={<ReconciliationSession />} />
          <Route path="period-close" element={<PeriodClosePage />} />
        </Route>
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Routes>
    </BrowserRouter>
  )
}
