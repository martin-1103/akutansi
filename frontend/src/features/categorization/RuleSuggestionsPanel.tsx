import { ArrowRight, Check, X } from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  useAcceptRuleSuggestion,
  useDismissRuleSuggestion,
  type RuleSuggestion,
} from "./useCategorization"

interface RuleSuggestionsPanelProps {
  suggestions: RuleSuggestion[]
  isLoading: boolean
}

export function RuleSuggestionsPanel({
  suggestions,
  isLoading,
}: RuleSuggestionsPanelProps) {
  const acceptMutation = useAcceptRuleSuggestion()
  const dismissMutation = useDismissRuleSuggestion()

  if (isLoading) {
    return null
  }

  if (suggestions.length === 0) {
    return (
      <div className="rounded-lg border p-4 mt-6">
        <h3 className="text-sm font-medium text-muted-foreground">Rule Suggestions</h3>
        <p className="text-sm text-muted-foreground mt-2">
          No rule suggestions yet. Corrections will generate suggestions after patterns are detected.
        </p>
      </div>
    )
  }

  function handleAccept(id: number) {
    acceptMutation.mutate(id, {
      onSuccess: () => toast.success("Rule created from suggestion"),
      onError: (err) => toast.error(`Failed: ${err.message}`),
    })
  }

  function handleDismiss(id: number) {
    dismissMutation.mutate(id, {
      onSuccess: () => toast.info("Rule suggestion dismissed"),
      onError: (err) => toast.error(`Failed: ${err.message}`),
    })
  }

  return (
    <div className="rounded-lg border p-4 mt-6">
      <div className="flex items-center gap-2 mb-3">
        <h3 className="text-sm font-medium">Rule Suggestions</h3>
        <Badge variant="secondary">{suggestions.length}</Badge>
      </div>
      <div className="space-y-2">
        {suggestions.map((rs) => (
          <div
            key={rs.id}
            className="flex items-center justify-between gap-3 rounded-md border px-3 py-2"
          >
            <div className="flex items-center gap-2 min-w-0 flex-1">
              <span className="font-medium text-sm truncate">
                &quot;{rs.keyword_pattern}&quot;
              </span>
              <ArrowRight className="h-3 w-3 shrink-0 text-muted-foreground" />
              <span className="text-sm truncate">
                <span className="font-mono text-muted-foreground">{rs.suggested_coa_code}</span>{" "}
                {rs.suggested_coa_name}
              </span>
              {rs.bank_account_name && (
                <Badge variant="outline" className="text-[10px] px-1.5 py-0 shrink-0">
                  {rs.bank_account_name}
                </Badge>
              )}
              <span className="text-xs text-muted-foreground shrink-0">
                Corrected {rs.correction_count}x
              </span>
            </div>
            <div className="flex items-center gap-1 shrink-0">
              <Button
                variant="outline"
                size="xs"
                className="text-green-600 hover:text-green-700"
                onClick={() => handleAccept(rs.id)}
                disabled={acceptMutation.isPending}
              >
                <Check className="h-3 w-3" />
                Create Rule
              </Button>
              <Button
                variant="ghost"
                size="xs"
                className="text-muted-foreground"
                onClick={() => handleDismiss(rs.id)}
                disabled={dismissMutation.isPending}
              >
                <X className="h-3 w-3" />
                Dismiss
              </Button>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
