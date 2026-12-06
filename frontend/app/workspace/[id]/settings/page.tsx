"use client"

import { useState } from "react"
import type { LucideIcon } from "lucide-react"
import { Hash, Menu, Settings, Shield, UserRound } from "lucide-react"
import { useParams } from "next/navigation"
import { cn } from "@/lib/utils"
import { useAuth } from "@/hooks/use-auth"
import { useWorkspace } from "@/contexts/workspace"
import { Button } from "@/components/ui/button"
import { AppSidebar } from "@/components/workspace/app-sidebar"
import { ChannelsPanel } from "@/components/settings/channels-panel"
import { GeneralPanel } from "@/components/settings/general-panel"
import { ProfilePanel } from "@/components/settings/profile-panel"
import { RolesPanel } from "@/components/settings/roles-panel"

type SettingsSectionId = "general" | "channels" | "roles" | "profile"

type SettingsItem = {
  id: SettingsSectionId
  label: string
  icon: LucideIcon
}

type SettingsGroup = {
  label: string
  items: readonly SettingsItem[]
}

const SETTINGS_GROUPS: readonly SettingsGroup[] = [
  {
    label: "Chat",
    items: [
      { id: "channels", label: "Channels & categories", icon: Hash },
      { id: "roles", label: "Roles", icon: Shield },
    ],
  },
  {
    label: "Personal",
    items: [
      { id: "profile", label: "My profile", icon: UserRound },
    ],
  },
] as const

const WORKSPACE_GROUP: SettingsGroup = {
  label: "Workspace",
  items: [{ id: "general", label: "General", icon: Settings }],
}

function SettingsNavigation({
  groups,
  activeSection,
  onSectionChange,
}: {
  groups: readonly SettingsGroup[]
  activeSection: SettingsSectionId
  onSectionChange: (section: SettingsSectionId) => void
}) {
  return (
    <nav aria-label="Workspace settings" className="flex flex-col gap-5">
      {groups.map((group) => (
        <div key={group.label}>
          <p className="mb-2 px-2 text-xs font-medium uppercase tracking-wider text-muted-foreground/80">
            {group.label}
          </p>
          <div className="flex flex-col gap-1">
            {group.items.map((item) => {
              const Icon = item.icon
              const isActive = item.id === activeSection

              return (
                <button
                  key={item.id}
                  type="button"
                  aria-current={isActive ? "page" : undefined}
                  onClick={() => onSectionChange(item.id)}
                  className={cn(
                    "group relative flex h-8 w-full items-center gap-2 rounded-lg p-2 text-left text-sm font-medium outline-none transition-colors",
                    "focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background",
                    isActive
                      ? "bg-muted text-foreground"
                      : "text-muted-foreground hover:bg-muted/60 hover:text-foreground",
                  )}
                >
                  <Icon className="size-4 shrink-0" />
                  <span className="min-w-0 flex-1 truncate">{item.label}</span>
                </button>
              )
            })}
          </div>
        </div>
      ))}
    </nav>
  )
}

export default function WorkspaceSettingsPage() {
  const workspace = useWorkspace()
  const { userId } = useAuth()
  const { id } = useParams<{ id: string }>()
  const ownedWorkspace = userId && workspace?.id === id && workspace.owner_id === userId ? workspace : null
  const [selectedSection, setSelectedSection] = useState<SettingsSectionId | null>(null)
  const [mobileNavigationOpen, setMobileNavigationOpen] = useState(false)

  const groups = ownedWorkspace ? [WORKSPACE_GROUP, ...SETTINGS_GROUPS] : SETTINGS_GROUPS
  const activeSection = selectedSection === "general" && !ownedWorkspace
    ? "channels"
    : selectedSection ?? (ownedWorkspace ? "general" : "channels")
  const activeItem = groups.flatMap((group) => group.items).find((item) => item.id === activeSection)

  const handleSectionChange = (section: SettingsSectionId) => {
    setSelectedSection(section)
    setMobileNavigationOpen(false)
  }

  return (
    <div className="flex h-full min-h-0 w-full overflow-hidden bg-background">
      <AppSidebar
        title="Workspace settings"
        mobile={{ open: mobileNavigationOpen, onOpenChange: setMobileNavigationOpen }}
      >
        <SettingsNavigation groups={groups} activeSection={activeSection} onSectionChange={handleSectionChange} />
      </AppSidebar>

      <main className="flex min-h-0 min-w-0 flex-1 flex-col">
        <header className="flex h-14 shrink-0 items-center gap-3 border-b border-border px-4 md:hidden">
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            onClick={() => setMobileNavigationOpen(true)}
            aria-label="Open settings navigation"
          >
            <Menu />
          </Button>
          <div className="h-4 w-px bg-border" />
          <p className="truncate text-sm font-medium">{activeItem?.label}</p>
        </header>

        <div className="min-h-0 flex-1 overflow-y-auto">
          {ownedWorkspace && (
            <div hidden={activeSection !== "general"}>
              <GeneralPanel key={ownedWorkspace.id} workspace={ownedWorkspace} />
            </div>
          )}
          {activeSection === "channels" && <ChannelsPanel />}
          {activeSection === "roles" && <RolesPanel />}
          {activeSection === "profile" && <ProfilePanel />}
        </div>
      </main>
    </div>
  )
}
