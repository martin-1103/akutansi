import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { apiClient } from "@/api/client"

export type BankName = "BCA" | "Mandiri" | "BNI" | "BRI"
export type Purpose = "penerimaan" | "pengeluaran" | "campuran"

export interface BankAccount {
  id: number
  name: string
  bank_name: BankName
  account_number: string
  account_holder: string
  purpose: Purpose
  default_coa_id: number | null
  default_coa_code: string | null
  default_coa_name: string | null
  is_active: boolean
}

export interface CreateBankAccountInput {
  name: string
  bank_name: BankName
  account_number: string
  account_holder: string
  purpose: Purpose
  default_coa_id?: number | null
}

export type UpdateBankAccountInput = CreateBankAccountInput

export function useListBankAccounts() {
  return useQuery({
    queryKey: ["bank-accounts"],
    queryFn: () => apiClient.get<BankAccount[]>("/bank-accounts"),
  })
}

export function useCreateBankAccount() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreateBankAccountInput) =>
      apiClient.post<BankAccount>("/bank-accounts", data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["bank-accounts"] }),
  })
}

export function useUpdateBankAccount() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({ id, data }: { id: number; data: UpdateBankAccountInput }) =>
      apiClient.put<BankAccount>(`/bank-accounts/${id}`, data),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["bank-accounts"] }),
  })
}

export function useDeactivateBankAccount() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => apiClient.delete<void>(`/bank-accounts/${id}`),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["bank-accounts"] }),
  })
}
