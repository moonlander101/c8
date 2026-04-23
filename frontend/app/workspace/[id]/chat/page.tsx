"use client"

import { ChatLayout } from "@/components/chat/chat-layout"
import { Conversation } from "@/components/chat/conversation"
import { useFetchCategories, useFetchMessages } from "@/repositories/chat.repository"
import { useMemo, useState } from "react"
import { useWorkspace } from "@/contexts/workspace"

export default function ChatPage() {
  const workspace = useWorkspace()
  const [selectedChatId, setSelectedChatId] = useState<string | null>(null)

  const { data: categories = [], isLoading } = useFetchCategories(workspace?.id!)

  const selectedChannel = useMemo(() => {
    if (!selectedChatId) return null
    for (const cat of categories) {
      const ch = cat.channels.find(c => c.id === selectedChatId)
      if (ch) return { ...ch, categoryId: cat.id }
    }
    return null
  }, [categories, selectedChatId])

  const { data: messagesData, isLoading: messagesLoading } = useFetchMessages(
    workspace?.id ?? null,
    selectedChannel?.categoryId ?? null,
    selectedChannel?.id ?? null,
  )

  return (
    <ChatLayout
      selectedChatId={selectedChatId ?? undefined}
      onChatSelect={setSelectedChatId}
      chatName={selectedChannel?.name}
      categories={categories}
    >
      {isLoading ? (
        <div className="flex items-center justify-center w-full h-full">
          <p className="text-muted-foreground">Loading channels...</p>
        </div>
      ) : selectedChatId ? (
        messagesLoading ? (
          <div className="flex items-center justify-center w-full h-full">
            <p className="text-muted-foreground">Loading messages...</p>
          </div>
        ) : (
          <Conversation
            chatId={selectedChatId}
            initialMessages={(messagesData?.messages ?? []).map(m => ({
              id: m.id,
              sender: { name: m.user.username },
              content: m.content,
              timestamp: new Date(m.created_at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
              isCurrentUser: false,
            }))}
          />
        )
      ) : (
        <div className="flex items-center justify-center w-full h-full">
          <div className="text-center">
            <h2 className="text-xl font-semibold mb-2">Select a chat</h2>
            <p className="text-muted-foreground">Choose a conversation from the sidebar to start chatting</p>
          </div>
        </div>
      )}
    </ChatLayout>
  )
}