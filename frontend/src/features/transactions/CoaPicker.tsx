import { useState, useMemo } from "react"
import { CheckIcon, ChevronsUpDown, ChevronRight, ChevronDown } from "lucide-react"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
import {
  Command,
  CommandInput,
  CommandList,
  CommandEmpty,
  CommandGroup,
  CommandItem,
} from "@/components/ui/command"
import { useCoaTree, type Account } from "@/features/coa/useCoa"

interface CoaPickerProps {
  value: number | null
  onSelect: (accountId: number, accountCode: string, accountName: string) => void
  placeholder?: string
}

type PickerMode = "search" | "tree"

export function CoaPicker({
  value,
  onSelect,
  placeholder = "Pilih akun...",
}: CoaPickerProps) {
  const [open, setOpen] = useState(false)
  const [mode, setMode] = useState<PickerMode>("search")
  const { data: accounts = [] } = useCoaTree()

  const leafAccounts = useMemo(
    () => accounts.filter((a) => a.is_leaf && a.is_active),
    [accounts],
  )

  const selectedAccount = useMemo(
    () => accounts.find((a) => a.id === value),
    [accounts, value],
  )

  const handleSelect = (account: Account) => {
    onSelect(account.id, account.code, account.name)
    setOpen(false)
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          role="combobox"
          aria-expanded={open}
          className="w-full justify-between font-normal"
        >
          <span className="truncate">
            {selectedAccount
              ? `${selectedAccount.code} - ${selectedAccount.name}`
              : placeholder}
          </span>
          <ChevronsUpDown className="ml-2 h-4 w-4 shrink-0 opacity-50" />
        </Button>
      </PopoverTrigger>
      <PopoverContent className="min-w-[320px] p-0" align="start">
        {/* Mode toggle bar */}
        <div className="flex border-b">
          <button
            type="button"
            className={cn(
              "flex-1 px-3 py-2 text-sm font-medium transition-colors",
              mode === "search"
                ? "bg-accent text-accent-foreground"
                : "text-muted-foreground hover:text-foreground",
            )}
            onClick={() => setMode("search")}
          >
            Cari
          </button>
          <button
            type="button"
            className={cn(
              "flex-1 px-3 py-2 text-sm font-medium transition-colors",
              mode === "tree"
                ? "bg-accent text-accent-foreground"
                : "text-muted-foreground hover:text-foreground",
            )}
            onClick={() => setMode("tree")}
          >
            Pohon
          </button>
        </div>

        {mode === "search" ? (
          <SearchMode
            leafAccounts={leafAccounts}
            value={value}
            onSelect={handleSelect}
          />
        ) : (
          <TreeMode
            accounts={accounts}
            value={value}
            onSelect={handleSelect}
          />
        )}
      </PopoverContent>
    </Popover>
  )
}

/* ---- Mode 1: Cari (search/combobox) ---- */
function SearchMode({
  leafAccounts,
  value,
  onSelect,
}: {
  leafAccounts: Account[]
  value: number | null
  onSelect: (account: Account) => void
}) {
  return (
    <Command>
      <CommandInput placeholder="Cari kode atau nama akun..." />
      <CommandList>
        <CommandEmpty>Tidak ada akun ditemukan.</CommandEmpty>
        <CommandGroup>
          {leafAccounts.map((account) => (
            <CommandItem
              key={account.id}
              value={`${account.code} - ${account.name}`}
              onSelect={() => onSelect(account)}
            >
              <CheckIcon
                className={cn(
                  "mr-2 h-4 w-4",
                  value === account.id ? "opacity-100" : "opacity-0",
                )}
              />
              <span className="font-mono text-xs mr-2">{account.code}</span>
              <span>{account.name}</span>
            </CommandItem>
          ))}
        </CommandGroup>
      </CommandList>
    </Command>
  )
}

/* ---- Mode 2: Pohon (tree browser) ---- */

interface TreeNode extends Account {
  children: TreeNode[]
}

function buildTree(accounts: Account[]): TreeNode[] {
  const map = new Map<number, TreeNode>()
  const roots: TreeNode[] = []

  // Create nodes
  for (const a of accounts) {
    map.set(a.id, { ...a, children: [] })
  }

  // Build hierarchy
  for (const a of accounts) {
    const node = map.get(a.id)!
    if (a.parent_id && map.has(a.parent_id)) {
      map.get(a.parent_id)!.children.push(node)
    } else {
      roots.push(node)
    }
  }

  return roots
}

function TreeMode({
  accounts,
  value,
  onSelect,
}: {
  accounts: Account[]
  value: number | null
  onSelect: (account: Account) => void
}) {
  const tree = useMemo(() => buildTree(accounts), [accounts])

  return (
    <div className="max-h-[300px] overflow-y-auto p-1">
      {tree.map((node) => (
        <TreeNodeItem
          key={node.id}
          node={node}
          depth={0}
          value={value}
          onSelect={onSelect}
        />
      ))}
    </div>
  )
}

function TreeNodeItem({
  node,
  depth,
  value,
  onSelect,
}: {
  node: TreeNode
  depth: number
  value: number | null
  onSelect: (account: Account) => void
}) {
  const [expanded, setExpanded] = useState(true)
  const isParent = node.children.length > 0
  const isSelectable = node.is_leaf && node.is_active
  const paddingLeft = depth * 16

  if (isParent) {
    return (
      <div>
        <button
          type="button"
          className="flex w-full items-center gap-1 rounded-sm px-2 py-1.5 text-sm text-muted-foreground italic hover:bg-accent/50"
          style={{ paddingLeft }}
          onClick={() => setExpanded(!expanded)}
        >
          {expanded ? (
            <ChevronDown className="h-3.5 w-3.5 shrink-0" />
          ) : (
            <ChevronRight className="h-3.5 w-3.5 shrink-0" />
          )}
          <span className="font-mono text-xs mr-1">{node.code}</span>
          <span>{node.name}</span>
        </button>
        {expanded &&
          node.children.map((child) => (
            <TreeNodeItem
              key={child.id}
              node={child}
              depth={depth + 1}
              value={value}
              onSelect={onSelect}
            />
          ))}
      </div>
    )
  }

  if (!isSelectable) return null

  return (
    <button
      type="button"
      className={cn(
        "flex w-full items-center gap-1 rounded-sm px-2 py-1.5 text-sm hover:bg-accent hover:text-accent-foreground",
        value === node.id && "bg-accent text-accent-foreground",
      )}
      style={{ paddingLeft: paddingLeft + 20 }}
      onClick={() => onSelect(node)}
    >
      <CheckIcon
        className={cn(
          "h-3.5 w-3.5 shrink-0",
          value === node.id ? "opacity-100" : "opacity-0",
        )}
      />
      <span className="font-mono text-xs mr-1">{node.code}</span>
      <span>{node.name}</span>
    </button>
  )
}
