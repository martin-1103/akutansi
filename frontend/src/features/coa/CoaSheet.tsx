import { useEffect } from "react"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { z } from "zod"
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetFooter,
} from "@/components/ui/sheet"
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { Button } from "@/components/ui/button"
import {
  type Account,
  type CreateAccountInput,
  type UpdateAccountInput,
  useCreateAccount,
  useUpdateAccount,
  useDeactivateAccount,
} from "./useCoa"

interface CoaSheetProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  mode: "view" | "create" | "edit"
  onEdit: () => void
  account?: Account | null
  parentAccount?: Account | null
}

const ACCOUNT_TYPES = [
  { value: "asset", label: "Aset" },
  { value: "liability", label: "Liabilitas" },
  { value: "equity", label: "Ekuitas" },
  { value: "revenue", label: "Pendapatan" },
  { value: "expense", label: "Beban" },
] as const

const createSchema = z.object({
  code: z.string().min(1, "Kode wajib diisi").max(10, "Kode maks 10 karakter"),
  name: z.string().min(1, "Nama wajib diisi").max(255),
  type: z.enum(["asset", "liability", "equity", "revenue", "expense"]),
  description: z.string().optional(),
})

const editSchema = z.object({
  name: z.string().min(1, "Nama wajib diisi").max(255),
  description: z.string().optional(),
})

type CreateFormData = z.infer<typeof createSchema>
type EditFormData = z.infer<typeof editSchema>

