"use client"

import * as React from "react"
import { usePathname } from "next/navigation"
import { WorkspaceSelector } from "@/components/workspace/workspace-selector"
import { SidebarProvider } from "@/components/ui/sidebar"
import { useAuth } from "@/hooks/use-auth"
import { useFetchUserWorkspaces } from "@/repositories/workspace.repository"
import { WorkspaceProvider } from "@/contexts/workspace"
import { WorkspaceLayoutSkeleton } from "@/components/workspace/workspace-layout-skeleton"

export default function WorkspaceLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const pathname = usePathname()
  const { userId } = useAuth()
  const { data: workspaces, isLoading, isError } = useFetchUserWorkspaces(userId)

  const currentWorkspaceId = pathname.match(/^\/workspace\/([^/]+)/)?.[1] || ""
  const currentWorkspace = workspaces?.find((w) => w.id === currentWorkspaceId) ?? null

  if (isLoading) {
    return <WorkspaceLayoutSkeleton />
  }

  return (
    <WorkspaceProvider workspace={currentWorkspace}>
      <SidebarProvider className="min-w-0 overflow-hidden">
        <div className="flex h-screen w-screen min-w-0 max-w-full overflow-hidden">
          <WorkspaceSelector
            workspaces={workspaces ?? []}
            isLoading={isLoading}
            isError={isError}
          />
          <div className="relative flex min-h-0 min-w-0 max-w-full flex-1 overflow-hidden">
            {children}
          </div>
        </div>
      </SidebarProvider>
    </WorkspaceProvider>
  )
}
