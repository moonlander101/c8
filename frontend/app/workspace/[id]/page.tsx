"use client"

import { use, useEffect } from "react"
import { useRouter } from "next/navigation"
import { ArrowRight, Loader2 } from "lucide-react"
import { APPS } from "@/types/workspace"
import { useWorkspace } from "@/contexts/workspace"
import { ICON_BY_URN } from "@/lib/workspace-icons"
import { useFetchWorkspaceDetails, type ApiError } from "@/repositories/workspace.repository"
import { toast } from "sonner"
import Link from "next/link"

export default function WorkspacePage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params)
  const router = useRouter()
  const workspace = useWorkspace()
  const { data: details, isLoading: detailsLoading, error } = useFetchWorkspaceDetails(id)

  useEffect(() => {
    if (error && typeof error === "object" && "code" in error) {
      const apiError = error as ApiError
      if (apiError.code === "ACCESS_DENIED" || apiError.code === "UNAUTHORIZED") {
        toast.error("You are not part of this workspace")
        router.push("/workspace")
      }
    }
  }, [error, router])

  const iconRef = workspace?.metadata?.icon_ref || ""
  const isUpload = iconRef.startsWith("http")
  const PresetIcon = !isUpload && iconRef ? ICON_BY_URN[iconRef] : undefined
  const hasBanner = details?.banner_ref && details.banner_ref !== ""

  return (
    <div className="flex h-full w-full flex-col bg-background">
      {detailsLoading ? (
        <div className="flex-1 flex items-center justify-center">
          <Loader2 className="size-8 text-muted-foreground animate-spin" />
        </div>
      ) : error ? null : (
        <>
          {hasBanner ? (
            <div className="relative h-64 md:h-80 w-full overflow-hidden">
              <div 
                className="absolute inset-0 bg-cover bg-center transition-transform duration-700 hover:scale-105"
                style={{ backgroundImage: `url(${details?.banner_ref})` }}
              />
              <div className="absolute inset-0 bg-gradient-to-t from-background via-background/50 to-transparent" />
            </div>
          ) : (
            <div className="relative h-64 md:h-80 w-full overflow-hidden">
              <div 
                className="absolute inset-0 opacity-30"
                style={{ backgroundColor: workspace?.metadata?.background_color || "#3B82F6" }}
              />
              <div className="absolute inset-0 bg-gradient-to-t from-background via-background/80 to-transparent" />
            </div>
          )}

          <div className="-mt-20 px-6 md:px-8 pb-8">
            <div className="max-w-5xl mx-auto">
              <div className="flex items-end gap-6 mb-8">
                <div 
                  className="h-24 w-24 md:h-32 md:w-32 rounded-2xl shadow-2xl border-4 border-background overflow-hidden animate-fade-in flex items-center justify-center"
                  style={{ 
                    animationDelay: "0ms",
                    backgroundColor: workspace?.metadata?.background_color || "#3B82F6"
                  }}
                >
                  {isUpload ? (
                    <img 
                      src={iconRef} 
                      alt={workspace?.name}
                      className="h-full w-full object-cover"
                    />
                  ) : PresetIcon ? (
                    <PresetIcon className="h-12 w-12 text-white" />
                  ) : (
                    <span className="text-4xl font-semibold text-white">{workspace?.name.charAt(0).toUpperCase()}</span>
                  )}
                </div>
                <div className="flex-1 pb-2 animate-fade-in" style={{ animationDelay: "100ms" }}>
                  <h1 className="text-4xl md:text-5xl font-bold tracking-tight mb-2">
                    {workspace?.name}
                  </h1>
                  {workspace?.metadata?.description && (
                    <p className="text-lg text-muted-foreground max-w-2xl leading-relaxed">
                      {workspace?.metadata.description}
                    </p>
                  )}
                </div>
              </div>

              <div className="animate-fade-in" style={{ animationDelay: "200ms" }}>
                <h2 className="text-sm font-semibold uppercase tracking-wider text-muted-foreground mb-4 pl-1">
                  Applications
                </h2>
                
                <div className="grid gap-3">
                  {Object.values(APPS).map((app) => {
                    const Icon = app.icon
                    return (
                      <Link
                        key={app.id}
                        href={`/workspace/${workspace?.id}/${app.id}`}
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
                      </Link>
                    )
                  })}
                </div>
              </div>
            </div>
          </div>
        </>
      )}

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
