import { useQuery } from "@tanstack/react-query";
import { apiClient } from "@/api/client";

// --- Types matching backend response structs ---

export interface ComparativeLine {
  account_id: number;
  code: string;
  name: string;
  type: string;
  parent_id: number | null;
  depth: number;
  current_amount: string;
  previous_amount: string;
  selisih: string;
  percentage: number | null;
}

export interface ComparativeSummary {
  current_amount: string;
  previous_amount: string;
  selisih: string;
  percentage: number | null;
}

export interface IncomeStatementResponse {
  period_start: string;
  period_end: string;
  compare_start: string;
  compare_end: string;
  revenue: ComparativeLine[];
  expenses: ComparativeLine[];
  total_revenue: ComparativeSummary;
  total_expenses: ComparativeSummary;
  net_income: ComparativeSummary;
}

export interface BalanceSheetResponse {
  as_of_date: string;
  compare_date: string;
  assets: ComparativeLine[];
  liabilities: ComparativeLine[];
  equity: ComparativeLine[];
  total_assets: ComparativeSummary;
  total_liabilities: ComparativeSummary;
  total_equity: ComparativeSummary;
  is_balanced: boolean;
}

export interface TrialBalanceLine {
  account_id: number;
  code: string;
  name: string;
  type: string;
  normal_balance: string;
  parent_id: number | null;
  depth: number;
  total_debit: string;
  total_credit: string;
}

export interface TrialBalanceResponse {
  period_start: string;
  period_end: string;
  lines: TrialBalanceLine[];
  total_debit: string;
  total_credit: string;
  is_balanced: boolean;
}

export interface CashFlowLine {
  account_id: number;
  code: string;
  name: string;
  amount: string;
}

export interface CashFlowCategory {
  category: string;
  lines: CashFlowLine[];
  subtotal: string;
}

export interface CashFlowResponse {
  period_start: string;
  period_end: string;
  compare_start: string;
  compare_end: string;
  method: string;
  categories: CashFlowCategory[];
  net_cash_change: ComparativeSummary;
  begin_balance: string;
  end_balance: string;
}

export interface DrillDownEntry {
  id: number;
  entry_number: string;
  entry_date: string;
  entry_description: string;
  source: string;
  amount: string;
  side: string;
  line_description: string | null;
}

export interface DrillDownResponse {
  account_id: number;
  account_code: string;
  account_name: string;
  period_start: string;
  period_end: string;
  entries: DrillDownEntry[];
}

// --- URL builder ---

function buildReportUrl(
  path: string,
  params: Record<string, string | undefined>,
): string {
  const search = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v) search.set(k, v);
  }
  return `/reports/${path}?${search.toString()}`;
}

// --- Hooks ---

export function useLabaRugi(
  startDate: string,
  endDate: string,
  compareStart?: string,
  compareEnd?: string,
) {
  return useQuery({
    queryKey: [
      "reports",
      "laba-rugi",
      startDate,
      endDate,
      compareStart,
      compareEnd,
    ],
    queryFn: () =>
      apiClient.get<IncomeStatementResponse>(
        buildReportUrl("laba-rugi", {
          start_date: startDate,
          end_date: endDate,
          compare_start: compareStart,
          compare_end: compareEnd,
        }),
      ),
    enabled: !!startDate && !!endDate,
  });
}

export function useNeraca(asOfDate: string, compareAsOf?: string) {
  return useQuery({
    queryKey: ["reports", "neraca", asOfDate, compareAsOf],
    queryFn: () =>
      apiClient.get<BalanceSheetResponse>(
        buildReportUrl("neraca", {
          as_of_date: asOfDate,
          compare_as_of: compareAsOf,
        }),
      ),
    enabled: !!asOfDate,
  });
}

export function useTrialBalance(startDate: string, endDate: string) {
  return useQuery({
    queryKey: ["reports", "trial-balance", startDate, endDate],
    queryFn: () =>
      apiClient.get<TrialBalanceResponse>(
        buildReportUrl("trial-balance", {
          start_date: startDate,
          end_date: endDate,
        }),
      ),
    enabled: !!startDate && !!endDate,
  });
}

export function useArusKas(
  startDate: string,
  endDate: string,
  method: "direct" | "indirect",
  compareStart?: string,
  compareEnd?: string,
) {
  return useQuery({
    queryKey: [
      "reports",
      "arus-kas",
      startDate,
      endDate,
      method,
      compareStart,
      compareEnd,
    ],
    queryFn: () =>
      apiClient.get<CashFlowResponse>(
        buildReportUrl("arus-kas", {
          start_date: startDate,
          end_date: endDate,
          method,
          compare_start: compareStart,
          compare_end: compareEnd,
        }),
      ),
    enabled: !!startDate && !!endDate,
  });
}

export function useDrillDown(
  accountId: number | null,
  startDate: string,
  endDate: string,
) {
  return useQuery({
    queryKey: ["reports", "drill-down", accountId, startDate, endDate],
    queryFn: () =>
      apiClient.get<DrillDownResponse>(
        buildReportUrl("drill-down", {
          account_id: accountId?.toString(),
          start_date: startDate,
          end_date: endDate,
        }),
      ),
    enabled: !!accountId && !!startDate && !!endDate,
  });
}
