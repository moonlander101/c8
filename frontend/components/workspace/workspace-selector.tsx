"use client"

import * as React from "react"
import { useRouter, usePathname } from "next/navigation"
import {
  Building2,
  Briefcase,
  Sparkles,
  Plus,
  Globe,
  Home,
  MessageSquare,
  FileText,
  GitPullRequest,
} from "lucide-react"
import { cn } from "@/lib/utils"

const workspaces = [
  {
    id: "default",
    name: "Default Workspace",
    icon: Building2,
    color: "bg-blue-500",
    apps: ["chat", "docs", "review"],
  },
  {
    id: "work",
    name: "Work Projects",
    icon: Briefcase,
    color: "bg-emerald-500",
    apps: ["chat", "docs", "review"],
  },
  {
    id: "personal",
    name: "Personal",
    icon: Sparkles,
    color: "bg-purple-500",
    apps: ["chat", "docs"],
  },
  {
    id: "startup",
    name: "Startup Inc.",
    icon: Globe,
    color: "bg-orange-500",
    apps: ["chat", "docs", "review"],
  },
]

const workspaceApps = [
  { id: "chat", name: "Chat", icon: MessageSquare },
  { id: "docs", name: "Docs", icon: FileText },
  { id: "review", name: "Review", icon: GitPullRequest },
]

export function WorkspaceSelector() {
  const router = useRouter()
  const pathname = usePathname()

  const currentWorkspaceId = pathname.match(/^\/workspace\/([^/]+)/)?.[1] || "default"

  const handleWorkspaceChange = (newWorkspaceId: string) => {
    const currentPath = pathname.replace(/^\/workspace\/[^/]+/, '')
    router.push(`/workspace/${newWorkspaceId}${currentPath}`)
  }

  const handleAppChange = (appId: string) => {
    router.push(`/workspace/${currentWorkspaceId}/${appId}`)
  }

  const isWorkspaceHome = pathname === `/workspace/${currentWorkspaceId}`

  return (
    <div className="flex w-18 flex-col items-center gap-2 py-3 bg-background border-r border-border z-30">
      <button
        onClick={() => router.push(`/workspace/${currentWorkspaceId}`)}
        className={cn(
          "relative flex h-12 w-12 items-center justify-center rounded-3xl transition-all duration-200",
          "hover:rounded-2xl active:scale-95",
          "bg-background shadow-sm",
          isWorkspaceHome && "rounded-2xl ring-2 ring-primary/40"
        )}
        title="Workspace Home"
      >
        <Home className="h-7 w-7 text-foreground" />
      </button>

      <div className="h-1 w-8 rounded-full bg-border" />

      {workspaceApps.map((app) => {
        const Icon = app.icon
        const isActive = pathname.includes(`/${app.id}`)

        return (
          <button
            key={app.id}
            onClick={() => handleAppChange(app.id)}
            className={cn(
              "relative group flex h-11 w-11 items-center justify-center rounded-2xl border transition-all duration-200",
              "hover:bg-muted-foreground/10 active:scale-95",
              isActive
                ? "border-primary/40 bg-primary/10 text-primary"
                : "border-border bg-background text-muted-foreground hover:text-foreground"
            )}
            title={app.name}
          >
            <Icon className="h-5 w-5" />
          </button>
        )
      })}

      <div className="h-1 w-8 rounded-full bg-border" />

      {workspaces.map((workspace) => {
        const isActive = workspace.id === currentWorkspaceId
        const Icon = workspace.icon

        return (
          <button
            key={workspace.id}
            onClick={() => handleWorkspaceChange(workspace.id)}
            className={cn(
              "relative group flex h-12 w-12 items-center justify-center rounded-3xl transition-all duration-200",
              "hover:rounded-2xl hover:bg-muted-foreground/10 active:scale-95",
              isActive && "rounded-2xl"
            )}
            title={workspace.name}
          >
            {isActive && (
              <div className="absolute -left-3 h-10 w-1 rounded-r-full bg-foreground" />
            )}
            <div
              className={cn(
                "flex h-12 w-12 items-center justify-center rounded-3xl transition-all duration-200",
                workspace.color,
                "group-hover:rounded-2xl",
                isActive && "rounded-2xl"
              )}
            >
              <Icon className="h-7 w-7 text-white" />
            </div>
          </button>
        )
      })}

      <div className="h-1 w-8 rounded-full bg-border" />

      <button
        className={cn(
          "relative group flex h-12 w-12 items-center justify-center rounded-3xl transition-all duration-200",
          "hover:rounded-2xl hover:bg-muted-foreground/10 active:scale-95",
          "border-2 border-dashed border-foreground/20 hover:border-foreground/40"
        )}
        title="Add Workspace"
      >
        <Plus className="h-6 w-6 text-foreground/50 group-hover:text-foreground transition-colors" />
      </button>

      <div className="flex-1" />
    </div>
  )
}
