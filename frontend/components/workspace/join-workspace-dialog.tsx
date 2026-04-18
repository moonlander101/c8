"use client"

import { LockIcon, ShieldCheckIcon, UsersIcon, XIcon, Loader2Icon } from "lucide-react"
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Button } from "@/components/ui/button"
import { ICON_BY_URN } from "@/lib/workspace-icons"
import { Workspace } from "@/types/workspace"
import { toast } from "sonner"
import { useJoinWorkspace } from "@/repositories/workspace.repository"
import { useRouter } from "next/navigation"

interface JoinWorkspaceDialogProps {
  workspace: Workspace
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function JoinWorkspaceDialog({
  workspace,
  open,
  onOpenChange,
}: JoinWorkspaceDialogProps) {
  const router = useRouter();

  const bgColor = workspace.metadata.background_color || "#6366f1"
  const iconRef = workspace.metadata.icon_ref || ""
  const isUpload =
    workspace.metadata.icon_type === "upload" && iconRef.startsWith("http")
  const isPreset =
    workspace.metadata.icon_type === "preset" && ICON_BY_URN[iconRef]
  const PresetIcon = isPreset ? ICON_BY_URN[iconRef] : undefined
  const categories = workspace.metadata.categories || []

  const { mutate: joinWorkspace, isPending } = useJoinWorkspace()

  const handleJoinRequest = () => {
    joinWorkspace(workspace.id, {
      onSuccess: () => {
        toast.success("Joined workspace!", {
          description: `You have successfully joined "${workspace.name}".`,
        })
        onOpenChange(false)
        router.push(`/workspace/${workspace.id}`)
      },
      onError: (err) => {
        const apiError = err as { code?: string; message?: string }
        toast.error(apiError.message || "Failed to join workspace")
      },
    })
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className="sm:max-w-110 p-0 overflow-hidden border-0 bg-card shadow-2xl rounded-3xl gap-0"
        showCloseButton={false}
      >
        <div className="relative h-44 overflow-hidden">
          <div
            className="absolute inset-0"
            style={{
              background: `linear-gradient(155deg, ${bgColor}f0 0%, ${bgColor}aa 30%, ${bgColor}44 60%, transparent 100%)`,
            }}
          />
          <div
            className="absolute -top-8 -right-8 size-36 rounded-full opacity-[0.12]"
            style={{ backgroundColor: bgColor }}
          />
          <div
            className="absolute top-20 -left-4 size-20 rounded-full opacity-[0.08]"
            style={{ backgroundColor: bgColor }}
          />
          <div
            className="absolute bottom-3 right-16 size-12 rounded-full opacity-[0.06]"
            style={{ backgroundColor: bgColor }}
          />
          <div
            className="absolute top-8 right-24 size-4 rounded-full opacity-[0.15]"
            style={{ backgroundColor: bgColor }}
          />
          <div className="absolute inset-0 opacity-[0.015]" style={{
            backgroundImage: `radial-gradient(circle at 1px 1px, currentColor 1px, transparent 0)`,
            backgroundSize: "20px 20px",
          }} />
          <DialogClose asChild>
            <button className="absolute top-3 right-3 flex size-7 items-center justify-center rounded-full bg-white/10 backdrop-blur-sm text-white/60 hover:text-white/90 hover:bg-white/20 transition-colors z-10">
              <XIcon className="size-3.5" />
              <span className="sr-only">Close</span>
            </button>
          </DialogClose>
        </div>

        <div className="relative -mt-16 flex justify-center z-10">
          <div className="relative">
            <div
              className="absolute inset-[-10px] rounded-3xl opacity-20 blur-2xl"
              style={{ backgroundColor: bgColor }}
            />
            <div
              className="relative flex size-[5.5rem] items-center justify-center rounded-2xl shadow-xl ring-4 ring-card z-10 overflow-hidden"
              style={{ backgroundColor: bgColor }}
            >
              {isUpload ? (
                <img
                  src={iconRef}
                  alt={workspace.name}
                  className="h-full w-full object-cover"
                />
              ) : PresetIcon ? (
                <PresetIcon className="size-9 text-white/90" />
              ) : (
                <span className="text-3xl font-bold text-white/90 tracking-tight">
                  {workspace.name.charAt(0).toUpperCase()}
                </span>
              )}
            </div>
            <div className="absolute -bottom-1 -right-1 flex size-6 items-center justify-center rounded-full bg-card border border-border shadow-lg z-20">
              <LockIcon className="size-3 text-muted-foreground" />
            </div>
          </div>
        </div>

        <div className="relative px-8 pt-5 pb-2 flex flex-col items-center text-center">
          <DialogHeader className="p-0 mb-1 space-y-1.5 items-center">
            <DialogTitle className="text-[1.35rem] font-semibold tracking-tight leading-snug">
              {workspace.name}
            </DialogTitle>
            {workspace.metadata.description && (
              <DialogDescription className="text-[0.82rem] leading-relaxed text-muted-foreground max-w-[92%] mx-auto">
                {workspace.metadata.description}
              </DialogDescription>
            )}
          </DialogHeader>

          <div className="flex items-center gap-3 w-full my-5">
            <div className="flex-1 h-px bg-gradient-to-r from-transparent via-border to-transparent" />
            <ShieldCheckIcon className="size-3.5 text-muted-foreground/40" />
            <div className="flex-1 h-px bg-gradient-to-r from-transparent via-border to-transparent" />
          </div>

          <div className="w-full rounded-2xl border border-dashed border-border/80 bg-muted/15 p-4 text-center">
            <p className="text-sm leading-relaxed text-muted-foreground">
              This is a{" "}
              <span className="font-medium text-foreground/90">
                private workspace
              </span>
              . Send a request and the owner will review your access.
            </p>
            {categories.length > 0 && (
              <div className="flex flex-wrap justify-center gap-1.5 mt-3 pt-3 border-t border-border/40">
                {categories.slice(0, 4).map((category, idx) => (
                  <span
                    key={idx}
                    className="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-medium bg-background/80 text-muted-foreground border border-border/50"
                  >
                    {category}
                  </span>
                ))}
              </div>
            )}
          </div>
        </div>

        <div className="px-8 pb-8 pt-4 flex gap-3">
          <Button
            variant="outline"
            className="flex-1 rounded-xl h-10 bg-transparent"
            onClick={() => onOpenChange(false)}
            disabled={isPending}
          >
            Cancel
          </Button>
          <Button
            className="flex-1 rounded-xl h-10 shadow-md transition-all duration-200 hover:shadow-lg hover:brightness-110 border-0"
            style={{ backgroundColor: bgColor, color: "#fff" }}
            onClick={handleJoinRequest}
            disabled={isPending}
          >
            {isPending ? (
              <Loader2Icon className="size-4 mr-1.5 animate-spin" />
            ) : (
              <UsersIcon className="size-4 mr-1.5" />
            )}
            {isPending ? "Joining..." : "Join Workspace"}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  )
}
