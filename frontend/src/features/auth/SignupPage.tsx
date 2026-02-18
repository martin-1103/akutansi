import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { z } from "zod"
import { Link } from "react-router-dom"
import { useSignup } from "./useAuth"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Form, FormControl, FormField, FormItem, FormLabel, FormMessage,
} from "@/components/ui/form"

const signupSchema = z.object({
  email: z.string().email("Email tidak valid"),
  password: z.string().min(8, "Password minimal 8 karakter"),
})

type SignupFormData = z.infer<typeof signupSchema>

export default function SignupPage() {
  const signup = useSignup()

  const form = useForm<SignupFormData>({
    resolver: zodResolver(signupSchema),
    defaultValues: { email: "", password: "" },
  })

  const onSubmit = (data: SignupFormData) => {
    signup.mutate(data)
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50">
      <div className="w-full max-w-md bg-white rounded-xl shadow-sm border p-8 space-y-6">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900">GassBooks</h1>
          <p className="text-sm text-gray-500 mt-1">Buat akun baru</p>
        </div>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
            <FormField
              control={form.control}
              name="email"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Email</FormLabel>
                  <FormControl>
                    <Input type="email" placeholder="nama@perusahaan.com" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="password"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Password</FormLabel>
                  <FormControl>
                    <Input type="password" placeholder="--------" {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            {signup.error && (
              <p className="text-sm text-red-500">{(signup.error as Error).message}</p>
            )}

            <Button type="submit" className="w-full" disabled={signup.isPending}>
              {signup.isPending ? "Mendaftar..." : "Daftar"}
            </Button>
          </form>
        </Form>

        <p className="text-sm text-center text-gray-500">
          Sudah punya akun?{" "}
          <Link to="/login" className="text-blue-600 hover:underline">Masuk</Link>
        </p>
      </div>
    </div>
  )
}
