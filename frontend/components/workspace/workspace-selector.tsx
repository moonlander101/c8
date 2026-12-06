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
  UserCircle2,
  Settings
} from "lucide-react"
import { cn } from "@/lib/utils"
import { Skeleton } from "@/components/ui/skeleton"
import { ICON_BY_URN } from "@/lib/icons"
import { Workspace } from "@/types/workspace"
import { useSetWorkspace, useWorkspace } from "@/contexts/workspace"
import { CollapsibleContent,Collapsible } from "../ui/collapsible"
import { useEffect, useState } from "react"

const workspaceApps = [
  { id: "", name: "Home", icon: Home },
  { id: "chat", name: "Chat", icon: MessageSquare },
  { id: "docs", name: "Docs", icon: FileText },
  { id: "review", name: "Review", icon: GitPullRequest },
  { id: "settings", name: "Settings", icon: Settings },
]

export function WorkspaceSelector({
  workspaces,
  isLoading,
  isError,
}: {
  workspaces: Workspace[]
  isLoading: boolean
  isError: boolean
}) {
  const router = useRouter()
  const pathname = usePathname()
  const workspace = useWorkspace()
  const setWorkspace = useSetWorkspace()
  const [currentApp, setCurrentApp] = useState<string>("")
  const [open, setOpen] = useState<boolean>(false)

  const currentWorkspaceId = pathname.match(/^\/workspace\/([^/]+)/)?.[1] || ""

  const handleWorkspaceChange = (newWorkspaceId: string) => {
    const newWorksapce = workspaces.find((w)=> {
      if (w.id === newWorkspaceId) {
        return w
      }
    })
    if (newWorksapce) {
      setWorkspace(newWorksapce)
    }
    router.push(`/workspace/${newWorkspaceId}`)
  }

  useEffect(()=>{
    if (workspace) {
      setOpen(true)
    } else {
      setOpen(false)
    }
  }, [workspace])

  useEffect(() => {
    const appId = pathname.match(/^\/workspace\/[^/]+\/([^/]+)/)?.[1] || ""
    setCurrentApp(appId)
  }, [pathname])

  const handleAppChange = (appId: string) => {
    setCurrentApp(appId)
    if (appId === "") {
      router.push(`/workspace/${currentWorkspaceId}`)
    } else {
      router.push(`/workspace/${currentWorkspaceId}/${appId}`)
    }
  }

  return (
    <div className="flex w-18 flex-col items-center gap-2 py-4 bg-card border-r border-border z-30 shadow-sm">
      <div className={cn("flex flex-col bg-accent p-1.5 rounded-2xl overflow-visible", open ? "gap-1" : "")}>
        <button
          onClick={() => router.push(`/workspace/profile`)}
          className={cn(
            "relative group flex h-11 w-11 items-center justify-center rounded-xl transition-all duration-200",
            "hover:bg-muted",
            false
              ? "bg-muted text-foreground font-medium"
              : "bg-transparent text-muted-foreground hover:text-foreground"
          )}
          title="User Profile"
        >
          <UserCircle2 className="h-6 w-6" />
        </button>
        <Collapsible open={open}>
          <CollapsibleContent className="flex flex-col gap-1 overflow-hidden duration-[260ms] ease-[cubic-bezier(0.16,1,0.3,1)] data-[state=open]:animate-collapsible-down data-[state=closed]:animate-collapsible-up">
            {workspaceApps.map((app) => {
              const Icon = app.icon
              const isActive = currentApp == app.id

              return (
                <button
                  key={app.id}
                  onClick={() => handleAppChange(app.id)}
                  className={cn(
                    "relative group flex h-11 w-11 items-center justify-center rounded-xl transition-all duration-200",
                    isActive
                      ? "bg-card text-primary font-medium"
                      : "hover:bg-background text-muted-foreground hover:text-primary"
                  )}
                  title={app.name}
                >
                  {isActive && (
                    <div className="absolute -left-2 z-50 h-9 w-1 rounded-r-full bg-foreground" />
                  )}
                  <Icon className={cn("h-6 w-6")} />
                </button>
              )
            })}
          </CollapsibleContent>
        </Collapsible>
      </div>
      <div className="h-px w-8 bg-border my-2" />

      {/* Workspaces Section */}
      <div className="custom-scrollbar flex w-full flex-1 flex-col items-center gap-2 overflow-y-auto py-1 [&>*]:shrink-0">
        {isLoading ? (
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
          workspaces.map((workspace) => {
            const isActive = workspace.id === currentWorkspaceId
            const bgColor = workspace.metadata?.background_color || "#3B82F6"
            const iconRef = workspace.metadata?.icon_ref || ""
            const isUpload = iconRef.startsWith("http")
            const PresetIcon = !isUpload ? ICON_BY_URN[iconRef] : undefined

            return (
              <div key={workspace.id} className="relative flex w-full items-center justify-center">
                {isActive && (
                  <div className="absolute left-0 h-10 w-1 rounded-r-full bg-foreground" />
                )}
                <button
                  onClick={() => handleWorkspaceChange(workspace.id)}
                  className={cn(
                    "relative group flex h-12 w-12 items-center justify-center rounded-[20px] transition-all duration-300",
                    "hover:rounded-2xl active:scale-95",
                    isActive ? "rounded-2xl shadow-sm" : ""
                  )}
                  title={workspace.name}
                >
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
              </div>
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
            ()=>{
              setWorkspace(null)
              setCurrentApp("")
              router.push("/workspace/")
            }
          }
        >
          <Plus className="h-6 w-6 text-muted-foreground group-hover:text-foreground transition-colors" />
        </button>
      </div>
    </div>
  )
}
