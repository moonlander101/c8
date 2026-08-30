"use client"

import { SidebarTrigger, SidebarInset } from "@/components/ui/sidebar"
import { ChatSidebar } from "@/components/chat/chat-sidebar"
import type { Category } from "@/types/chat"

interface ChatLayoutProps {
  children: React.ReactNode
  selectedChatId?: string
  onChatSelect?: (chatId: string) => void
  chatName?: string
  categories?: Category[]
}

export function ChatLayout({ children, selectedChatId, onChatSelect, chatName, categories }: ChatLayoutProps) {
  return (
    <div className="flex min-h-0 min-w-0 flex-1 overflow-hidden bg-bacground">
      <ChatSidebar selectedChatId={selectedChatId} onChatSelect={onChatSelect} categories={categories} />
      <SidebarInset className="min-h-0 min-w-0">
        <div className="flex h-full w-full min-w-0 max-w-full flex-col overflow-hidden">
          <header className="flex h-14 shrink-0 items-center gap-2 px-4">
            <SidebarTrigger className="-ml-1" />
            <div className="h-4 w-px bg-border" />
            <h1 className="text-sm font-semibold">{chatName || "Select a chat"}</h1>
          </header>
          <div className="flex w-full min-h-0 min-w-0 max-w-full flex-1 overflow-hidden">
            {children}
          </div>
        </div>
      </SidebarInset>
    </div>
  )
}
