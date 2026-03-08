"use client"

import * as React from "react"
import { SidebarProvider } from "@/components/ui/sidebar"
import { ChatLayout } from "@/components/chat/chat-layout"
import { Conversation } from "@/components/chat/conversation"

interface Message {
  id: string
  sender: { name: string; avatar?: string }
  content: string
  timestamp: string
  isCurrentUser: boolean
}

const mockMessagesByChat: Record<string, Message[]> = {
  "1": [
    {
      id: "1",
      sender: { name: "Design Team" },
      content: "Hey! We've been discussing the new design system approach. What do you think about the color palette we proposed?",
      timestamp: "10:30 AM",
      isCurrentUser: false,
    },
    {
      id: "2",
      sender: { name: "You" },
      content: "I think it's great! The teal accents work really well with the base colors. Have you considered how it will perform in dark mode?",
      timestamp: "10:32 AM",
      isCurrentUser: true,
    },
  ],
  "2": [
    {
      id: "1",
      sender: { name: "Project Team" },
      content: "Sprint planning starts tomorrow. Are you ready with your tickets?",
      timestamp: "9:00 AM",
      isCurrentUser: false,
    },
    {
      id: "2",
      sender: { name: "You" },
      content: "Yes! I've got everything organized in the backlog.",
      timestamp: "9:15 AM",
      isCurrentUser: true,
    },
  ],
}

export default function ChatPage() {
  const [selectedChatId, setSelectedChatId] = React.useState<string>("1")

  return (
    <SidebarProvider>
      <ChatLayout
        selectedChatId={selectedChatId}
        onChatSelect={setSelectedChatId}
      >
        {selectedChatId ? (
          <Conversation chatId={selectedChatId} initialMessages={mockMessagesByChat[selectedChatId] || []} />
        ) : (
          <div className="flex items-center justify-center w-full h-full">
            <div className="text-center">
              <h2 className="text-xl font-semibold mb-2">Select a chat</h2>
              <p className="text-muted-foreground">Choose a conversation from the sidebar to start chatting</p>
            </div>
          </div>
        )}
      </ChatLayout>
    </SidebarProvider>
  )
}
