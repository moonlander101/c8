"use client"

import * as React from "react"
import { useParams } from "next/navigation"
import { ChatLayout } from "@/components/chat/chat-layout"
import { Conversation } from "@/components/chat/conversation"
import { useFetchCategories } from "@/repositories/chat.repository"

export default function ChatPage() {
  const params = useParams<{ id: string }>()
  const [selectedChatId, setSelectedChatId] = React.useState<string | null>(null)

  const { data: categories = [], isLoading } = useFetchCategories(params.id)

  const selectedChannel = React.useMemo(() => {
    if (!selectedChatId) return null
    for (const cat of categories) {
      const ch = cat.channels.find(c => c.id === selectedChatId)
      if (ch) return ch
    }
    return null
  }, [categories, selectedChatId])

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
        <Conversation chatId={selectedChatId} />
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
