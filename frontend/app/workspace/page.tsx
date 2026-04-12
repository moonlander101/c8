"use client"

import { useState, useEffect } from "react"
import { Search } from "lucide-react"
import { Input } from "@/components/ui/input"
import { useFetchWorkspaces } from "@/repositories/workspace.repository"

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

const workspaces: Workspace[] = [
  {
    id: "design-studio",
    name: "Design Studio",
    metadata: {
      description: "A collaborative space for designers and developers to create beautiful products together",
      banner_url: "https://images.unsplash.com/photo-1618005182384-a83a8bd57fbe?w=1920&q=80",
      icon_ref: "https://images.unsplash.com/photo-1618005182384-a83a8bd57fbe?w=200&q=80",
      background_color: "#6366f1",
    },
    owner_id: "user-001",
  },
  {
    id: "engineering",
    name: "Engineering Hub",
    metadata: {
      description: "Central workspace for all engineering teams to collaborate on technical projects",
      banner_url: "https://images.unsplash.com/photo-1550751827-4bd374c3f58b?w=1920&q=80",
      icon_ref: "https://images.unsplash.com/photo-1550751827-4bd374c3f58b?w=200&q=80",
      background_color: "#3b82f6",
    },
    owner_id: "user-002",
  },
  {
    id: "marketing",
    name: "Marketing Studio",
    metadata: {
      description: "Creative workspace for marketing campaigns, content strategy, and brand initiatives",
      banner_url: "https://images.unsplash.com/photo-1460925895917-afdab827c52f?w=1920&q=80",
      icon_ref: "https://images.unsplash.com/photo-1460925895917-afdab827c52f?w=200&q=80",
      background_color: "#ec4899",
    },
    owner_id: "user-003",
  },
  {
    id: "product",
    name: "Product Lab",
    metadata: {
      description: "Dedicated space for product discovery, roadmapping, and feature development",
      banner_url: "https://images.unsplash.com/photo-1507925921958-8a62f3d1a50d?w=1920&q=80",
      icon_ref: "https://images.unsplash.com/photo-1507925921958-8a62f3d1a50d?w=200&q=80",
      background_color: "#f59e0b",
    },
    owner_id: "user-004",
  },
  {
    id: "research",
    name: "Research Lab",
    metadata: {
      description: "User research, analytics, and data science workspace for informed decision making",
      banner_url: "https://images.unsplash.com/photo-1531482615713-2afd69097998?w=1920&q=80",
      icon_ref: "https://images.unsplash.com/photo-1531482615713-2afd69097998?w=200&q=80",
      background_color: "#10b981",
    },
    owner_id: "user-005",
  },
  {
    id: "operations",
    name: "Operations Center",
    metadata: {
      description: "Streamline workflows, processes, and team coordination in one centralized workspace",
      banner_url: "https://images.unsplash.com/photo-1454165804606-c3d57bc86b40?w=1920&q=80",
      icon_ref: "https://images.unsplash.com/photo-1454165804606-c3d57bc86b40?w=200&q=80",
      background_color: "#8b5cf6",
    },
    owner_id: "user-006",
  },
  {
    id: "innovation",
    name: "Innovation Lab",
    metadata: {
      description: "Experimental space for testing new ideas, prototypes, and cutting-edge technologies",
      banner_url: "https://images.unsplash.com/photo-1518770660439-4636190af475?w=1920&q=80",
      icon_ref: "https://images.unsplash.com/photo-1518770660439-4636190af475?w=200&q=80",
      background_color: "#ef4444",
    },
    owner_id: "user-007",
  },
  {
    id: "customer-success",
    name: "Customer Success",
    metadata: {
      description: "Support, onboarding, and customer relationship management workspace",
      banner_url: "https://images.unsplash.com/photo-1556742049-0cfed4f6a45d?w=1920&q=80",
      icon_ref: "https://images.unsplash.com/photo-1556742049-0cfed4f6a45d?w=200&q=80",
      background_color: "#06b6d4",
    },
    owner_id: "user-008",
  },
]

export default function WorkspaceListPage() {
  const [searchQuery, setSearchQuery] = useState("")

  const {data, error, isLoading} = useFetchWorkspaces();

  useEffect(()=>{
    console.log(data)
  }, [isLoading])

  const filteredWorkspaces = workspaces.filter((workspace) =>
    workspace.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
    workspace.metadata.description.toLowerCase().includes(searchQuery.toLowerCase())
  )

  return (
    <div className="flex h-full w-full flex-col bg-background">
      <div className="flex-1 overflow-y-auto">
        <div className="max-w-6xl mx-auto px-6 py-12">
          <div className="mb-12 animate-fade-in" style={{ animationDelay: "0ms" }}>
            <h1 className="text-5xl font-bold tracking-tight mb-4">
              Workspaces
            </h1>
            <p className="text-xl text-muted-foreground max-w-2xl leading-relaxed">
              Browse and join your team's collaborative spaces
            </p>
          </div>

          <div className="mb-10 animate-fade-in" style={{ animationDelay: "100ms" }}>
            <div className="relative">
              <Search className="absolute left-4 top-1/2 -translate-y-1/2 h-5 w-5 text-muted-foreground pointer-events-none" />
              <Input
                type="text"
                placeholder="Search workspaces..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="h-14 pl-12 text-base border-2"
              />
            </div>
          </div>

          {filteredWorkspaces.length === 0 ? (
            <div className="text-center py-20 animate-fade-in" style={{ animationDelay: "200ms" }}>
              <p className="text-lg text-muted-foreground">
                No workspaces found matching your search
              </p>
            </div>
          ) : (
            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
              {filteredWorkspaces.map((workspace, index) => (
                <a
                  key={workspace.id}
                  href={`/workspace/${workspace.id}`}
                  className="group flex gap-4 p-6 rounded-2xl bg-card border border-border hover:bg-accent/50 transition-colors duration-200 animate-fade-in"
                  style={{ animationDelay: `${200 + index * 50}ms` }}
                >
                  <div 
                    className="flex-shrink-0 h-16 w-16 rounded-xl overflow-hidden shadow-md"
                    style={{ backgroundColor: workspace.metadata.background_color }}
                  >
                    <img 
                      src={workspace.metadata.icon_ref}
                      alt={workspace.name}
                      className="h-full w-full object-cover"
                    />
                  </div>
                  <div className="flex-1 min-w-0">
                    <h3 className="text-lg font-semibold mb-1.5 truncate group-hover:text-primary transition-colors duration-200">
                      {workspace.name}
                    </h3>
                    <p className="text-sm text-muted-foreground line-clamp-2 leading-relaxed">
                      {workspace.metadata.description}
                    </p>
                  </div>
                </a>
              ))}
            </div>
          )}
        </div>
      </div>

      <style jsx>{`
        @keyframes fade-in {
          from {
            opacity: 0;
            transform: translateY(12px);
          }
          to {
            opacity: 1;
            transform: translateY(0);
          }
        }
        .animate-fade-in {
          animation: fade-in 0.5s ease-out forwards;
          opacity: 0;
        }
      `}</style>
    </div>
  )
}
