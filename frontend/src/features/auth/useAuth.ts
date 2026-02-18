import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useNavigate } from "react-router-dom"
import { apiClient } from "@/api/client"
import { setToken, clearToken } from "@/hooks/useToken"

interface AuthResponse {
  token: string
  user: { id: number; email: string }
}

interface MeResponse {
  id: number
  email: string
  created_at: string
}

export function useLogin() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: { email: string; password: string }) =>
      apiClient.post<AuthResponse>("/auth/login", data),
    onSuccess: (res) => {
      setToken(res.token)
      queryClient.invalidateQueries({ queryKey: ["me"] })
      navigate("/dashboard")
    },
  })
}

export function useSignup() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: { email: string; password: string }) =>
      apiClient.post<AuthResponse>("/auth/signup", data),
    onSuccess: (res) => {
      setToken(res.token)
      queryClient.invalidateQueries({ queryKey: ["me"] })
      navigate("/dashboard")
    },
  })
}

export function useMe() {
  return useQuery({
    queryKey: ["me"],
    queryFn: () => apiClient.get<MeResponse>("/auth/me"),
    retry: false,
    staleTime: 5 * 60 * 1000,
  })
}

export function useLogout() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  return () => {
    clearToken()
    queryClient.clear()
    navigate("/login")
  }
}
