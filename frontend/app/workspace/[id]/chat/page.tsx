"use client"

import { ChatLayout } from "@/components/chat/chat-layout"
import { Conversation } from "@/components/chat/conversation"
import { useFetchCategories, useFetchMessages } from "@/repositories/chat.repository"
import { useMemo, useState } from "react"
import { useWorkspace } from "@/contexts/workspace"
import { useAuth } from "@/hooks/use-auth"
import type { Category } from "@/types/chat"
import { createReactionPreviewMessages } from "@/lib/dev/reaction-preview"

function findSelectedChannel(categories: Category[], selectedChatId: string | null) {
  if (!selectedChatId) return null

  for (const category of categories) {
    const channel = category.channels.find(channel => channel.id === selectedChatId)
    if (channel) return { ...channel, categoryId: category.id }
  }

  return null
}

export default function ChatPage() {
  const workspace = useWorkspace()
  const {userId} = useAuth()
  const [selectedChatId, setSelectedChatId] = useState<string | null>(null)
  const showReactionPreview =
    process.env.NODE_ENV === "development" &&
    typeof window !== "undefined" &&
    new URLSearchParams(window.location.search).get("mockReactions") === "1"

  const { data: categories = [], isLoading } = useFetchCategories(workspace?.id ? workspace?.id : "")

  const selectedChannel = findSelectedChannel(categories, selectedChatId)

  const { data: messagesData, isLoading: messagesLoading } = useFetchMessages(
    workspace?.id ?? null,
    selectedChannel?.categoryId ?? null,
    selectedChannel?.id ?? null,
  )

  const initialMessages = useMemo(() => {
    const messages = [...(messagesData?.messages ?? [])]
        .sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime())
        .map((m) => ({
          id: m.id,
          sender: { id: m.user.id, name: m.user.username },
          content: m.content,
          typeOf: m.type_of,
          timestamp: new Date(m.created_at),
          isCurrentUser: m.user.id === userId,
          animateEntrance: m.source === "websocket",
          reactions: m.reactions,
          myReaction: m.my_reaction,
        }))

    return showReactionPreview
      ? [...messages, ...createReactionPreviewMessages(userId)]
      : messages
  }, [messagesData, showReactionPreview, userId])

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
            key={selectedChatId}
            chatId={selectedChatId}
            initialMessages={initialMessages}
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
