"use client"

import { useState, useEffect } from "react"
import { Search } from "lucide-react"
import { Input } from "@/components/ui/input"
import { useFetchWorkspaces } from "@/repositories/workspace.repository"
import { Workspace } from "@/types/workspace"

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
    <div className="flex h-full w-full flex-col bg-background text-foreground relative overflow-hidden">
      {/* Decorative background blobs */}
      <div className="absolute top-[-10%] left-[-10%] w-[40%] h-[40%] rounded-full bg-primary/5 blur-[120px] pointer-events-none" />
      <div className="absolute bottom-[-10%] right-[-10%] w-[40%] h-[40%] rounded-full bg-blue-500/5 blur-[120px] pointer-events-none" />
      
      <div className="flex-1 overflow-y-auto z-10 custom-scrollbar">
        <div className="max-w-7xl mx-auto px-6 py-16 md:py-24">
          
          <div className="mb-16 flex flex-col md:flex-row md:items-end justify-between gap-8 animate-fade-in" style={{ animationDelay: "0ms" }}>
            <div className="max-w-2xl">
              <h1 className="text-5xl md:text-7xl font-extrabold tracking-tight mb-6 bg-clip-text text-transparent bg-gradient-to-br from-foreground via-foreground/90 to-foreground/50">
                Workspaces
              </h1>
              <p className="text-lg md:text-xl text-muted-foreground leading-relaxed font-light">
                Discover and join collaborative environments tailored for your team's unique workflows and projects.
              </p>
            </div>

            <div className="w-full md:w-96 shrink-0 relative group animate-fade-in" style={{ animationDelay: "100ms" }}>
              <div className="absolute inset-0 bg-gradient-to-r from-blue-500/10 to-primary/10 rounded-2xl blur-xl transition-opacity opacity-0 group-hover:opacity-100 duration-500 pointer-events-none" />
              <div className="relative flex items-center bg-card/50 border border-border rounded-2xl p-1 backdrop-blur-md focus-within:border-primary/30 focus-within:bg-accent/50 transition-all duration-300 shadow-sm hover:shadow-md">
                <Search className="ml-3 h-5 w-5 text-muted-foreground" />
                <Input
                  type="text"
                  placeholder="Search spaces..."
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  className="h-12 border-0 bg-transparent text-foreground placeholder:text-muted-foreground focus-visible:ring-0 focus-visible:ring-offset-0 text-base"
                />
              </div>
            </div>
          </div>

          {filteredWorkspaces.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-32 animate-fade-in text-center border border-border rounded-3xl bg-card/30 backdrop-blur-sm" style={{ animationDelay: "200ms" }}>
              <div className="w-16 h-16 mb-6 rounded-2xl bg-muted flex items-center justify-center border border-border">
                <Search className="h-8 w-8 text-muted-foreground" />
              </div>
              <h3 className="text-xl font-medium text-foreground mb-2">No workspaces found</h3>
              <p className="text-muted-foreground max-w-sm">
                We couldn't find any workspaces matching "{searchQuery}". Try adjusting your search terms.
              </p>
            </div>
          ) : (
            <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
              {filteredWorkspaces.map((workspace, index) => (
                <a
                  key={workspace.id}
                  href={`/workspace/${workspace.id}`}
                  className="group relative flex flex-col rounded-3xl bg-card border border-border hover:border-primary/30 transition-all duration-500 animate-fade-in overflow-hidden hover:-translate-y-1 hover:shadow-[0_8px_30px_rgb(0,0,0,0.08)] hover:shadow-blue-500/5"
                  style={{ animationDelay: `${150 + index * 50}ms` }}
                >
                  <div className="relative h-32 w-full overflow-hidden">
                    <div className="absolute inset-0 bg-foreground/5 group-hover:bg-transparent transition-colors duration-500 z-10" />
                    <img 
                      src={workspace.metadata.banner_url}
                      alt={`${workspace.name} banner`}
                      className="h-full w-full object-cover transition-transform duration-700 group-hover:scale-110"
                    />
                    <div className="absolute inset-0 bg-gradient-to-t from-card via-transparent to-transparent z-10" />
                  </div>
                  
                  <div className="relative px-6 pb-6 pt-2 flex-1 flex flex-col bg-card">
                    <div className="absolute -top-10 left-6 z-20">
                      <div 
                        className="h-16 w-16 rounded-2xl overflow-hidden shadow-md border-4 border-card transition-transform duration-500 group-hover:scale-105 group-hover:-rotate-3"
                        style={{ backgroundColor: workspace.metadata.background_color }}
                      >
                        <img 
                          src={workspace.metadata.icon_ref}
                          alt={workspace.name}
                          className="h-full w-full object-cover mix-blend-overlay opacity-90"
                        />
                      </div>
                    </div>
                    
                    <div className="mt-8 flex-1">
                      <h3 className="text-xl font-bold mb-2 text-foreground group-hover:text-primary transition-colors duration-300 tracking-tight">
                        {workspace.name}
                      </h3>
                      <p className="text-sm text-muted-foreground line-clamp-3 leading-relaxed font-light transition-colors duration-300">
                        {workspace.metadata.description}
                      </p>
                    </div>
                    
                    <div className="mt-6 pt-4 border-t border-border flex items-center justify-between opacity-0 group-hover:opacity-100 transition-opacity duration-300 translate-y-2 group-hover:translate-y-0">
                      <span className="text-xs font-medium text-primary">Enter workspace</span>
                      <div className="h-6 w-6 rounded-full bg-primary/10 flex items-center justify-center">
                        <svg width="12" height="12" viewBox="0 0 12 12" fill="none" xmlns="http://www.w3.org/2000/svg">
                          <path d="M2.5 6H9.5M9.5 6L6 2.5M9.5 6L6 9.5" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" className="text-primary"/>
                        </svg>
                      </div>
                    </div>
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
