"use client"

import * as React from "react"
import { cn } from "@/lib/utils"

interface ChatItemProps {
  id: string
  name: string
  isActive?: boolean
  onClick?: () => void
}

export function ChatItem({ id, name, isActive = false, onClick }: ChatItemProps) {
  return (
    <div className="relative group">
      <button
        onClick={onClick}
        className={cn(
          "flex w-full items-center gap-3 rounded-md px-2.5 py-2 text-sm transition-all duration-200 cursor-pointer",
          "hover:bg-accent hover:text-accent-foreground",
          "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2",
          isActive && "bg-accent text-accent-foreground"
        )}
      >
        <div className="relative flex items-center justify-center w-3">
          <div
            className={cn(
              "h-2 w-2 rounded-full border-2 transition-all duration-200",
              isActive
                ? "border-muted-foreground bg-primary"
                : "border-muted-foreground bg-background hover:border-foreground"
            )}
          />
        </div>
        <span className="truncate flex-1 text-left transition-colors text-xs">{name}</span>
      </button>
    </div>
  )
}
