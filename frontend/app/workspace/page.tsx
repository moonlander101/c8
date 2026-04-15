"use client"

import { useState } from "react"
import { Search, AlertCircle } from "lucide-react"
import { useFetchWorkspaces } from "@/repositories/workspace.repository"
import { WorkspaceCard, WorkspaceCardSkeleton } from "@/components/workspace/workspace-card"
import { WorkspaceSearch } from "@/components/workspace/workspace-search"

export default function WorkspaceListPage() {
  const [searchQuery, setSearchQuery] = useState("")
  const [activeTags, setActiveTags] = useState<string[]>([])
  const { data, error, isLoading } = useFetchWorkspaces()

  const workspaces = data ?? []
  const availableTags = [...new Set(workspaces.flatMap(ws => ws.metadata.categories || []))]

  const filteredWorkspaces = workspaces.filter((workspace) => {
    const q = searchQuery.toLowerCase()
    const matchesSearch =
      workspace.name.toLowerCase().includes(q) ||
      workspace.metadata.description.toLowerCase().includes(q) ||
      workspace.metadata.categories?.some(c => c.toLowerCase().includes(q))
    const matchesTags =
      activeTags.length === 0 ||
      activeTags.every(tag => workspace.metadata.categories?.includes(tag))
    return matchesSearch && matchesTags
  })

  const hasFilters = searchQuery || activeTags.length > 0

  return (
    <div className="flex h-full w-full flex-col bg-muted/20 text-foreground relative overflow-hidden">
      <div className="absolute top-[-10%] left-[-10%] w-[40%] h-[40%] rounded-full bg-primary/5 blur-[120px] pointer-events-none" />
      <div className="absolute bottom-[-10%] right-[-10%] w-[40%] h-[40%] rounded-full bg-blue-500/5 blur-[120px] pointer-events-none" />

      <div className="flex-1 overflow-y-auto z-10 custom-scrollbar">
        <div className="max-w-7xl mx-auto px-6 py-16 md:py-24">

          <WorkspaceSearch
            searchQuery={searchQuery}
            setSearchQuery={setSearchQuery}
            activeTags={activeTags}
            setActiveTags={setActiveTags}
            availableTags={availableTags}
          />

          {isLoading ? (
            <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
              {Array.from({ length: 8 }).map((_, i) => (
                <div key={i} className="animate-fade-in" style={{ animationDelay: `${150 + i * 50}ms` }}>
                  <WorkspaceCardSkeleton />
                </div>
              ))}
            </div>
          ) : error ? (
            <div className="flex flex-col items-center justify-center py-32 animate-fade-in text-center border border-border rounded-3xl bg-card/30 backdrop-blur-sm" style={{ animationDelay: "200ms" }}>
              <div className="w-16 h-16 mb-6 rounded-2xl bg-destructive/10 flex items-center justify-center border border-border">
                <AlertCircle className="h-8 w-8 text-destructive" />
              </div>
              <h3 className="text-xl font-medium text-foreground mb-2">Failed to load workspaces</h3>
              <p className="text-muted-foreground max-w-sm">
                Something went wrong while fetching workspaces. Please try again later.
              </p>
            </div>
          ) : filteredWorkspaces.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-32 animate-fade-in text-center border border-border rounded-3xl bg-card/30 backdrop-blur-sm" style={{ animationDelay: "200ms" }}>
              <div className="w-16 h-16 mb-6 rounded-2xl bg-muted flex items-center justify-center border border-border">
                <Search className="h-8 w-8 text-muted-foreground" />
              </div>
              <h3 className="text-xl font-medium text-foreground mb-2">No workspaces found</h3>
              <p className="text-muted-foreground max-w-sm">
                {hasFilters
                  ? "No workspaces match your current filters. Try adjusting your search or selected tags."
                  : "There are no workspaces available yet."}
              </p>
            </div>
          ) : (
            <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
              {filteredWorkspaces.map((workspace, index) => (
                <WorkspaceCard key={workspace.id} workspace={workspace} index={index} />
              ))}
            </div>
          )}
        </div>
      </div>

      <style jsx>{`
        @keyframes fade-in {
          from {
            opacity: 0;
            transform: translateY(20px) scale(0.98);
            filter: blur(4px);
          }
          to {
            opacity: 1;
            transform: translateY(0) scale(1);
            filter: blur(0);
          }
        }
        .animate-fade-in {
          animation: fade-in 0.8s cubic-bezier(0.16, 1, 0.3, 1) forwards;
          opacity: 0;
        }
        .custom-scrollbar::-webkit-scrollbar {
          width: 8px;
        }
        .custom-scrollbar::-webkit-scrollbar-track {
          background: transparent;
        }
        .custom-scrollbar::-webkit-scrollbar-thumb {
          background-color: hsl(var(--muted-foreground) / 0.2);
          border-radius: 20px;
        }
        .custom-scrollbar::-webkit-scrollbar-thumb:hover {
          background-color: hsl(var(--muted-foreground) / 0.4);
        }
      `}</style>
    </div>
  )
}
