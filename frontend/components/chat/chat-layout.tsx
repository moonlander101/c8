"use client"

import { SidebarTrigger, SidebarInset } from "@/components/ui/sidebar"
import { ChatSidebar } from "@/components/chat/chat-sidebar"

interface ChatLayoutProps {
  children: React.ReactNode
  selectedChatId?: string
  onChatSelect?: (chatId: string) => void
  chatName?: string
}

export function ChatLayout({ children, selectedChatId, onChatSelect, chatName }: ChatLayoutProps) {
  return (
    <div className="flex h-screen w-screen overflow-hidden">
      <ChatSidebar selectedChatId={selectedChatId} onChatSelect={onChatSelect} />
      <SidebarInset className="h-screen min-w-0">
        <div className="flex flex-col h-full min-w-0">
          <header className="flex h-14 shrink-0 items-center gap-2 px-4">
            <SidebarTrigger className="-ml-1" />
            <div className="h-4 w-px bg-border" />
            <h1 className="text-sm font-semibold">{chatName || "Select a chat"}</h1>
          </header>
          <div className="flex-1 min-h-0 overflow-hidden">
            {children}
          </div>
        </div>
      </SidebarInset>
    </div>
  )
}
