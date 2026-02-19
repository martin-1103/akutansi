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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { useListBankAccounts } from "@/features/bank/useBankAccounts"
import { useCreateRule, useUpdateRule, type Rule } from "./useRules"
import { CoaPicker } from "@/features/transactions/CoaPicker"

const ruleSchema = z.object({
  bank_account_id: z.number({ error: "Pilih bank account" }).min(1, "Pilih bank account"),
  direction: z.string().nullable(),
  keyword: z.string().nullable(),
  coa_id: z.number({ error: "Pilih akun CoA" }).min(1, "Pilih akun CoA"),
})

type RuleFormValues = z.infer<typeof ruleSchema>

interface RuleDialogProps {
  open: boolean
  onClose: () => void
  rule: Rule | null
}

export function RuleDialog({ open, onClose, rule }: RuleDialogProps) {
  const { data: bankAccounts = [] } = useListBankAccounts()
  const createRule = useCreateRule()
  const updateRule = useUpdateRule()

  const form = useForm<RuleFormValues>({
    resolver: zodResolver(ruleSchema),
    defaultValues: {
      bank_account_id: 0,
      direction: null,
      keyword: null,
      coa_id: 0,
    },
  })

  useEffect(() => {
    if (open) {
      if (rule) {
        form.reset({
          bank_account_id: rule.bank_account_id,
          direction: rule.direction,
          keyword: rule.keyword,
          coa_id: rule.coa_id,
        })
      } else {
        form.reset({
          bank_account_id: 0,
          direction: null,
          keyword: null,
          coa_id: 0,
        })
      }
    }
  }, [open, rule, form])

  const onSubmit = (values: RuleFormValues) => {
    const data = {
      bank_account_id: values.bank_account_id,
      direction: values.direction || null,
      keyword: values.keyword?.trim() || null,
      coa_id: values.coa_id,
    }

    if (rule) {
      updateRule.mutate(
        { id: rule.id, data },
        { onSuccess: onClose },
      )
    } else {
      createRule.mutate(data, { onSuccess: onClose })
    }
  }

  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{rule ? "Edit Rule" : "Tambah Rule"}</DialogTitle>
        </DialogHeader>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
            {/* Bank Account */}
            <FormField
              control={form.control}
              name="bank_account_id"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Bank Account</FormLabel>
                  <FormControl>
                    <Select
                      value={field.value ? String(field.value) : ""}
                      onValueChange={(v) => field.onChange(parseInt(v, 10))}
                    >
                      <SelectTrigger>
                        <SelectValue placeholder="Pilih bank account..." />
                      </SelectTrigger>
                      <SelectContent>
                        {bankAccounts
                          .filter((ba) => ba.is_active)
                          .map((ba) => (
                            <SelectItem key={ba.id} value={String(ba.id)}>
                              {ba.name} ({ba.bank_name})
                            </SelectItem>
                          ))}
                      </SelectContent>
                    </Select>
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* Direction */}
            <FormField
              control={form.control}
              name="direction"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Direction</FormLabel>
                  <FormControl>
                    <Select
                      value={field.value ?? "any"}
                      onValueChange={(v) =>
                        field.onChange(v === "any" ? null : v)
                      }
                    >
                      <SelectTrigger>
                        <SelectValue placeholder="Pilih arah..." />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="any">Semua (any)</SelectItem>
                        <SelectItem value="credit">
                          Dana Masuk (credit)
                        </SelectItem>
                        <SelectItem value="debit">
                          Dana Keluar (debit)
                        </SelectItem>
                      </SelectContent>
                    </Select>
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* Keyword */}
            <FormField
              control={form.control}
              name="keyword"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Keyword (optional)</FormLabel>
                  <FormControl>
                    <Input
                      {...field}
                      value={field.value ?? ""}
                      onChange={(e) =>
                        field.onChange(e.target.value || null)
                      }
                      placeholder="e.g., IFORTE, BI-FAST"
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* CoA */}
            <FormField
              control={form.control}
              name="coa_id"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>CoA Account</FormLabel>
                  <FormControl>
                    <CoaPicker
                      value={field.value || null}
                      onSelect={(id) => field.onChange(id)}
                      placeholder="Pilih akun CoA..."
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <DialogFooter>
              <Button type="button" variant="outline" onClick={onClose}>
                Batal
              </Button>
              <Button
                type="submit"
                disabled={createRule.isPending || updateRule.isPending}
              >
                {rule ? "Simpan" : "Tambah"}
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  )
}
