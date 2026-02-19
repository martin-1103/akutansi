import { NavLink } from "react-router-dom"
import { LayoutDashboard, BookOpen, Building2, Settings, ArrowLeftRight, BookText, FileText, BarChart3, LogOut, Upload, History, List, Calendar, Sparkles, Scale, Lock } from "lucide-react"
import {
  Sidebar, SidebarContent, SidebarGroup, SidebarGroupContent, SidebarGroupLabel,
  SidebarMenu, SidebarMenuItem, SidebarMenuButton, SidebarHeader,
  SidebarFooter,
} from "@/components/ui/sidebar"
import { Button } from "@/components/ui/button"
import { useLogout, useMe } from "@/features/auth/useAuth"

const activeNavItems = [
  { href: "/dashboard", label: "Dashboard", icon: LayoutDashboard },
  { href: "/coa", label: "Chart of Accounts", icon: BookOpen },
  { href: "/bank-accounts", label: "Bank Accounts", icon: Building2 },
  { href: "/settings", label: "Settings", icon: Settings },
]

const importNavItems = [
  { href: "/import", label: "Import Mutasi", icon: Upload },
  { href: "/imports", label: "Riwayat Import", icon: History },
  { href: "/staging", label: "Transaksi Bank", icon: List },
]

const workflowNavItems = [
  { href: "/transactions", label: "Transaksi", icon: ArrowLeftRight },
  { href: "/categorization", label: "AI Categorization", icon: Sparkles },
  { href: "/rules", label: "Rules", icon: Settings },
]

const journalNavItems = [
  { href: "/journals", label: "Jurnal", icon: BookText },
  { href: "/ledger", label: "Buku Besar", icon: FileText },
  { href: "/periods", label: "Periode", icon: Calendar },
]

const reconNavItems = [
  { href: "/reconciliation", label: "Rekonsiliasi", icon: Scale },
  { href: "/period-close", label: "Tutup Periode", icon: Lock },
]

const reportNavItems = [
  { href: "/reports", label: "Laporan", icon: BarChart3 },
]

export function AppSidebar() {
  const logout = useLogout()
  const { data: me } = useMe()

  return (
    <Sidebar collapsible="none" className="border-r w-56">
      <SidebarHeader className="px-4 py-4 border-b">
        <span className="font-semibold text-base text-gray-900">GassBooks</span>
      </SidebarHeader>
      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupContent>
            <SidebarMenu>
              {activeNavItems.map((item) => (
                <SidebarMenuItem key={item.href}>
                  <SidebarMenuButton asChild>
                    <NavLink
                      to={item.href}
                      className={({ isActive }) =>
                        isActive ? "font-medium text-gray-900" : "text-gray-600"
                      }
                    >
                      <item.icon className="h-4 w-4" />
                      <span>{item.label}</span>
                    </NavLink>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              ))}

            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
        <SidebarGroup>
          <SidebarGroupLabel>Bank Import</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              {importNavItems.map((item) => (
                <SidebarMenuItem key={item.href}>
                  <SidebarMenuButton asChild>
                    <NavLink
                      to={item.href}
                      className={({ isActive }) =>
                        isActive ? "font-medium text-gray-900" : "text-gray-600"
                      }
                    >
                      <item.icon className="h-4 w-4" />
                      <span>{item.label}</span>
                    </NavLink>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              ))}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
        <SidebarGroup>
          <SidebarGroupLabel>Workflow</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              {workflowNavItems.map((item) => (
                <SidebarMenuItem key={item.href}>
                  <SidebarMenuButton asChild>
                    <NavLink
                      to={item.href}
                      className={({ isActive }) =>
                        isActive ? "font-medium text-gray-900" : "text-gray-600"
                      }
                    >
                      <item.icon className="h-4 w-4" />
                      <span>{item.label}</span>
                    </NavLink>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              ))}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
        <SidebarGroup>
          <SidebarGroupLabel>Akuntansi</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              {journalNavItems.map((item) => (
                <SidebarMenuItem key={item.href}>
                  <SidebarMenuButton asChild>
                    <NavLink
                      to={item.href}
                      className={({ isActive }) =>
                        isActive ? "font-medium text-gray-900" : "text-gray-600"
                      }
                    >
                      <item.icon className="h-4 w-4" />
                      <span>{item.label}</span>
                    </NavLink>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              ))}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
        <SidebarGroup>
          <SidebarGroupLabel>Rekonsiliasi</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              {reconNavItems.map((item) => (
                <SidebarMenuItem key={item.href}>
                  <SidebarMenuButton asChild>
                    <NavLink
                      to={item.href}
                      className={({ isActive }) =>
                        isActive ? "font-medium text-gray-900" : "text-gray-600"
                      }
                    >
                      <item.icon className="h-4 w-4" />
                      <span>{item.label}</span>
                    </NavLink>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              ))}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
        <SidebarGroup>
          <SidebarGroupLabel>Laporan</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              {reportNavItems.map((item) => (
                <SidebarMenuItem key={item.href}>
                  <SidebarMenuButton asChild>
                    <NavLink
                      to={item.href}
                      className={({ isActive }) =>
                        isActive ? "font-medium text-gray-900" : "text-gray-600"
                      }
                    >
                      <item.icon className="h-4 w-4" />
                      <span>{item.label}</span>
                    </NavLink>
                  </SidebarMenuButton>
                </SidebarMenuItem>
              ))}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>
      <SidebarFooter className="border-t px-4 py-3">
        <div className="flex items-center justify-between">
          <span className="text-xs text-gray-500 truncate max-w-[120px]">
            {me?.email ?? ""}
          </span>
          <Button
            variant="ghost"
            size="sm"
            onClick={logout}
            className="h-8 px-2 text-gray-500 hover:text-gray-900"
            title="Keluar"
          >
            <LogOut className="h-4 w-4" />
          </Button>
        </div>
      </SidebarFooter>
    </Sidebar>
  )
}
