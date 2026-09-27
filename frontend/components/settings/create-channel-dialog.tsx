"use client"

import { useState, type FormEvent } from "react"
import { Hash, Loader2, Plus, Volume2 } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { useCreateChannel } from "@/repositories/chat.repository"
import type { Category, ChannelType } from "@/types/chat"

const CHANNEL_TYPES: Array<{
  value: ChannelType
  label: string
  description: string
  Icon: typeof Hash
}> = [
  {
    value: "text",
    label: "Text",
    description: "Messages, images, and discussion.",
    Icon: Hash,
  },
  {
    value: "voice",
    label: "Voice",
    description: "A space for live audio conversations.",
    Icon: Volume2,
  },
]

interface CreateChannelDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  serverId: string
  category: Pick<Category, "id" | "name"> | null
}

export function CreateChannelDialog({
  open,
  onOpenChange,
  serverId,
  category,
}: CreateChannelDialogProps) {
  const { mutate: createChannel, isPending } = useCreateChannel()
  const [name, setName] = useState("")
  const [channelType, setChannelType] = useState<ChannelType>("text")

  const resetForm = () => {
    setName("")
    setChannelType("text")
  }

  const closeDialog = () => {
    resetForm()
    onOpenChange(false)
  }

  const handleOpenChange = (nextOpen: boolean) => {
    if (isPending) return
    if (!nextOpen) resetForm()
    onOpenChange(nextOpen)
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()

    const trimmedName = name.trim()
    if (!trimmedName) {
      toast.error("Please provide a channel name.")
      return
    }
    if (!serverId || !category) return

    createChannel(
      {
        serverId,
        categoryId: category.id,
        name: trimmedName,
        type: channelType,
      },
      {
        onSuccess: () => {
          toast.success(`Channel "${trimmedName}" created in ${category.name}.`)
          closeDialog()
        },
        onError: (error) => {
          toast.error(error.message || "Failed to create channel")
        },
      },
    )
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Create channel</DialogTitle>
          <DialogDescription>
            Add a channel to <span className="font-medium text-foreground">{category?.name}</span>.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit}>
          <div className="flex flex-col gap-4 pb-4">
            <label className="flex flex-col gap-2" htmlFor="channel-name">
              <span className="text-sm font-medium">Name</span>
              <Input
                id="channel-name"
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder="e.g. General"
                maxLength={32}
                disabled={isPending}
                autoComplete="off"
                required
              />
            </label>

            <fieldset className="flex flex-col gap-2" disabled={isPending}>
              <legend className="mb-2 text-sm font-medium">Type</legend>
              <div className="grid gap-2 sm:grid-cols-2">
                {CHANNEL_TYPES.map(({ value, label, description, Icon }) => (
                  <label key={value} className="cursor-pointer">
                    <input
                      className="peer sr-only"
                      type="radio"
                      name="channel-type"
                      value={value}
                      checked={channelType === value}
                      onChange={() => setChannelType(value)}
                    />
                    <span className="flex min-h-24 flex-col gap-2 rounded-lg border border-border bg-background p-3 transition-colors peer-checked:border-primary peer-checked:bg-primary/10 peer-focus-visible:ring-2 peer-focus-visible:ring-ring/50 peer-disabled:cursor-not-allowed peer-disabled:opacity-50">
                      <span className="flex items-center gap-2 font-medium">
                        <Icon className={channelType === value ? "size-4 text-primary" : "size-4 text-muted-foreground"} />
                        {label}
                      </span>
                      <span className="text-xs leading-5 text-muted-foreground">{description}</span>
                    </span>
                  </label>
                ))}
              </div>
            </fieldset>
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={closeDialog} disabled={isPending}>
              Cancel
            </Button>
            <Button type="submit" disabled={isPending || !name.trim() || !category || !serverId}>
              {isPending ? <Loader2 className="animate-spin" /> : <Plus />}
              Create channel
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
