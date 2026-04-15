"use client"

import { Search, X, SlidersHorizontal, Check } from "lucide-react"
import { Input } from "@/components/ui/input"

interface WorkspaceSearchProps {
  searchQuery: string
  setSearchQuery: (query: string) => void
  activeTags: string[]
  setActiveTags: (tags: string[]) => void
  availableTags: string[]
}

export function WorkspaceSearch({
  searchQuery,
  setSearchQuery,
  activeTags,
  setActiveTags,
  availableTags,
}: WorkspaceSearchProps) {
  const toggleTag = (tag: string) => {
    if (activeTags.includes(tag)) {
      setActiveTags(activeTags.filter(t => t !== tag))
    } else {
      setActiveTags([...activeTags, tag])
    }
  }

  return (
    <div className="mb-12 md:mb-16">
      <div className="flex flex-col md:flex-row md:items-end justify-between gap-8 mb-8 animate-fade-in" style={{ animationDelay: "0ms" }}>
        <div className="max-w-2xl">
          <h1 className="text-5xl md:text-7xl font-extrabold tracking-tight mb-4 md:mb-6 bg-clip-text text-transparent bg-linear-to-br from-foreground via-foreground/90 to-foreground/50">
            Workspaces
          </h1>
          <p className="text-lg md:text-xl text-muted-foreground leading-relaxed font-light">
            Discover and join collaborative environments tailored for your team&apos;s unique workflows and projects.
          </p>
        </div>

        <div className="w-full md:w-96 shrink-0 relative group animate-fade-in" style={{ animationDelay: "100ms" }}>
          <div className="absolute inset-0 bg-linear-to-r from-primary/10 to-blue-500/10 rounded-full blur-xl transition-opacity opacity-0 group-hover:opacity-100 duration-500 pointer-events-none" />
          <div className="relative flex items-center bg-card border border-border/80 rounded-full pl-4 pr-2 py-1 shadow-sm hover:shadow-md hover:border-primary/30 focus-within:border-primary/50 focus-within:ring-4 focus-within:ring-primary/10 transition-all duration-300">
            <Search className="h-5 w-5 text-muted-foreground/70 shrink-0" />
            <Input
              type="text"
              placeholder="Search spaces..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="h-12 border-0 bg-transparent text-foreground placeholder:text-muted-foreground/70 focus-visible:ring-0 focus-visible:ring-offset-0 text-base px-3"
            />
            {searchQuery && (
              <button
                onClick={() => setSearchQuery("")}
                className="p-2 rounded-full hover:bg-muted text-muted-foreground hover:text-foreground transition-colors shrink-0"
                aria-label="Clear search"
              >
                <X className="h-4 w-4" />
              </button>
            )}
          </div>
        </div>
      </div>

      {availableTags.length > 0 && (
        <div className="flex flex-col sm:flex-row sm:items-center gap-4 animate-fade-in" style={{ animationDelay: "200ms" }}>
          <div className="flex items-center gap-2 text-sm font-medium text-muted-foreground shrink-0">
            <SlidersHorizontal className="h-4 w-4" />
            <span>Categories</span>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            {availableTags.map((tag) => {
              const isActive = activeTags.includes(tag)
              return (
                <button
                  key={tag}
                  onClick={() => toggleTag(tag)}
                  className={`group relative inline-flex items-center gap-1.5 px-4 py-2 rounded-full text-sm font-medium border transition-all duration-300 cursor-pointer ${
                    isActive
                      ? "bg-primary text-primary-foreground border-primary shadow-md hover:bg-primary/90 scale-105"
                      : "bg-card text-muted-foreground border-border/80 hover:border-primary/30 hover:bg-accent/50 hover:text-foreground shadow-sm hover:shadow active:scale-95"
                  }`}
                >
                  {tag}
                </button>
              )
            })}
            
            {activeTags.length > 0 && (
              <button
                onClick={() => setActiveTags([])}
                className="ml-2 inline-flex items-center justify-center h-8 px-3 rounded-full text-xs font-medium text-muted-foreground hover:text-foreground hover:bg-muted transition-colors cursor-pointer"
              >
                Clear filters
              </button>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
