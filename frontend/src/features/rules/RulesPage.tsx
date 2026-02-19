import { useState } from "react"
import { Plus, Play, Pencil, Trash2 } from "lucide-react"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { useRules, useDeleteRule, useApplyRules, type Rule } from "./useRules"
import { RuleDialog } from "./RuleDialog"

const directionLabel: Record<string, string> = {
  credit: "Dana Masuk",
  debit: "Dana Keluar",
}

export default function RulesPage() {
  const { data: rules = [], isLoading } = useRules()
  const deleteRule = useDeleteRule()
  const applyRules = useApplyRules()
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editingRule, setEditingRule] = useState<Rule | null>(null)

  const handleEdit = (rule: Rule) => {
    setEditingRule(rule)
    setDialogOpen(true)
  }

  const handleDelete = (id: number) => {
    deleteRule.mutate(id)
  }

  const handleAdd = () => {
    setEditingRule(null)
    setDialogOpen(true)
  }

  const handleDialogClose = () => {
    setDialogOpen(false)
    setEditingRule(null)
  }

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold text-gray-900">
          Categorization Rules
        </h1>
        <div className="flex gap-2">
          <Button
            variant="outline"
            onClick={() => applyRules.mutate()}
            disabled={applyRules.isPending}
          >
            <Play className="h-4 w-4 mr-1" />
            {applyRules.isPending ? "Menerapkan..." : "Apply Rules"}
          </Button>
          <Button onClick={handleAdd}>
            <Plus className="h-4 w-4 mr-1" />
            Add Rule
          </Button>
        </div>
      </div>

      {/* Table */}
      {isLoading ? (
        <div className="py-8 text-center text-muted-foreground">
          Memuat rules...
        </div>
      ) : rules.length === 0 ? (
        <div className="py-8 text-center text-muted-foreground">
          No rules configured. Add rules to auto-categorize transactions.
        </div>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Bank Account</TableHead>
              <TableHead>Direction</TableHead>
              <TableHead>Keyword</TableHead>
              <TableHead>CoA</TableHead>
              <TableHead>Priority</TableHead>
              <TableHead className="text-right">Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {rules.map((rule) => (
              <TableRow key={rule.id}>
                <TableCell>
                  <div className="text-sm">
                    {rule.bank_account_name}
                    <Badge variant="outline" className="ml-2 text-xs">
                      {rule.bank_name}
                    </Badge>
                  </div>
                </TableCell>
                <TableCell>
                  {rule.direction ? (
                    directionLabel[rule.direction] ?? rule.direction
                  ) : (
                    <span className="text-muted-foreground">Semua</span>
                  )}
                </TableCell>
                <TableCell>
                  {rule.keyword ? (
                    <code className="rounded bg-muted px-1.5 py-0.5 text-xs">
                      {rule.keyword}
                    </code>
                  ) : (
                    <span className="text-muted-foreground">-</span>
                  )}
                </TableCell>
                <TableCell>
                  <span className="font-mono text-xs">{rule.coa_code}</span>{" "}
                  <span className="text-muted-foreground text-xs">
                    {rule.coa_name}
                  </span>
                </TableCell>
                <TableCell>{rule.priority}</TableCell>
                <TableCell className="text-right">
                  <div className="flex items-center justify-end gap-1">
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => handleEdit(rule)}
                      title="Edit"
                    >
                      <Pencil className="h-4 w-4" />
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => handleDelete(rule.id)}
                      title="Hapus"
                    >
                      <Trash2 className="h-4 w-4 text-red-500" />
                    </Button>
                  </div>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}

      {/* Dialog for create/edit */}
      <RuleDialog
        open={dialogOpen}
        onClose={handleDialogClose}
        rule={editingRule}
      />
    </div>
  )
}
