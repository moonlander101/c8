"use client"

import * as React from "react"
import { useRouter, usePathname } from "next/navigation"
import {
  Plus,
  Home,
  MessageSquare,
  FileText,
  GitPullRequest,
  AlertCircle,
} from "lucide-react"
import { cn } from "@/lib/utils"
import { useAuth } from "@/hooks/use-auth"
import { useFetchUserWorkspaces } from "@/repositories/workspace.repository"
import { Skeleton } from "@/components/ui/skeleton"
import { ICON_BY_URN } from "@/lib/workspace-icons"

const workspaceApps = [
  { id: "chat", name: "Chat", icon: MessageSquare },
  { id: "docs", name: "Docs", icon: FileText },
  { id: "review", name: "Review", icon: GitPullRequest },
]

export function WorkspaceSelector() {
  const router = useRouter()
  const pathname = usePathname()
  const { userId } = useAuth()
  const { data: workspacesData, isLoading: workspacesLoading, isError } = useFetchUserWorkspaces(userId)

  const currentWorkspaceId = pathname.match(/^\/workspace\/([^/]+)/)?.[1] || "default"

  const handleWorkspaceChange = (newWorkspaceId: string) => {
    const currentPath = pathname.replace(/^\/workspace\/[^/]+/, '')
    router.push(`/workspace/${newWorkspaceId}${currentPath}`)
  }

  const handleAppChange = (appId: string) => {
    router.push(`/workspace/${currentWorkspaceId}/${appId}`)
  }

  // It's the workspace home if there's no specific app path appended after the workspace ID
  const isWorkspaceHome = pathname === `/workspace/${currentWorkspaceId}` || pathname === `/workspace/${currentWorkspaceId}/`

  return (
    <div className="flex w-18 flex-col items-center gap-2 py-4 bg-card border-r border-border z-30 shadow-sm">
      <div className="flex flex-col gap-2 bg-accent/40 p-1.5 rounded-2xl">
        <button
          onClick={() => router.push(`/workspace/${currentWorkspaceId}`)}
          className={cn(
            "relative group flex h-11 w-11 items-center justify-center rounded-xl transition-all duration-200",
            "hover:bg-muted",
            isWorkspaceHome
              ? "bg-muted text-foreground font-medium"
              : "bg-transparent text-muted-foreground hover:text-foreground"
          )}
          title="Workspace Home"
        >
          {isWorkspaceHome && (
            <div className="absolute -left-3.5 h-9 w-1 rounded-r-full bg-primary" />
          )}
          <Home className="h-6 w-6" />
        </button>

        {workspaceApps.map((app) => {
          const Icon = app.icon
          const isActive = pathname.includes(`/${app.id}`)

          return (
            <button
              key={app.id}
              onClick={() => handleAppChange(app.id)}
              className={cn(
                "relative group flex h-11 w-11 items-center justify-center rounded-xl transition-all duration-200",
                "hover:bg-muted",
                isActive
                  ? "bg-muted text-foreground font-medium"
                  : "bg-transparent text-muted-foreground hover:text-foreground"
              )}
              title={app.name}
            >
               {isActive && (
                <div className="absolute -left-3.5 h-9 w-1 rounded-r-full bg-primary" />
              )}
              <Icon className={cn("h-6 w-6")} />
            </button>
          )
        })}
      </div>

      <div className="h-px w-8 bg-border my-2" />

      {/* Workspaces Section */}
      <div className="flex flex-col gap-2 flex-1 overflow-y-auto no-scrollbar py-1 w-full items-center">
        {workspacesLoading ? (
          <>
            {[1, 2, 3].map((i) => (
              <Skeleton key={i} className="h-12 w-12 rounded-[20px]" />
            ))}
          </>
        ) : isError ? (
          <div className="flex items-center justify-center h-12 w-12 text-destructive/60" title="Failed to load workspaces">
            <AlertCircle className="h-5 w-5" />
          </div>
        ) : (
          workspacesData?.map((workspace) => {
            const isActive = workspace.id === currentWorkspaceId
            const bgColor = workspace.metadata?.background_color || "#3B82F6"
            const iconRef = workspace.metadata?.icon_ref || ""
            const isUpload = iconRef.startsWith("http")
            const PresetIcon = !isUpload ? ICON_BY_URN[iconRef] : undefined

            return (
              <button
                key={workspace.id}
                onClick={() => handleWorkspaceChange(workspace.id)}
                className={cn(
                  "relative group flex h-12 w-12 items-center justify-center rounded-[20px] transition-all duration-300",
                  "hover:rounded-2xl active:scale-95",
                  isActive ? "rounded-2xl shadow-sm" : ""
                )}
                title={workspace.name}
              >
                {isActive && (
                  <div className="absolute -left-3 h-10 w-1 rounded-r-full bg-foreground" />
                )}
                <div
                  className={cn(
                    "flex h-12 w-12 items-center justify-center rounded-[20px] transition-all duration-300",
                    "group-hover:rounded-2xl overflow-hidden",
                    isActive ? "rounded-2xl shadow-inner opacity-100" : "opacity-80 group-hover:opacity-100"
                  )}
                  style={{ backgroundColor: bgColor }}
                >
                  {isUpload ? (
                    <img src={iconRef} alt={workspace.name} className="w-full h-full object-cover" />
                  ) : PresetIcon ? (
                    <PresetIcon className="h-6 w-6 text-white" />
                  ) : (
                    <span className="text-lg font-semibold text-white">{workspace.name.charAt(0).toUpperCase()}</span>
                  )}
                </div>
              </button>
            )
          })
        )}

        <button
          className={cn(
            "relative group flex h-12 w-12 items-center justify-center rounded-[20px] transition-all duration-300 mt-2",
            "hover:rounded-2xl hover:bg-muted active:scale-95",
            "border border-dashed border-border hover:border-foreground/30 bg-card/50"
          )}
          title="Add Workspace"
          onClick={
            ()=>{router.push("/workspace/create")}
          }
        >
          <Plus className="h-6 w-6 text-muted-foreground group-hover:text-foreground transition-colors" />
        </button>
      </div>
    </div>
  )
}
