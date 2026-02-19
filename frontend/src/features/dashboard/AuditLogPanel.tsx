import { useState, useRef, useEffect, useCallback } from "react"
import type { AuditLogFilters, AuditLogEntry } from "./useDashboard"
import { useAuditLog } from "./useDashboard"
import { Skeleton } from "@/components/ui/skeleton"
import { formatDistanceToNow } from "date-fns"
import { id } from "date-fns/locale/id"

function EntryRow({ entry }: { entry: AuditLogEntry }) {
  const [expanded, setExpanded] = useState(false)
  const timeAgo = formatDistanceToNow(new Date(entry.created_at), {
    addSuffix: true,
    locale: id,
  })

  return (
    <div
      className="border-b last:border-b-0 cursor-pointer hover:bg-gray-50 transition-colors"
      onClick={() => setExpanded(!expanded)}
    >
      <div className="flex items-start justify-between px-3 py-2 gap-2">
        <div className="flex-1 min-w-0">
          <p className="text-sm text-gray-700 truncate">
            <span className="font-medium text-gray-500 text-xs uppercase mr-1">
              {entry.user_email?.split("@")[0] ?? "sistem"}
            </span>
            {" \u2014 "}
            {entry.summary}
          </p>
        </div>
        <span className="text-xs text-gray-400 whitespace-nowrap flex-shrink-0">
          {timeAgo}
        </span>
      </div>
      {expanded && (
        <div className="px-3 pb-3">
          <div className="bg-gray-50 rounded p-3 text-sm text-gray-700">
            {/* Narrative: human-readable sentence from backend, not raw JSON */}
            {entry.narrative || entry.summary}
          </div>
        </div>
      )}
    </div>
  )
}

export function AuditLogPanel() {
  const [filters, setFilters] = useState<AuditLogFilters>({})
  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage } =
    useAuditLog(filters)

  // Infinite scroll: observe sentinel div
  const sentinelRef = useRef<HTMLDivElement>(null)
  const fetchNext = useCallback(() => {
    if (hasNextPage && !isFetchingNextPage) fetchNextPage()
  }, [hasNextPage, isFetchingNextPage, fetchNextPage])

  useEffect(() => {
    const el = sentinelRef.current
    if (!el) return
    const obs = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) fetchNext()
      },
      { threshold: 0.1 },
    )
    obs.observe(el)
    return () => obs.disconnect()
  }, [fetchNext])

  const allEntries = data?.pages.flatMap((p) => p.entries) ?? []

  return (
    <div className="flex flex-col h-full">
      {/* Filter bar */}
      <div className="flex items-center gap-2 px-3 py-2 border-b bg-gray-50 flex-shrink-0">
        <select
          value={filters.operation ?? ""}
          onChange={(e) =>
            setFilters((f) => ({
              ...f,
              operation: e.target.value || undefined,
            }))
          }
          className="text-xs border rounded px-2 py-1 bg-white text-gray-600 focus:outline-none"
        >
          <option value="">Semua Operasi</option>
          <option value="INSERT">INSERT</option>
          <option value="UPDATE">UPDATE</option>
          <option value="DELETE">DELETE</option>
        </select>
        <input
          type="date"
          value={filters.start_date ?? ""}
          onChange={(e) =>
            setFilters((f) => ({
              ...f,
              start_date: e.target.value || undefined,
            }))
          }
          className="text-xs border rounded px-2 py-1 focus:outline-none"
          placeholder="Dari"
        />
        <input
          type="date"
          value={filters.end_date ?? ""}
          onChange={(e) =>
            setFilters((f) => ({
              ...f,
              end_date: e.target.value || undefined,
            }))
          }
          className="text-xs border rounded px-2 py-1 focus:outline-none"
          placeholder="s/d"
        />
      </div>

      {/* Entry list */}
      <div className="flex-1 overflow-y-auto">
        {isLoading ? (
          <div className="space-y-2 p-3">
            {Array.from({ length: 6 }).map((_, i) => (
              <Skeleton key={i} className="h-8 w-full rounded" />
            ))}
          </div>
        ) : allEntries.length === 0 ? (
          <div className="flex items-center justify-center h-32 text-sm text-gray-400">
            Belum ada aktivitas tercatat.
          </div>
        ) : (
          <div>
            {allEntries.map((entry) => (
              <EntryRow key={entry.id} entry={entry} />
            ))}
            {/* Infinite scroll sentinel -- always rendered after list items */}
            <div ref={sentinelRef} className="h-4" />
            {isFetchingNextPage && (
              <div className="p-2 text-xs text-center text-gray-400">
                Memuat lagi...
              </div>
            )}
            {!hasNextPage && allEntries.length > 0 && (
              <div className="p-2 text-xs text-center text-gray-300">
                Tidak ada entri lagi.
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  )
}
