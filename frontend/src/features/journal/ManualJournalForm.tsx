import { useEffect } from "react"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { z } from "zod/v4"
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog"
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { CoaPicker } from "@/features/transactions/CoaPicker"
import { useCreateManualJournal } from "./useJournals"

const manualJournalSchema = z
  .object({
    entry_date: z.string().min(1, "Tanggal wajib diisi"),
    description: z.string().min(3, "Deskripsi minimal 3 karakter"),
    debit_account_id: z
      .number({ error: "Pilih akun debit" })
      .min(1, "Pilih akun debit"),
    credit_account_id: z
      .number({ error: "Pilih akun kredit" })
      .min(1, "Pilih akun kredit"),
    amount: z.string().min(1, "Jumlah wajib diisi"),
  })
  .refine((data) => data.debit_account_id !== data.credit_account_id, {
    message: "Akun debit dan kredit harus berbeda",
    path: ["credit_account_id"],
  })
  .refine(
    (data) => {
      const num = parseFloat(data.amount)
      return !isNaN(num) && num > 0
    },
    {
      message: "Jumlah harus lebih dari 0",
      path: ["amount"],
    },
  )

type ManualJournalFormValues = z.infer<typeof manualJournalSchema>

interface ManualJournalFormProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function ManualJournalForm({
  open,
  onOpenChange,
}: ManualJournalFormProps) {
  const createManualJournal = useCreateManualJournal()

  const today = new Date().toISOString().split("T")[0]

  const form = useForm<ManualJournalFormValues>({
    resolver: zodResolver(manualJournalSchema),
    defaultValues: {
      entry_date: today,
      description: "",
      debit_account_id: 0,
      credit_account_id: 0,
      amount: "",
    },
  })

  useEffect(() => {
    if (open) {
      form.reset({
        entry_date: today,
        description: "",
        debit_account_id: 0,
        credit_account_id: 0,
        amount: "",
      })
    }
  }, [open, form, today])

  const onSubmit = (values: ManualJournalFormValues) => {
    createManualJournal.mutate(
      {
        entry_date: values.entry_date,
        description: values.description,
        debit_account_id: values.debit_account_id,
        credit_account_id: values.credit_account_id,
        amount: values.amount,
      },
      {
        onSuccess: () => onOpenChange(false),
      },
    )
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[540px]">
        <DialogHeader>
          <DialogTitle>Jurnal Manual Baru</DialogTitle>
        </DialogHeader>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name="entry_date"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Tanggal</FormLabel>
                    <FormControl>
                      <Input type="date" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="amount"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Jumlah</FormLabel>
                    <FormControl>
                      <Input
                        type="number"
                        step="0.01"
                        min="0"
                        placeholder="0"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <FormField
              control={form.control}
              name="description"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Deskripsi</FormLabel>
                  <FormControl>
                    <Input placeholder="Deskripsi jurnal..." {...field} />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name="debit_account_id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Akun Debit</FormLabel>
                    <FormControl>
                      <CoaPicker
                        value={field.value || null}
                        onSelect={(id) => field.onChange(id)}
                        placeholder="Pilih akun debit..."
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />

              <FormField
                control={form.control}
                name="credit_account_id"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Akun Kredit</FormLabel>
                    <FormControl>
                      <CoaPicker
                        value={field.value || null}
                        onSelect={(id) => field.onChange(id)}
                        placeholder="Pilih akun kredit..."
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
              >
                Batal
              </Button>
              <Button type="submit" disabled={createManualJournal.isPending}>
                {createManualJournal.isPending ? "Menyimpan..." : "Simpan"}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}
