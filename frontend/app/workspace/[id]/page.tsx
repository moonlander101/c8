"use client"

import * as React from "react"
import { use } from "react"
import { 
  MessageSquare, 
  FileText, 
  ArrowRight,
  GitPullRequest,
} from "lucide-react"

const apps = [
  {
    id: "chat",
    name: "Chat",
    description: "Real-time messaging and conversations",
    icon: MessageSquare,
    color: "bg-blue-500",
  },
  {
    id: "docs",
    name: "Documents",
    description: "Collaborative documentation and notes",
    icon: FileText,
    color: "bg-emerald-500",
  },
  {
    id: "review",
    name: "Code Review",
    description: "Pull request and code review management",
    icon: GitPullRequest,
    color: "bg-purple-500",
  },
]

export default function WorkspacePage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params)

  return (
    <div className="flex h-full w-full items-center justify-center bg-muted/30">
      <div className="max-w-4xl w-full p-8">
        <div className="mb-8">
          <h1 className="text-3xl font-bold mb-2">Workspace</h1>
          <p className="text-muted-foreground">Select an app to get started</p>
        </div>
        
        <div className="grid gap-4">
          {apps.map((app) => {
            const Icon = app.icon
            return (
              <a
                key={app.id}
                href={`/workspace/${id}/${app.id}`}
                className="group flex items-center gap-4 p-6 rounded-xl bg-card border border-border hover:border-primary/50 hover:shadow-lg transition-all duration-200"
              >
                <div className={`flex h-14 w-14 items-center justify-center rounded-xl ${app.color} shadow-md`}>
                  <Icon className="h-7 w-7 text-white" />
                </div>
                <div className="flex-1">
                  <h3 className="text-lg font-semibold mb-1 group-hover:text-primary transition-colors">
                    {app.name}
                  </h3>
                  <p className="text-sm text-muted-foreground">
                    {app.description}
                  </p>
                </div>
                <ArrowRight className="h-5 w-5 text-muted-foreground group-hover:text-primary group-hover:translate-x-1 transition-all duration-200" />
              </a>
            )
          })}
        </div>
      </div>
    </div>
  )
}
