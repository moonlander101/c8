import { FileText, GitPullRequest, MessageSquare } from "lucide-react"

export type WorkSpaceMetadata = {
  description: string
  banner_id?: string
  icon_ref: string
  icon_type: string
  background_color?: string
  categories: string[]
}

export type Workspace = {
  id: string
  name: string
  metadata: WorkSpaceMetadata
  owner_id: string
  access?: string
}

export type WorkspaceDetails = {
  id: string
  banner_ref: string
}

export type WorkspaceProvisioning = {
  id: string
  provisioning_status: "pending" | "active" | "failed"
}

export const APPS = {
  "chat" : {
    id: "chat",
    name: "Chat",
    description: "Real-time messaging and conversations",
    icon: MessageSquare,
    color: "bg-blue-500",
  },
  "docs": {
    id: "docs",
    name: "Documents",
    description: "Collaborative documentation and notes",
    icon: FileText,
    color: "bg-emerald-500",
  },
  "review": {
    id: "review",
    name: "Code Review",
    description: "Pull request and code review management",
    icon: GitPullRequest,
    color: "bg-purple-500",
  },
}
