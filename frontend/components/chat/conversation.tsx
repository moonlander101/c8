"use client"

import { Send, User, Bot, SendHorizonalIcon, ArrowUp, ArrowUpIcon } from "lucide-react"
import { cn } from "@/lib/utils"
import { useEffect, useRef, useState, KeyboardEvent } from "react"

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
  const [messagesByChat, setMessagesByChat] = useState<Record<string, Message[]>>({
    [chatId]: initialMessages,
  })
  const [input, setInput] = useState("")
  const scrollRef = useRef<HTMLDivElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  const messages = messagesByChat[chatId] || []

  useEffect(() => {
    setMessagesByChat((prev) => ({
      ...prev,
      [chatId]: initialMessages,
    }))
  }, [chatId, initialMessages])

  useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight
    }
  }, [messages])

  // Auto-resize textarea
  useEffect(() => {
    const textarea = textareaRef.current
    if (textarea) {
      textarea.style.height = 'auto'
      const newHeight = Math.min(textarea.scrollHeight, 200)
      textarea.style.height = `${newHeight}px`
    }
  }, [input])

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

  const handleKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  return (
    <div className={cn("flex h-full flex-col min-w-0", className)}>
      <div ref={scrollRef} className="flex-1 overflow-y-auto px-8.5 py-4 space-y-5 min-h-0">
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
              className={cn(
                "flex gap-3 animate-in fade-in slide-in-from-bottom-2 duration-300",
                message.isCurrentUser && "flex-row-reverse"
              )}
              style={{ animationDelay: `${index * 50}ms` }}
            >
              {/* Avatar */}
              <div className="shrink-0 mt-0.5">
                {message.isCurrentUser ? (
                  <div className="flex h-8 w-8 items-center justify-center rounded-full bg-primary text-primary-foreground">
                    <User className="h-4 w-4" />
                  </div>
                ) : (
                  <div className="flex h-8 w-8 items-center justify-center rounded-full bg-muted text-muted-foreground">
                    <Bot className="h-4 w-4" />
                  </div>
                )}
              </div>

              {/* Bubble + meta */}
              <div
                className={cn(
                  "flex flex-col min-w-0 max-w-[72%] w-full",
                  message.isCurrentUser && "items-end"
                )}
              >
                <div
                  className={cn(
                    "flex items-baseline gap-2 mb-1",
                    message.isCurrentUser && "flex-row-reverse"
                  )}
                >
                  <span className="font-medium text-xs text-foreground">{message.sender.name}</span>
                  <span className="text-[11px] text-muted-foreground shrink-0">{message.timestamp}</span>
                </div>
                <div
                  className={cn(
                    "rounded-2xl px-4 py-2.5 text-sm leading-relaxed whitespace-pre-wrap break-words min-w-0 w-full",
                    message.isCurrentUser
                      ? "bg-primary text-primary-foreground rounded-tr-sm"
                      : "bg-muted text-foreground rounded-tl-sm"
                  )}
                >
                  {message.content}
                </div>
              </div>
            </div>
          ))
        )}
      </div>

      {/* Input area */}
      <div className="shrink-0 px-6 py-4">
        <div className="relative flex items-end rounded-xl border border-input bg-input focus-within:ring-2 focus-within:ring-primary/50">
          <textarea
            ref={textareaRef}
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Type a message..."
            rows={1}
            className="flex-1 min-h-[44px] max-h-[200px] px-4 py-3 pr-14 bg-transparent text-foreground placeholder:text-muted-foreground/60 focus-visible:outline-none resize-none overflow-hidden text-sm"
            style={{ height: '44px' }}
          />
          <button
            onClick={handleSend}
            disabled={!input.trim()}
            className={cn(
              "absolute right-2 bottom-1.5 flex h-8 w-8 items-center justify-center rounded-lg transition-all duration-150",
              input.trim()
                ? "bg-primary text-primary-foreground hover:bg-primary/90 cursor-pointer"
                : "bg-muted text-muted-foreground cursor-not-allowed"
            )}
          >
            <ArrowUpIcon className="h-5 w-5" />
          </button>
        </div>
        <p className="mt-1.5 text-[11px] text-muted-foreground/60 text-center">
          Press <kbd className="font-mono">Enter</kbd> to send · <kbd className="font-mono">Shift+Enter</kbd> for new line
        </p>
      </div>
    </div>
  )
}
