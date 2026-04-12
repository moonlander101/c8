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

type WorkSpaceMetadata = {
  description: string
  banner_url: string
  icon_ref: string
  background_color: string
}

type Workspace = {
  id: string
  name: string
  metadata: WorkSpaceMetadata
  owner_id: string
}

const mockWorkspace: Workspace = {
  id: "ws-001",
  name: "Design Studio",
  metadata: {
    description: "A collaborative space for designers and developers to create beautiful products together",
    banner_url: "https://images.unsplash.com/photo-1618005182384-a83a8bd57fbe?w=1920&q=80",
    icon_ref: "https://images.unsplash.com/photo-1618005182384-a83a8bd57fbe?w=200&q=80",
    background_color: "#6366f1",
  },
  owner_id: "user-001",
}

export default function WorkspacePage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params)
  const workspace = mockWorkspace

  return (
    <div className="flex h-full w-full flex-col bg-background">
      <div className="relative h-64 md:h-80 w-full overflow-hidden">
        <div 
          className="absolute inset-0 bg-cover bg-center transition-transform duration-700 hover:scale-105"
          style={{ backgroundImage: `url(${workspace.metadata.banner_url})` }}
        />
        <div className="absolute inset-0 bg-gradient-to-t from-background via-background/50 to-transparent" />
      </div>

      <div className="relative -mt-20 px-6 md:px-8 pb-8">
        <div className="max-w-5xl mx-auto">
          <div className="flex items-end gap-6 mb-8">
            <div 
              className="h-24 w-24 md:h-32 md:w-32 rounded-2xl shadow-2xl border-4 border-background overflow-hidden animate-fade-in"
              style={{ animationDelay: "0ms" }}
            >
              <img 
                src={workspace.metadata.icon_ref} 
                alt={workspace.name}
                className="h-full w-full object-cover"
              />
            </div>
            <div className="flex-1 pb-2 animate-fade-in" style={{ animationDelay: "100ms" }}>
              <h1 className="text-4xl md:text-5xl font-bold tracking-tight mb-2">
                {workspace.name}
              </h1>
              <p className="text-lg text-muted-foreground max-w-2xl leading-relaxed">
                {workspace.metadata.description}
              </p>
            </div>
          </div>

          <div className="animate-fade-in" style={{ animationDelay: "200ms" }}>
            <h2 className="text-sm font-semibold uppercase tracking-wider text-muted-foreground mb-4 pl-1">
              Applications
            </h2>
            
            <div className="grid gap-3">
              {apps.map((app) => {
                const Icon = app.icon
                return (
                  <a
                    key={app.id}
                    href={`/workspace/${id}/${app.id}`}
                    className="group flex items-center gap-4 p-5 rounded-2xl bg-card border border-border hover:bg-accent/50 transition-colors duration-200"
                  >
                    <div className={`flex h-12 w-12 items-center justify-center rounded-xl ${app.color} shadow-md`}>
                      <Icon className="h-6 w-6 text-white" />
                    </div>
                    <div className="flex-1">
                      <h3 className="text-base font-semibold mb-0.5 transition-colors duration-200">
                        {app.name}
                      </h3>
                      <p className="text-sm text-muted-foreground">
                        {app.description}
                      </p>
                    </div>
                    <ArrowRight className="h-5 w-5 text-muted-foreground group-hover:text-primary transition-colors duration-200" />
                  </a>
                )
              })}
            </div>
          </div>
        </div>
      </div>

      <style jsx>{`
        @keyframes fade-in {
          from {
            opacity: 0;
            transform: translateY(10px);
          }
          to {
            opacity: 1;
            transform: translateY(0);
          }
        }
        .animate-fade-in {
          animation: fade-in 0.6s ease-out forwards;
          opacity: 0;
        }
      `}</style>
    </div>
  )
}
