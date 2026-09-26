"use client"

import { useState } from "react"
import { Circle, CircleCheck, CircleDashed, EyeOff, Save } from "lucide-react"
import { toast } from "sonner"
import { cn } from "@/lib/utils"
import { useAuth } from "@/hooks/use-auth"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Switch } from "@/components/ui/switch"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"

const STATUSES = [
  { id: "online", label: "Online", icon: Circle, dotClass: "text-emerald-500" },
  { id: "away", label: "Away", icon: CircleDashed, dotClass: "text-amber-500" },
  { id: "busy", label: "Do not disturb", icon: CircleCheck, dotClass: "text-red-500" },
  { id: "invisible", label: "Invisible", icon: EyeOff, dotClass: "text-muted-foreground" },
] as const

type StatusId = (typeof STATUSES)[number]["id"]

export function ProfilePanel() {
  const { userId } = useAuth()
  const [displayName, setDisplayName] = useState("")
  const [status, setStatus] = useState<StatusId>("online")
  const [notifyAll, setNotifyAll] = useState(true)
  const [notifyMentions, setNotifyMentions] = useState(false)
  const [notifySounds, setNotifySounds] = useState(true)

  const activeStatus = STATUSES.find((s) => s.id === status) ?? STATUSES[0]
  const ActiveStatusIcon = activeStatus.icon

  const handleSave = () => {
    const name = displayName.trim()
    if (!name) {
      toast.error("Please provide a display name.")
      return
    }
    toast.success("Profile saved.", {
      description: "Sample data. Changes are not persisted.",
    })
  }

  return (
    <section aria-labelledby="profile-settings-title" className="mx-auto w-full max-w-4xl px-5 py-8 sm:px-8 sm:py-12 lg:px-12 lg:py-16">
      <div className="mb-10">
        <h2 id="profile-settings-title" className="text-base font-semibold">My profile</h2>
        <p className="mt-1 text-sm leading-6 text-muted-foreground">
          How you appear to others in this workspace.
        </p>
      </div>

      <div className="flex items-center gap-4 border-y border-border px-2 py-5">
        <div className="relative">
          <div className="flex size-16 items-center justify-center rounded-2xl bg-primary text-2xl font-bold text-primary-foreground">
            {(displayName.trim().charAt(0) || "U").toUpperCase()}
          </div>
          <span
            className={cn(
              "absolute -right-1 -bottom-1 flex size-5 items-center justify-center rounded-full bg-card ring-2 ring-card",
              activeStatus.dotClass
            )}
          >
            <ActiveStatusIcon className="size-3" />
          </span>
        </div>
        <div className="min-w-0">
          <p className="truncate text-sm font-semibold">
            {displayName.trim() || "Unnamed member"}
          </p>
          <p className="truncate text-xs text-muted-foreground">
            {userId ? `ID: ${userId}` : "Not signed in"}
          </p>
        </div>
      </div>

      <div className="mt-6 flex flex-col gap-5">
        <div className="flex flex-col gap-2">
          <span className="text-sm font-medium">Display name</span>
          <Input
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
            placeholder="Your display name"
            maxLength={32}
          />
        </div>

        <div className="flex flex-col gap-2">
          <span className="text-sm font-medium">Status</span>
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="outline" size="sm" className="w-fit justify-start gap-2">
                <ActiveStatusIcon className={cn("size-3.5", activeStatus.dotClass)} />
                {activeStatus.label}
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="start">
              {STATUSES.map((s) => {
                const Icon = s.icon
                return (
                  <DropdownMenuItem key={s.id} onClick={() => setStatus(s.id)}>
                    <Icon className={cn("size-4", s.dotClass)} />
                    {s.label}
                  </DropdownMenuItem>
                )
              })}
            </DropdownMenuContent>
          </DropdownMenu>
        </div>

        <div className="flex flex-col">
          <span className="text-sm font-medium">Notifications</span>
          <div className="mt-2 divide-y divide-border border-y border-border">
          <label className="flex items-center justify-between gap-4 px-2 py-3">
            <div>
              <p className="text-sm">All new messages</p>
              <p className="text-xs text-muted-foreground">Get notified for every message</p>
            </div>
            <Switch
              checked={notifyAll}
              onCheckedChange={(checked) => {
                setNotifyAll(checked)
                if (checked) setNotifyMentions(false)
              }}
            />
          </label>
          <label className="flex items-center justify-between gap-4 px-2 py-3">
            <div>
              <p className="text-sm">Mentions only</p>
              <p className="text-xs text-muted-foreground">Only when you are @mentioned</p>
            </div>
            <Switch
              checked={notifyMentions}
              onCheckedChange={(checked) => {
                setNotifyMentions(checked)
                if (checked) setNotifyAll(false)
              }}
            />
          </label>
          <label className="flex items-center justify-between gap-4 px-2 py-3">
            <div>
              <p className="text-sm">Notification sounds</p>
              <p className="text-xs text-muted-foreground">Play a sound for notifications</p>
            </div>
            <Switch checked={notifySounds} onCheckedChange={setNotifySounds} />
          </label>
          </div>
        </div>

        <div className="flex justify-end">
          <Button size="sm" onClick={handleSave}>
            <Save />
            Save changes
          </Button>
        </div>
      </div>
    </section>
  )
}
