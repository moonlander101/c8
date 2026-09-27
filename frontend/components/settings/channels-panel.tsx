"use client"

import { useState } from "react"
import {
  Hash,
  FolderPlus,
  Loader2,
  MessageSquare,
  Pencil,
  Plus,
  Trash2,
  Volume2,
} from "lucide-react"
import { toast } from "sonner"
import { cn } from "@/lib/utils"
import { useWorkspace } from "@/contexts/workspace"
import { useCreateCategory, useFetchCategories } from "@/repositories/chat.repository"
import { CreateChannelDialog } from "@/components/settings/create-channel-dialog"
import { ICON_BY_URN, PRESET_ICONS } from "@/lib/icons"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import type { Category } from "@/types/chat"

export function ChannelsPanel() {
  const workspace = useWorkspace()
  const { data: categories = [], isLoading, isError } = useFetchCategories(workspace?.id ?? null)
  const { mutate: createCategory, isPending: isCreatingCategory } = useCreateCategory()

  const [categoryDialogOpen, setCategoryDialogOpen] = useState(false)
  const [categoryName, setCategoryName] = useState("")
  const [categoryIcon, setCategoryIcon] = useState(PRESET_ICONS[0].urn)
  const [selectedCategory, setSelectedCategory] = useState<Pick<Category, "id" | "name"> | null>(null)

  const resetCategoryForm = () => {
    setCategoryName("")
    setCategoryIcon(PRESET_ICONS[0].urn)
  }

  const handleCreateCategory = () => {
    const trimmed = categoryName.trim()
    if (!trimmed) {
      toast.error("Please provide a category name.")
      return
    }
    createCategory(
      { serverId: workspace!.id, name: trimmed, icon: categoryIcon },
      {
        onSuccess: () => {
          toast.success(`Category "${trimmed}" created.`)
          setCategoryDialogOpen(false)
          resetCategoryForm()
        },
        onError: (err) => {
          const apiError = err as { code?: string; message?: string }
          toast.error(apiError.message || "Failed to create category")
        },
      },
    )
  }

  const handleStub = (action: string) => {
    toast.info(`${action} is not available yet.`)
  }

  return (
    <section aria-labelledby="channels-settings-title" className="mx-auto w-full max-w-4xl px-5 py-8 sm:px-8 sm:py-12 lg:px-12 lg:py-16">
      <div className="mb-10 flex items-start justify-between gap-4">
        <div>
          <h2 id="channels-settings-title" className="text-base font-semibold">Channels & categories</h2>
          <p className="mt-1 text-sm leading-6 text-muted-foreground">
            Organize channels into categories for this workspace.
          </p>
        </div>
        <Button size="sm" onClick={() => setCategoryDialogOpen(true)}>
          <FolderPlus />
          Create category
        </Button>
      </div>

      {isLoading ? (
        <div className="flex flex-col gap-3">
          {[1, 2, 3].map((i) => (
            <Skeleton key={i} className="h-24 w-full rounded-xl" />
          ))}
        </div>
      ) : isError ? (
        <div className="flex flex-col items-center gap-2 rounded-lg border border-dashed border-border py-12 text-center">
          <p className="text-sm font-medium">Failed to load categories</p>
          <p className="text-xs text-muted-foreground">Please try again later.</p>
        </div>
      ) : categories.length === 0 ? (
        <div className="flex flex-col items-center gap-2 rounded-lg border border-dashed border-border py-12 text-center">
          <MessageSquare className="size-6 text-muted-foreground" />
          <p className="text-sm font-medium">No categories yet</p>
          <p className="text-xs text-muted-foreground">Create one to start organizing channels.</p>
        </div>
      ) : (
        <div className="flex flex-col gap-3">
          {categories.map((category) => {
            const CategoryIcon = ICON_BY_URN[category.icon] ?? FolderPlus
            return (
              <div key={category.id} className="rounded-lg border border-border bg-card/50">
                <div className="flex items-center gap-3 border-b border-border px-4 py-3">
                  <CategoryIcon className="size-4 shrink-0 text-muted-foreground" />
                  <span className="min-w-0 flex-1 truncate text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                    {category.name}
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {category.channels.length} channel{category.channels.length === 1 ? "" : "s"}
                  </span>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    className="text-muted-foreground"
                    onClick={() => setSelectedCategory({ id: category.id, name: category.name })}
                  >
                    <Plus />
                    <span className="sr-only">Add channel</span>
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    className="text-muted-foreground"
                    onClick={() => handleStub("Editing categories")}
                  >
                    <Pencil />
                    <span className="sr-only">Edit category</span>
                  </Button>
                </div>
                {category.channels.length === 0 ? (
                  <p className="px-4 py-3 text-xs text-muted-foreground">No channels</p>
                ) : (
                  <div className="flex flex-col px-2 py-1.5">
                    {category.channels.map((channel) => (
                      <div
                        key={channel.id}
                        className="group flex items-center gap-2 rounded-lg px-2 py-1.5 hover:bg-muted/50"
                      >
                        {channel.type === "voice" ? (
                          <Volume2 className="size-4 shrink-0 text-muted-foreground" />
                        ) : (
                          <Hash className="size-4 shrink-0 text-muted-foreground" />
                        )}
                        <span className="min-w-0 flex-1 truncate text-sm">{channel.name}</span>
                        <span className="rounded-full border border-border bg-muted/40 px-2 py-0.5 text-[11px] text-muted-foreground">
                          {channel.type}
                        </span>
                        <div className="flex opacity-0 transition-opacity group-hover:opacity-100">
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            className="text-muted-foreground"
                            onClick={() => handleStub("Editing channels")}
                          >
                            <Pencil />
                            <span className="sr-only">Edit channel</span>
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            className="text-muted-foreground hover:text-destructive"
                            onClick={() => handleStub("Deleting channels")}
                          >
                            <Trash2 />
                            <span className="sr-only">Delete channel</span>
                          </Button>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            )
          })}
        </div>
      )}

      <Dialog open={categoryDialogOpen} onOpenChange={setCategoryDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Create category</DialogTitle>
            <DialogDescription>
              Group related channels under a category.
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-4">
            <div className="flex flex-col gap-2">
              <span className="text-sm font-medium">Name</span>
              <Input
                value={categoryName}
                onChange={(e) => setCategoryName(e.target.value)}
                placeholder="e.g. General"
                maxLength={32}
              />
            </div>
            <div className="flex flex-col gap-2">
              <span className="text-sm font-medium">Icon</span>
              <div className="grid grid-cols-8 gap-1.5">
                {PRESET_ICONS.map(({ urn, label, Icon: PresetIcon }) => (
                  <button
                    key={urn}
                    title={label}
                    className={cn(
                      "flex aspect-square items-center justify-center rounded-lg border transition-colors",
                      categoryIcon === urn
                        ? "border-primary bg-primary/10 text-primary"
                        : "border-border text-muted-foreground hover:bg-muted/60"
                    )}
                    onClick={() => setCategoryIcon(urn)}
                  >
                    <PresetIcon className="size-4" />
                  </button>
                ))}
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCategoryDialogOpen(false)} disabled={isCreatingCategory}>
              Cancel
            </Button>
            <Button onClick={handleCreateCategory} disabled={isCreatingCategory}>
              {isCreatingCategory ? <Loader2 className="animate-spin" /> : <FolderPlus />}
              Create
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <CreateChannelDialog
        open={selectedCategory !== null}
        onOpenChange={(open) => {
          if (!open) setSelectedCategory(null)
        }}
        serverId={workspace?.id ?? ""}
        category={selectedCategory}
      />
    </section>
  )
}
