import type { ReactNode } from "react"
import { Sidebar, SidebarContent, SidebarHeader } from "@/components/ui/sidebar"
import { cn } from "@/lib/utils"

interface AppSidebarProps {
  title: string
  icon?: ReactNode
  actions?: ReactNode
  children: ReactNode
  collapsible?: "offcanvas" | "none"
  mobile?: {
    open: boolean
    onOpenChange: (open: boolean) => void
  }
}

export function AppSidebar({
  title,
  icon,
  actions,
  children,
  collapsible = "none",
  mobile,
}: AppSidebarProps) {
  return (
    <Sidebar
      collapsible={collapsible}
      mobile={{ title, ...mobile }}
      className={cn(
        "min-h-0 shrink-0",
        collapsible === "offcanvas" ? "data-[side=left]:left-18" : "border-r border-border",
        mobile && "hidden md:flex",
      )}
    >
      <SidebarHeader className="h-14 shrink-0 flex-row items-center px-5 pb-2 pt-6">
        {icon}
        <h2 className="min-w-0 flex-1 truncate text-base font-bold">{title}</h2>
        {actions}
      </SidebarHeader>
      <SidebarContent className="block px-3 py-4">{children}</SidebarContent>
    </Sidebar>
  )
}
