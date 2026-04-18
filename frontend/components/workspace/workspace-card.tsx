"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import { AxiosError } from "axios"
import { toast } from "sonner"
import { Skeleton } from "@/components/ui/skeleton"
import { Spinner } from "@/components/ui/spinner"
import { ICON_BY_URN } from "@/lib/workspace-icons"
import { Workspace } from "@/types/workspace"
import { JoinWorkspaceDialog } from "@/components/workspace/join-workspace-dialog"
import client from "@/lib/api"

const BASE_URL = "http://localhost:8082"

export function WorkspaceCard({ workspace, index }: { workspace: Workspace; index: number }) {
  const router = useRouter()
  const [isPrefetching, setIsPrefetching] = useState(false)
  const [showJoinDialog, setShowJoinDialog] = useState(false)

  const isUpload = workspace.metadata.icon_type === "upload" && workspace.metadata.icon_ref.startsWith("http")
  const isPreset = workspace.metadata.icon_type === "preset" && ICON_BY_URN[workspace.metadata.icon_ref]
  const PresetIcon = isPreset ? ICON_BY_URN[workspace.metadata.icon_ref] : undefined
  const bgColor = workspace.metadata.background_color || "#6366f1"
  const categories = workspace.metadata.categories || []

  const handleClick = async () => {
    setIsPrefetching(true)
    try {
      await client.get(BASE_URL + "/workspaces/details/" + workspace.id)
      router.push(`/workspace/${workspace.id}`)
    } catch (err) {
      const axiosErr = err as AxiosError<{ code?: string; message?: string }>
      const code = axiosErr.response?.data?.code
      const message = axiosErr.response?.data?.message || "Something went wrong."

      if (code === "ACCESS_DENIED") {
        setShowJoinDialog(true)
      } else {
        toast.error(message)
      }
    } finally {
      setIsPrefetching(false)
    }
  }

  return (
    <>
      <button
        key={workspace.id}
        onClick={handleClick}
        disabled={isPrefetching}
        className="group relative flex flex-col rounded-3xl bg-card border border-border/80 shadow-sm hover:border-primary/60 transition-all duration-500 animate-fade-in overflow-hidden text-left w-full disabled:opacity-80 disabled:cursor-wait"
      >
        {isPrefetching && (
          <div className="absolute inset-0 z-10 flex items-center justify-center bg-card/60 backdrop-blur-sm rounded-3xl">
            <Spinner className="size-6 text-primary" />
          </div>
        )}

        <div className="relative px-6 pb-6 pt-6 flex-1 flex flex-col bg-card">
          <div className="mb-6">
            <div
              className="h-16 w-16 rounded-2xl overflow-hidden shadow-sm border border-border transition-transform duration-500 flex items-center justify-center"
              style={{ backgroundColor: bgColor }}
            >
              {isUpload ? (
                <img
                  src={workspace.metadata.icon_ref}
                  alt={workspace.name}
                  className="h-full w-full object-cover mix-blend-overlay opacity-90"
                />
              ) : PresetIcon ? (
                <PresetIcon className="h-8 w-8 text-white" />
              ) : (
                <span className="text-2xl font-bold text-white">{workspace.name.charAt(0).toUpperCase()}</span>
              )}
            </div>
          </div>

          <div className="flex-1">
            <h3 className="text-xl font-bold mb-2 text-foreground group-hover:text-primary transition-colors duration-300 tracking-tight">
              {workspace.name}
            </h3>
            <p className="text-sm text-muted-foreground line-clamp-3 leading-relaxed font-light transition-colors duration-300">
              {workspace.metadata.description}
            </p>

            {categories.length > 0 && (
              <div className="mt-4 flex flex-wrap gap-2">
                {categories.slice(0, 3).map((category, idx) => (
                  <span
                    key={idx}
                    className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-muted text-primary border border-primary/20"
                  >
                    {category}
                  </span>
                ))}
                {categories.length > 3 && (
                  <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-muted border border-border text-primary">
                    +{categories.length - 3}
                  </span>
                )}
              </div>
            )}
          </div>

          <div className="mt-6 pt-4 flex items-center justify-between opacity-0 group-hover:opacity-100 transition-opacity duration-300">
            <span className="text-xs font-medium text-primary">Enter workspace</span>
            <div className="h-6 w-6 rounded-full bg-muted flex items-center justify-center">
              <svg width="12" height="12" viewBox="0 0 12 12" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M2.5 6H9.5M9.5 6L6 2.5M9.5 6L6 9.5" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" className="text-primary" />
              </svg>
            </div>
          </div>
        </div>
      </button>

      <JoinWorkspaceDialog
        workspace={workspace}
        open={showJoinDialog}
        onOpenChange={setShowJoinDialog}
      />
    </>
  )
}

export function WorkspaceCardSkeleton() {
  return (
    <div className="relative flex flex-col rounded-3xl bg-card border border-border overflow-hidden p-6 shadow-sm">
      <Skeleton className="h-16 w-16 rounded-2xl mb-6 border border-card" />
      <div className="flex-1 space-y-3">
        <Skeleton className="h-6 w-3/4" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-2/3" />
        <div className="flex gap-2 pt-2">
          <Skeleton className="h-5 w-16 rounded-full" />
          <Skeleton className="h-5 w-12 rounded-full" />
        </div>
      </div>
    </div>
  )
}