export function CoaSheet({
  open,
  onOpenChange,
  mode,
  onEdit,
  account,
  parentAccount,
}: CoaSheetProps) {
  const createAccount = useCreateAccount()
  const updateAccount = useUpdateAccount()
  const deactivateAccount = useDeactivateAccount()

  const createForm = useForm<CreateFormData>({
    resolver: zodResolver(createSchema),
    defaultValues: {
      code: parentAccount?.code ?? "",
      name: "",
      type: (parentAccount?.type ?? "revenue") as CreateFormData["type"],
      description: "",
    },
  })

  const editForm = useForm<EditFormData>({
    resolver: zodResolver(editSchema),
    defaultValues: {
      name: account?.name ?? "",
      description: account?.description ?? "",
    },
  })

  useEffect(() => {
    if (open && mode === "create") {
      createForm.reset({
        code: parentAccount?.code ?? "",
        name: "",
        type: (parentAccount?.type ?? "revenue") as CreateFormData["type"],
        description: "",
      })
    }
    if (open && mode === "edit" && account) {
      editForm.reset({
        name: account.name,
        description: account.description ?? "",
      })
    }
  }, [open, mode, account, parentAccount, createForm, editForm])

  function onCreateSubmit(data: CreateFormData) {
    const input: CreateAccountInput = {
      code: data.code,
      name: data.name,
      type: data.type,
      parent_id: parentAccount?.id ?? null,
      description: data.description || null,
    }
    createAccount.mutate(input, {
      onSuccess: () => onOpenChange(false),
    })
  }

  function onEditSubmit(data: EditFormData) {
    if (!account) return
    const input: UpdateAccountInput = {
      name: data.name,
      description: data.description || null,
    }
    updateAccount.mutate(
      { id: account.id, data: input },
      {
        onSuccess: () => onOpenChange(false),
      },
    )
  }

  function handleDeactivate() {
    if (!account) return
    if (!confirm(`Nonaktifkan akun ${account.code} - ${account.name}?`)) return
    deactivateAccount.mutate(account.id, {
      onSuccess: () => onOpenChange(false),
    })
  }

  const title =
    mode === "create"
      ? `Tambah Sub-akun${parentAccount ? ` dari ${parentAccount.code}` : ""}`
      : mode === "edit"
        ? "Edit Akun"
        : account
          ? `${account.code} - ${account.name}`
          : "Detail Akun"

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent side="right" className="w-[420px] sm:w-[480px]">
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
        </SheetHeader>

        <div className="mt-6">
          {mode === "view" && account && (
            <div className="space-y-4">
              <dl className="grid grid-cols-2 gap-x-4 gap-y-3 text-sm">
                <dt className="text-muted-foreground">Kode</dt>
                <dd className="font-mono font-medium">{account.code}</dd>
                <dt className="text-muted-foreground">Nama</dt>
                <dd>{account.name}</dd>
                <dt className="text-muted-foreground">Tipe</dt>
                <dd className="capitalize">{account.type}</dd>
                <dt className="text-muted-foreground">Normal Balance</dt>
                <dd className="capitalize">{account.normal_balance}</dd>
                <dt className="text-muted-foreground">Status</dt>
                <dd>{account.is_active ? "Aktif" : "Non-aktif"}</dd>
                {account.description && (
                  <>
                    <dt className="text-muted-foreground">Deskripsi</dt>
                    <dd className="col-span-2">{account.description}</dd>
                  </>
                )}
              </dl>

              <SheetFooter className="flex gap-2 pt-4">
                <Button
                  variant="outline"
                  onClick={() => onOpenChange(false)}
                >
                  Tutup
                </Button>
                {account.is_active && (
                  <>
                    <Button variant="outline" onClick={onEdit}>
                      Edit
                    </Button>
                    <Button
                      variant="destructive"
                      onClick={handleDeactivate}
                      disabled={deactivateAccount.isPending}
                    >
                      Nonaktifkan
                    </Button>
                  </>
                )}
              </SheetFooter>
            </div>
          )}

          {mode === "create" && (
            <Form {...createForm}>
              <form
                onSubmit={createForm.handleSubmit(onCreateSubmit)}
                className="space-y-4"
              >
                <FormField
                  control={createForm.control}
                  name="code"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Kode Akun</FormLabel>
                      <FormControl>
                        <Input
                          {...field}
                          placeholder={
                            parentAccount
                              ? `${parentAccount.code}...`
                              : "e.g. 701"
                          }
                          className="font-mono"
                        />
                      </FormControl>
                      <FormMessage />
                      {parentAccount && (
                        <p className="text-xs text-muted-foreground">
                          Harus diawali dengan kode parent: {parentAccount.code}
                        </p>
                      )}
                    </FormItem>
                  )}
                />

                <FormField
                  control={createForm.control}
                  name="name"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Nama Akun</FormLabel>
                      <FormControl>
                        <Input {...field} placeholder="Nama akun" />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={createForm.control}
                  name="type"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Tipe</FormLabel>
                      <Select
                        onValueChange={field.onChange}
                        value={field.value}
                      >
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="Pilih tipe akun" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          {ACCOUNT_TYPES.map((t) => (
                            <SelectItem key={t.value} value={t.value}>
                              {t.label}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={createForm.control}
                  name="description"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Deskripsi (opsional)</FormLabel>
                      <FormControl>
                        <Textarea
                          {...field}
                          placeholder="Keterangan akun"
                          rows={3}
                        />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                {createAccount.error && (
                  <p className="text-sm text-destructive">
                    {(createAccount.error as Error).message}
                  </p>
                )}

                <SheetFooter className="pt-2">
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => onOpenChange(false)}
                  >
                    Batal
                  </Button>
                  <Button type="submit" disabled={createAccount.isPending}>
                    {createAccount.isPending ? "Menyimpan..." : "Simpan"}
                  </Button>
                </SheetFooter>
              </form>
            </Form>
          )}

          {mode === "edit" && account && (
            <Form {...editForm}>
              <form
                onSubmit={editForm.handleSubmit(onEditSubmit)}
                className="space-y-4"
              >
                <div className="text-sm text-muted-foreground bg-muted rounded p-3">
                  <span className="font-mono font-medium text-foreground">
                    {account.code}
                  </span>
                  <span className="mx-2">-</span>
                  <span className="capitalize">{account.type}</span>
                </div>

                <FormField
                  control={editForm.control}
                  name="name"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Nama Akun</FormLabel>
                      <FormControl>
                        <Input {...field} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <FormField
                  control={editForm.control}
                  name="description"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Deskripsi (opsional)</FormLabel>
                      <FormControl>
                        <Textarea {...field} rows={3} />
                      </FormControl>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                {updateAccount.error && (
                  <p className="text-sm text-destructive">
                    {(updateAccount.error as Error).message}
                  </p>
                )}

                <SheetFooter className="pt-2">
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => onOpenChange(false)}
                  >
                    Batal
                  </Button>
                  <Button type="submit" disabled={updateAccount.isPending}>
                    {updateAccount.isPending
                      ? "Menyimpan..."
                      : "Simpan Perubahan"}
                  </Button>
                </SheetFooter>
              </form>
            </Form>
          )}
        </div>
      </SheetContent>
    </Sheet>
  )
}
