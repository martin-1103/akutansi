import { useEffect } from "react"
import { useForm, useWatch } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { z } from "zod"
import {
  Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter,
} from "@/components/ui/dialog"
import {
  Form, FormControl, FormField, FormItem, FormLabel, FormMessage,
} from "@/components/ui/form"
import {
  Select, SelectContent, SelectItem, SelectTrigger, SelectValue,
} from "@/components/ui/select"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { useCreateBankAccount, useUpdateBankAccount, type BankAccount } from "./useBankAccounts"
import { useCoaTree } from "@/features/coa/useCoa"

const BANK_NAMES = ["BCA", "Mandiri", "BNI", "BRI"] as const
const PURPOSES = [
  { value: "penerimaan", label: "Penerimaan (terima dana)" },
  { value: "pengeluaran", label: "Pengeluaran (kirim dana)" },
  { value: "campuran", label: "Campuran (keduanya)" },
] as const

const bankFormSchema = z.object({
  name: z.string().min(1, "Nama wajib diisi").max(255),
  bank_name: z.enum(["BCA", "Mandiri", "BNI", "BRI"]),
  account_number: z.string().min(1, "No. rekening wajib diisi").max(50),
  account_holder: z.string().min(1, "Nama pemilik wajib diisi").max(255),
  purpose: z.enum(["penerimaan", "pengeluaran", "campuran"]),
  default_coa_id: z.number().nullable().optional(),
}).refine(
  (data) => {
    if (data.purpose !== "campuran" && !data.default_coa_id) return false
    return true
  },
  {
    message: "Pilih akun CoA default untuk rekening dedicated",
    path: ["default_coa_id"],
  }
)

type BankFormData = z.infer<typeof bankFormSchema>

interface BankDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  editingAccount?: BankAccount | null
}

export function BankDialog({ open, onOpenChange, editingAccount }: BankDialogProps) {
  const isEditing = !!editingAccount
  const createAccount = useCreateBankAccount()
  const updateAccount = useUpdateBankAccount()
  const { data: coaAccounts } = useCoaTree()

  const activeLeafAccounts = coaAccounts?.filter((a) => a.is_active && a.is_leaf) ?? []

  const form = useForm<BankFormData>({
    resolver: zodResolver(bankFormSchema),
    defaultValues: {
      name: "",
      bank_name: "BCA",
      account_number: "",
      account_holder: "",
      purpose: "campuran",
      default_coa_id: null,
    },
  })

  const purpose = useWatch({ control: form.control, name: "purpose" })
  const isCampuran = purpose === "campuran"

  useEffect(() => {
    if (open) {
      if (editingAccount) {
        form.reset({
          name: editingAccount.name,
          bank_name: editingAccount.bank_name,
          account_number: editingAccount.account_number,
          account_holder: editingAccount.account_holder,
          purpose: editingAccount.purpose,
          default_coa_id: editingAccount.default_coa_id,
        })
      } else {
        form.reset({
          name: "",
          bank_name: "BCA",
          account_number: "",
          account_holder: "",
          purpose: "campuran",
          default_coa_id: null,
        })
      }
    }
  }, [open, editingAccount, form])

  useEffect(() => {
    if (isCampuran) {
      form.setValue("default_coa_id", null)
    }
  }, [isCampuran, form])

  function onSubmit(data: BankFormData) {
    const input = {
      name: data.name,
      bank_name: data.bank_name,
      account_number: data.account_number,
      account_holder: data.account_holder,
      purpose: data.purpose,
      default_coa_id: isCampuran ? null : (data.default_coa_id ?? null),
    }

    if (isEditing && editingAccount) {
      updateAccount.mutate(
        { id: editingAccount.id, data: input },
        { onSuccess: () => onOpenChange(false) }
      )
    } else {
      createAccount.mutate(input, { onSuccess: () => onOpenChange(false) })
    }
  }

  const isPending = createAccount.isPending || updateAccount.isPending

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[500px]">
        <DialogHeader>
          <DialogTitle>
            {isEditing ? "Edit Rekening Bank" : "Daftarkan Rekening Bank"}
          </DialogTitle>
        </DialogHeader>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Nama Rekening</FormLabel>
                  <FormControl>
                    <Input {...field} placeholder="e.g. BCA Operasional" />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="grid grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name="bank_name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Bank</FormLabel>
                    <Select onValueChange={field.onChange} value={field.value}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {BANK_NAMES.map((b) => (
                          <SelectItem key={b} value={b}>{b}</SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="account_number"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>No. Rekening</FormLabel>
                    <FormControl>
                      <Input {...field} placeholder="1234567890" className="font-mono" />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <FormField
              control={form.control}
              name="account_holder"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Nama Pemilik</FormLabel>
                  <FormControl>
                    <Input {...field} placeholder="Nama sesuai rekening" />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="purpose"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Tujuan Rekening</FormLabel>
                  <Select onValueChange={field.onChange} value={field.value}>
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      {PURPOSES.map((p) => (
                        <SelectItem key={p.value} value={p.value}>{p.label}</SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <FormMessage />
                  {!isCampuran && (
                    <p className="text-xs text-gray-400">
                      Rekening dedicated perlu default CoA untuk auto-mapping transaksi.
                    </p>
                  )}
                </FormItem>
              )}
            />

            {!isCampuran && (
              <FormField
                control={form.control}
                name="default_coa_id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Default CoA</FormLabel>
                    <Select
                      onValueChange={(val) => field.onChange(Number(val))}
                      value={field.value ? String(field.value) : ""}
                    >
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="Pilih akun CoA" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {activeLeafAccounts.map((a) => (
                          <SelectItem key={a.id} value={String(a.id)}>
                            {a.code} - {a.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {(createAccount.error || updateAccount.error) && (
              <p className="text-sm text-red-500">
                {((createAccount.error || updateAccount.error) as Error).message}
              </p>
            )}

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={isPending}>
                {isPending ? "Menyimpan..." : isEditing ? "Simpan Perubahan" : "Daftarkan"}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}
