"use client"

import { useState } from "react"
import { MoreHorizontal, Pencil, Plus, Shield, ShieldPlus, Trash2 } from "lucide-react"
import { toast } from "sonner"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Switch } from "@/components/ui/switch"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"

const ROLE_COLORS = [
  "#EF4444", "#F59E0B", "#10B981", "#06B6D4", "#3B82F6", "#8B5CF6", "#EC4899", "#64748B",
]

const SAMPLE_PERMISSIONS = [
  { id: "manage_channels", label: "Manage channels" },
  { id: "manage_messages", label: "Manage messages" },
  { id: "manage_roles", label: "Manage roles" },
  { id: "invite_members", label: "Invite members" },
]

type Role = {
  id: string
  name: string
  color: string
  memberCount: number
  permissions: string[]
}

const SAMPLE_ROLES: Role[] = [
  {
    id: "role-admin",
    name: "Admin",
    color: "#EF4444",
    memberCount: 2,
    permissions: ["manage_channels", "manage_messages", "manage_roles", "invite_members"],
  },
  {
    id: "role-moderator",
    name: "Moderator",
    color: "#3B82F6",
    memberCount: 4,
    permissions: ["manage_messages", "invite_members"],
  },
  {
    id: "role-member",
    name: "Member",
    color: "#10B981",
    memberCount: 18,
    permissions: [],
  },
]

export function RolesPanel() {
  const [roles, setRoles] = useState<Role[]>(SAMPLE_ROLES)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [name, setName] = useState("")
  const [color, setColor] = useState(ROLE_COLORS[4])
  const [permissions, setPermissions] = useState<string[]>([])

  const resetForm = () => {
    setName("")
    setColor(ROLE_COLORS[4])
    setPermissions([])
  }

  const handleCreate = () => {
    const trimmed = name.trim()
    if (!trimmed) {
      toast.error("Please provide a role name.")
      return
    }
    setRoles((prev) => [
      ...prev,
      {
        id: `role-${Date.now()}`,
        name: trimmed,
        color,
        memberCount: 0,
        permissions,
      },
    ])
    toast.success(`Role "${trimmed}" created.`, {
      description: "Sample data. Changes are not persisted.",
    })
    setDialogOpen(false)
    resetForm()
  }

  const handleDelete = (role: Role) => {
    setRoles((prev) => prev.filter((r) => r.id !== role.id))
    toast.success(`Role "${role.name}" deleted.`, {
      description: "Sample data. Changes are not persisted.",
    })
  }

  const handleStub = (action: string) => {
    toast.info(`${action} is not available yet.`)
  }

  return (
    <section aria-labelledby="roles-settings-title" className="mx-auto w-full max-w-4xl px-5 py-8 sm:px-8 sm:py-12 lg:px-12 lg:py-16">
      <div className="mb-10 flex items-start justify-between gap-4">
        <div>
          <h2 id="roles-settings-title" className="text-base font-semibold">Roles</h2>
          <p className="mt-1 text-sm leading-6 text-muted-foreground">
            Manage roles and their permissions for this workspace.
          </p>
        </div>
        <Button size="sm" onClick={() => setDialogOpen(true)}>
          <ShieldPlus />
          Create role
        </Button>
      </div>

      <div className="flex flex-col border-y border-border">
        {roles.map((role) => (
          <div
            key={role.id}
            className="flex items-center gap-3 border-b border-border px-2 py-4 transition-colors last:border-b-0 hover:bg-muted/30"
          >
            <span
              className="flex size-9 shrink-0 items-center justify-center rounded-lg"
              style={{ backgroundColor: `${role.color}20` }}
            >
              <Shield className="size-4" style={{ color: role.color }} />
            </span>
            <div className="min-w-0 flex-1">
              <div className="flex items-center gap-2">
                <span className="text-sm font-medium" style={{ color: role.color }}>
                  {role.name}
                </span>
                <span className="text-xs text-muted-foreground">
                  {role.memberCount} member{role.memberCount === 1 ? "" : "s"}
                </span>
              </div>
              <div className="mt-1 flex flex-wrap gap-1.5">
                {role.permissions.length === 0 ? (
                  <span className="text-xs text-muted-foreground">No permissions</span>
                ) : (
                  role.permissions.map((permission) => {
                    const label = SAMPLE_PERMISSIONS.find((p) => p.id === permission)?.label ?? permission
                    return (
                      <span
                        key={permission}
                        className="rounded-full border border-border bg-muted/40 px-2 py-0.5 text-[11px] text-muted-foreground"
                      >
                        {label}
                      </span>
                    )
                  })
                )}
              </div>
            </div>
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon-sm">
                  <MoreHorizontal />
                  <span className="sr-only">Role actions</span>
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem onClick={() => handleStub("Editing roles")}>
                  <Pencil />
                  Edit
                </DropdownMenuItem>
                <DropdownMenuItem
                  variant="destructive"
                  onClick={() => handleDelete(role)}
                >
                  <Trash2 />
                  Delete
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        ))}
      </div>

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Create role</DialogTitle>
            <DialogDescription>
              Set a name, color, and permissions. Sample data is not persisted.
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-4">
            <div className="flex flex-col gap-2">
              <span className="text-sm font-medium">Name</span>
              <Input
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="e.g. Support"
                maxLength={32}
              />
            </div>
            <div className="flex flex-col gap-2">
              <span className="text-sm font-medium">Color</span>
              <div className="flex flex-wrap gap-2">
                {ROLE_COLORS.map((roleColor) => (
                  <button
                    key={roleColor}
                    className={cn(
                      "size-7 rounded-full border-2 transition-transform hover:scale-110",
                      color === roleColor ? "border-foreground" : "border-transparent"
                    )}
                    style={{ backgroundColor: roleColor }}
                    onClick={() => setColor(roleColor)}
                    aria-label={`Color ${roleColor}`}
                  />
                ))}
              </div>
            </div>
            <div className="flex flex-col gap-3">
              <span className="text-sm font-medium">Permissions</span>
              {SAMPLE_PERMISSIONS.map((permission) => (
                <label
                  key={permission.id}
                  className="flex items-center justify-between gap-4 rounded-lg border border-border px-3 py-2.5"
                >
                  <span className="text-sm">{permission.label}</span>
                  <Switch
                    checked={permissions.includes(permission.id)}
                    onCheckedChange={(checked) =>
                      setPermissions((prev) =>
                        checked
                          ? [...prev, permission.id]
                          : prev.filter((p) => p !== permission.id)
                      )
                    }
                  />
                </label>
              ))}
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDialogOpen(false)}>
              Cancel
            </Button>
            <Button onClick={handleCreate}>
              <Plus />
              Create
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </section>
  )
}
