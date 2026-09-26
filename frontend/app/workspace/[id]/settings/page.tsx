"use client"

import { useMemo, useState } from "react"
import type { LucideIcon } from "lucide-react"
import { Hash, Menu, Shield, UserRound } from "lucide-react"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import { ChannelsPanel } from "@/components/settings/channels-panel"
import { ProfilePanel } from "@/components/settings/profile-panel"
import { RolesPanel } from "@/components/settings/roles-panel"

type SettingsSectionId = "channels" | "roles" | "profile"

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

function SettingsNavigation({
  activeSection,
  onSectionChange,
}: {
  activeSection: SettingsSectionId
  onSectionChange: (section: SettingsSectionId) => void
}) {
  return (
    <nav aria-label="Workspace settings" className="flex flex-1 flex-col overflow-y-auto px-3 py-3">
      {SETTINGS_GROUPS.map((group) => (
        <div key={group.label} className="pb-5">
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

function SettingsSidebar({
  activeSection,
  onSectionChange,
}: {
  activeSection: SettingsSectionId
  onSectionChange: (section: SettingsSectionId) => void
}) {
  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="px-5 pt-6 pb-3">
        <h1 className="truncate text-base font-bold">Workspace settings</h1>
      </div>
      <SettingsNavigation activeSection={activeSection} onSectionChange={onSectionChange} />
    </div>
  )
}

function SettingsPanel({ section }: { section: SettingsSectionId }) {
  if (section === "roles") return <RolesPanel />
  if (section === "profile") return <ProfilePanel />
  return <ChannelsPanel />
}

export default function WorkspaceSettingsPage() {
  const [activeSection, setActiveSection] = useState<SettingsSectionId>("channels")
  const [mobileNavigationOpen, setMobileNavigationOpen] = useState(false)

  const activeItem = useMemo(
    () =>
      SETTINGS_GROUPS.flatMap((group) => group.items).find(
        (item) => item.id === activeSection,
      ),
    [activeSection],
  )

  const handleSectionChange = (section: SettingsSectionId) => {
    setActiveSection(section)
    setMobileNavigationOpen(false)
  }

  return (
    <div className="flex h-full min-h-0 w-full overflow-hidden bg-background">
      <aside className="hidden w-64 shrink-0 border-r border-border md:block">
        <SettingsSidebar activeSection={activeSection} onSectionChange={handleSectionChange} />
      </aside>

      <Sheet open={mobileNavigationOpen} onOpenChange={setMobileNavigationOpen}>
        <SheetContent
          side="left"
          className="w-72 max-w-[86vw] gap-0 bg-muted/20 p-0 dark:bg-black/20"
          showCloseButton={false}
        >
          <SheetHeader className="sr-only">
            <SheetTitle>Workspace settings</SheetTitle>
            <SheetDescription>Choose a settings page.</SheetDescription>
          </SheetHeader>
          <SettingsSidebar activeSection={activeSection} onSectionChange={handleSectionChange} />
        </SheetContent>
      </Sheet>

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
          <SettingsPanel section={activeSection} />
        </div>
      </main>
    </div>
  )
}
