import { useState } from "react"
import { Sparkles, Loader2, AlertCircle } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Slider } from "@/components/ui/slider"
import {
  Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle,
} from "@/components/ui/dialog"
import {
  useTriggerCategorization,
  useListSuggestions,
  useBatchAcceptSuggestions,
  useListRuleSuggestions,
  type CategorizationResult,
} from "./useCategorization"
import { SuggestionTable } from "./SuggestionTable"
import { RuleSuggestionsPanel } from "./RuleSuggestionsPanel"

export function CategorizationPage() {
  const [threshold, setThreshold] = useState(80)
  const [selectedIds, setSelectedIds] = useState<number[]>([])
  const [lastResult, setLastResult] = useState<CategorizationResult | null>(null)
  const [confirmOpen, setConfirmOpen] = useState(false)

  const triggerMutation = useTriggerCategorization()
  const { data: suggestions, isLoading: suggestionsLoading, error: suggestionsError, refetch } = useListSuggestions()
  const batchAcceptMutation = useBatchAcceptSuggestions()
  const { data: ruleSuggestions, isLoading: rulesLoading } = useListRuleSuggestions()

  // Count suggestions above threshold for the confirmation dialog
  const aboveThreshold = (suggestions ?? []).filter(
    (s) => s.ai_confidence != null && s.ai_confidence >= threshold && s.assigned_coa_id == null && s.suggested_coa_id != null
  )

  function handleTrigger() {
    setLastResult(null)
    triggerMutation.mutate(undefined, {
      onSuccess: (result) => {
        setLastResult(result)
        toast.success(
          `Processed ${result.total_processed} transactions: ${result.total_suggested} suggested, ${result.total_unsure} unsure`
        )
      },
      onError: (err) => toast.error(`AI categorization failed: ${err.message}`),
    })
  }

  function handleBatchApprove() {
    setConfirmOpen(false)
    batchAcceptMutation.mutate(
      { confidence_threshold: threshold },
      {
        onSuccess: (data) => {
          setSelectedIds([])
          toast.success(`Batch approved ${data.accepted} transactions`)
        },
        onError: (err) => toast.error(`Batch approve failed: ${err.message}`),
      }
    )
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold text-gray-900">AI Categorization</h1>
          <p className="text-sm text-muted-foreground mt-1">
            AI suggests CoA categories for uncategorized transactions
          </p>
        </div>
        <Button
          onClick={handleTrigger}
          disabled={triggerMutation.isPending}
        >
          {triggerMutation.isPending ? (
            <Loader2 className="h-4 w-4 animate-spin" />
          ) : (
            <Sparkles className="h-4 w-4" />
          )}
          {triggerMutation.isPending ? "Processing..." : "Run AI"}
        </Button>
      </div>

      {/* Result summary */}
      {lastResult && (
        <div className="rounded-lg border bg-muted/30 p-3 text-sm">
          Processed <strong>{lastResult.total_processed}</strong> transactions:{" "}
          <strong>{lastResult.total_suggested}</strong> suggested,{" "}
          <strong>{lastResult.total_unsure}</strong> unsure,{" "}
          <strong>{lastResult.total_failed}</strong> failed
          {lastResult.batches_used > 0 && (
            <span className="text-muted-foreground"> ({lastResult.batches_used} batches)</span>
          )}
        </div>
      )}

      {/* Batch approve section */}
      <div className="flex items-center gap-4 rounded-lg border p-4">
        <div className="flex-1 space-y-2">
          <div className="flex items-center justify-between">
            <span className="text-sm font-medium">
              Confidence threshold: {threshold}%
            </span>
            <span className="text-xs text-muted-foreground">
              {aboveThreshold.length} transactions above threshold
            </span>
          </div>
          <Slider
            value={[threshold]}
            onValueChange={(v) => setThreshold(v[0])}
            min={50}
            max={100}
            step={5}
          />
        </div>
        <Button
          variant="outline"
          onClick={() => setConfirmOpen(true)}
          disabled={aboveThreshold.length === 0 || batchAcceptMutation.isPending}
        >
          {batchAcceptMutation.isPending ? (
            <Loader2 className="h-4 w-4 animate-spin" />
          ) : null}
          Batch Approve Above {threshold}%
        </Button>
      </div>

      {/* Error state */}
      {suggestionsError && (
        <div className="flex items-center gap-2 rounded-lg border border-destructive/50 bg-destructive/5 p-4 text-sm text-destructive">
          <AlertCircle className="h-4 w-4 shrink-0" />
          <span>Failed to load suggestions: {suggestionsError.message}</span>
          <Button variant="outline" size="xs" onClick={() => refetch()} className="ml-auto">
            Retry
          </Button>
        </div>
      )}

      {/* Suggestion table */}
      <SuggestionTable
        suggestions={suggestions ?? []}
        selectedIds={selectedIds}
        onSelectionChange={setSelectedIds}
        isLoading={suggestionsLoading}
      />

      {/* Rule suggestions panel -- only if there are pending suggestions */}
      {(ruleSuggestions && ruleSuggestions.length > 0) && (
        <RuleSuggestionsPanel
          suggestions={ruleSuggestions}
          isLoading={rulesLoading}
        />
      )}

      {/* Batch approve confirmation dialog */}
      <Dialog open={confirmOpen} onOpenChange={setConfirmOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Batch Approve Transactions</DialogTitle>
            <DialogDescription>
              Approve {aboveThreshold.length} transactions above {threshold}% confidence?
              This will categorize them with the AI suggestion.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setConfirmOpen(false)}>
              Cancel
            </Button>
            <Button onClick={handleBatchApprove}>
              Approve {aboveThreshold.length} Transactions
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

export default CategorizationPage
