import { useState, useCallback, type ReactNode } from "react"
import { ChevronRight, Plus } from "lucide-react"
import { cn } from "@/lib/utils"
import { type Account } from "./useCoa"

interface CoaTreeProps {
  accounts: Account[]
  onSelectAccount: (account: Account) => void
  onAddChild: (parent: Account) => void
}

interface TreeNodeProps {
  account: Account
  children: ReactNode
  onSelect: (account: Account) => void
  onAddChild: (parent: Account) => void
  hasChildren: boolean
}

function TreeNode({
  account,
  children,
  onSelect,
  onAddChild,
  hasChildren,
}: TreeNodeProps) {
  const [expanded, setExpanded] = useState(true)

  return (
    <li>
      <div
        className={cn(
          "group flex items-center gap-1 py-1 px-2 rounded-md cursor-pointer hover:bg-accent text-sm",
          !account.is_active && "opacity-50",
        )}
        onClick={() => onSelect(account)}
      >
        {hasChildren ? (
          <button
            onClick={(e) => {
              e.stopPropagation()
              setExpanded(!expanded)
            }}
            className="p-0.5 rounded hover:bg-muted shrink-0"
          >
            <ChevronRight
              className={cn(
                "h-3.5 w-3.5 text-muted-foreground transition-transform",
                expanded && "rotate-90",
              )}
            />
          </button>
        ) : (
          <span className="w-[18px] shrink-0" />
        )}

        <span className="font-mono text-xs text-muted-foreground mr-1.5">
          {account.code}
        </span>
        <span className={cn("truncate", !account.is_active && "line-through")}>
          {account.name}
        </span>

        {account.is_active && account.depth < 3 && (
          <button
            onClick={(e) => {
              e.stopPropagation()
              onAddChild(account)
            }}
            className="ml-auto opacity-0 group-hover:opacity-100 p-0.5 rounded hover:bg-muted transition-opacity shrink-0"
            title={`Tambah sub-akun dari ${account.code}`}
          >
            <Plus className="h-3.5 w-3.5 text-muted-foreground" />
          </button>
        )}
      </div>

      {hasChildren && expanded && (
        <ul className="ml-4 border-l border-border pl-1">{children}</ul>
      )}
    </li>
  )
}

export function CoaTree({
  accounts,
  onSelectAccount,
  onAddChild,
}: CoaTreeProps) {
  const childrenMap = new Map<number | null, Account[]>()
  for (const account of accounts) {
    const key = account.parent_id
    const list = childrenMap.get(key) ?? []
    list.push(account)
    childrenMap.set(key, list)
  }

  // Sort each group by code
  for (const [, list] of childrenMap) {
    list.sort((a, b) => a.code.localeCompare(b.code))
  }

  const renderNodes = useCallback(
    (parentId: number | null): ReactNode => {
      const nodes = childrenMap.get(parentId)
      if (!nodes) return null

      return nodes.map((account) => {
        const hasChildren = childrenMap.has(account.id)
        return (
          <TreeNode
            key={account.id}
            account={account}
            onSelect={onSelectAccount}
            onAddChild={onAddChild}
            hasChildren={hasChildren}
          >
            {hasChildren ? renderNodes(account.id) : null}
          </TreeNode>
        )
      })
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [accounts, onSelectAccount, onAddChild],
  )

  return (
    <ul className="space-y-0.5" role="tree">
      {renderNodes(null)}
    </ul>
  )
}
