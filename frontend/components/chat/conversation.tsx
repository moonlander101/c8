"use client"

import * as React from "react"
import { Send, User, Bot } from "lucide-react"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"

interface Message {
  id: string
  sender: { name: string; avatar?: string }
  content: string
  timestamp: string
  isCurrentUser: boolean
}

interface ConversationProps {
  chatId: string
  initialMessages?: Message[]
  className?: string
}

export function Conversation({ chatId, initialMessages = [], className }: ConversationProps) {
  const [messagesByChat, setMessagesByChat] = React.useState<Record<string, Message[]>>({
    [chatId]: initialMessages,
  })
  const [input, setInput] = React.useState("")
  const scrollRef = React.useRef<HTMLDivElement>(null)

  const messages = messagesByChat[chatId] || []

  React.useEffect(() => {
    setMessagesByChat((prev) => ({
      ...prev,
      [chatId]: initialMessages,
    }))
  }, [chatId, initialMessages])

  React.useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight
    }
  }, [messages])

  const handleSend = () => {
    if (!input.trim()) return

    const newMessage: Message = {
      id: Date.now().toString(),
      sender: { name: "You" },
      content: input.trim(),
      timestamp: new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }),
      isCurrentUser: true,
    }

    setMessagesByChat((prev) => ({
      ...prev,
      [chatId]: [...(prev[chatId] || []), newMessage],
    }))
    setInput("")
  }

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  return (
    <div className={cn("flex h-full flex-col min-w-0", className)}>
      <div ref={scrollRef} className="flex-1 overflow-y-auto p-6 space-y-4 min-h-0">
        {messages.length === 0 ? (
          <div className="flex items-center justify-center h-full text-center">
            <div className="max-w-md">
              <p className="text-muted-foreground">No messages yet. Start a conversation!</p>
            </div>
          </div>
        ) : (
          messages.map((message, index) => (
            <div
              key={message.id}
              className="flex gap-3 animate-in fade-in slide-in-from-bottom-2 duration-300"
              style={{ animationDelay: `${index * 50}ms` }}
            >
              <div className="flex-shrink-0">
                {message.isCurrentUser ? (
                  <div className="flex h-9 w-9 items-center justify-center rounded-full bg-primary text-primary-foreground">
                    <User className="h-4 w-4" />
                  </div>
                ) : (
                  <div className="flex h-9 w-9 items-center justify-center rounded-full bg-muted-foreground/10 text-foreground">
                    <Bot className="h-4 w-4" />
                  </div>
                )}
              </div>
              <div className="flex-1 min-w-0 max-w-full">
                <div className="flex items-baseline gap-2">
                  <span className="font-medium text-sm text-foreground truncate">{message.sender.name}</span>
                  <span className="text-xs text-muted-foreground flex-shrink-0">{message.timestamp}</span>
                </div>
                <div className="mt-1 text-sm leading-relaxed break-words overflow-wrap-anywhere whitespace-pre-wrap">
                  {message.content}
                </div>
              </div>
            </div>
          ))
        )}
      </div>

      <div className="shrink-0 border-t border-border p-4">
        <div className="flex gap-2">
          <Input
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={handleKeyPress}
            placeholder="Type a message..."
            className="flex-1 min-w-0"
          />
          <Button onClick={handleSend} size="default" disabled={!input.trim()}>
            <Send className="h-4 w-4" />
          </Button>
        </div>
      </div>
    </div>
  )
}
