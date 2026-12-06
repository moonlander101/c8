"use client"

import { createContext, useContext, useState } from "react"
import { Workspace } from "@/types/workspace"

interface WorkspaceContextValue {
  workspace: Workspace | null
  setSelectedWorkspace: (workspace: Workspace | null) => void
}

const WorkspaceContext = createContext<WorkspaceContextValue | null>(null)

export function WorkspaceProvider({
  workspace,
  children,
}: {
  workspace: Workspace | null
  children: React.ReactNode
}) {
  const [selectedWorkspace, setSelectedWorkspace] = useState<Workspace | null>(workspace)

  return (
    <WorkspaceContext.Provider value={{ workspace: workspace ?? selectedWorkspace, setSelectedWorkspace }}>
      {children}
    </WorkspaceContext.Provider>
  )
}

export function useWorkspace() {
  const context = useContext(WorkspaceContext)
  if (!context) {
    throw new Error("useWorkspace must be used within a WorkspaceProvider")
  }
  return context.workspace
}

export function useSetWorkspace() {
  const context = useContext(WorkspaceContext)
  if (!context) {
    throw new Error("useSetWorkspace must be used within a WorkspaceProvider")
  }
  return context.setSelectedWorkspace
}
