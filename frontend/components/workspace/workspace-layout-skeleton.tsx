"use client"

import { Skeleton } from "@/components/ui/skeleton"

export function WorkspaceLayoutSkeleton() {
  return (
    <div className="flex h-screen w-screen overflow-hidden bg-background">
      {/* Left Sidebar Skeleton */}
      <div className="flex w-18 flex-col items-center gap-2 py-4 bg-card border-r border-border z-30 shadow-sm">
        <div className="flex flex-col bg-accent p-1.5 rounded-2xl gap-1">
          <Skeleton className="h-11 w-11 rounded-xl" />
          <Skeleton className="h-11 w-11 rounded-xl" />
          <Skeleton className="h-11 w-11 rounded-xl" />
          <Skeleton className="h-11 w-11 rounded-xl" />
          <Skeleton className="h-11 w-11 rounded-xl" />
        </div>

        <div className="h-px w-8 bg-border my-2" />

        <div className="flex flex-col gap-2 flex-1 w-full items-center">
          <Skeleton className="h-12 w-12 rounded-[20px]" />
          <Skeleton className="h-12 w-12 rounded-[20px]" />
          <Skeleton className="h-12 w-12 rounded-[20px]" />
          <Skeleton className="h-12 w-12 rounded-[20px] mt-2 opacity-50" />
        </div>
      </div>

      {/* Right Content Area Skeleton */}
      <div className="relative flex min-h-0 flex-1 flex-col bg-muted/20">
        <div className="flex-1 overflow-hidden p-6 md:p-12 lg:p-16">
          <div className="max-w-7xl mx-auto space-y-8">
            <div className="flex items-center justify-between">
              <Skeleton className="h-12 w-full max-w-md rounded-2xl" />
              <div className="hidden sm:flex gap-2">
                <Skeleton className="h-10 w-24 rounded-full" />
                <Skeleton className="h-10 w-24 rounded-full" />
                <Skeleton className="h-10 w-24 rounded-full" />
              </div>
            </div>

            <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
              {Array.from({ length: 8 }).map((_, i) => (
                <div key={i} className="flex flex-col rounded-3xl bg-card border border-border overflow-hidden p-6 shadow-sm">
                  <Skeleton className="h-16 w-16 rounded-2xl mb-6" />
                  <div className="flex-1 space-y-3">
                    <Skeleton className="h-6 w-3/4" />
                    <Skeleton className="h-4 w-full" />
                    <Skeleton className="h-4 w-2/3" />
                    <div className="flex gap-2 pt-2">
                      <Skeleton className="h-5 w-16 rounded-full" />
                      <Skeleton className="h-5 w-12 rounded-full" />
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
