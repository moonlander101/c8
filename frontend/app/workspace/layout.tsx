"use client"

import * as React from "react"
import { WorkspaceSelector } from "@/components/workspace/workspace-selector"
import { SidebarProvider } from "@/components/ui/sidebar"

export default function WorkspaceLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <SidebarProvider>
      <div className="flex h-screen w-screen overflow-hidden">
        <WorkspaceSelector />
        <div className="relative flex min-h-0 flex-1">
          {children}
        </div>
      </div>
    </SidebarProvider>
  )
}
