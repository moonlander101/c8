"use client"

import { User, Bot, ArrowUpIcon } from "lucide-react"
import { MessageContent } from "@/components/chat/message-content"
import { MessageReactions } from "@/components/chat/message-reactions"
import { PastedFile } from "@/components/chat/pasted-file"
import { useWorkspace } from "@/contexts/workspace"
import { useWebSocket } from "@/contexts/websocket"
import { cn } from "@/lib/utils"
import { formatDayLabel, formatTime, isSameDay } from "@/lib/dates"
import type { MessageType, ReactionId, ReactionUser } from "@/types/chat"
import { Fragment, useEffect, useMemo, useRef, useState, ChangeEvent, KeyboardEvent, ClipboardEvent, type ReactNode } from "react"
import { messageQueryKeys, useUploadMedia } from "@/repositories/chat.repository"
import { useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"
import TypingIndicator from "./typing-indicator"

const GROUP_GAP_MS = 5 * 60 * 1000
const TYPING_HEARTBEAT_MS = 1000

export interface ConversationMessage {
  id: string
  sender: { id: string; name: string; avatar?: string }
  content: string
  typeOf: MessageType
  timestamp: Date
  isCurrentUser: boolean
  animateEntrance: boolean
  reactions: Partial<Record<ReactionId, number>>
  myReaction: ReactionId | null
  previewReactionUsers?: Partial<Record<ReactionId, ReactionUser[]>>
}

interface ConversationProps {
  chatId: string
  initialMessages?: ConversationMessage[]
  className?: string
}

interface MessageEntranceProps {
  animateOnMount: boolean
  className?: string
  children: ReactNode
}

function MessageEntrance({ animateOnMount, className, children }: MessageEntranceProps) {
  const [shouldAnimate] = useState(animateOnMount)

  return (
    <div
      className={cn(
        "group flex gap-3",
        shouldAnimate && "animate-in fade-in slide-in-from-bottom-2 duration-300",
        className
      )}
    >
      {children}
    </div>
  )
}

export function Conversation({ chatId, initialMessages = [], className }: ConversationProps) {
  const workspace = useWorkspace()
  const queryClient = useQueryClient()
  const { status, sendMessage } = useWebSocket()
  const { mutateAsync: uploadMedia } = useUploadMedia()

  const [input, setInput] = useState("")
  const [inputFiles, setInputFiles] = useState<File[]>([])
  const [errorIndexes, setErrorIndexes] = useState<number[]>([])
  const [isUploading, setIsUploading] = useState(false)
  const [sentTypingEvent, setSentTypingEvent] = useState<boolean>(false);
  const [allowEntranceAnimations, setAllowEntranceAnimations] = useState(false)

  const scrollRef = useRef<HTMLDivElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const typingHeartBeatRef = useRef(0)

  const messages = initialMessages

  const canSend =
    status === "connected" &&
    !!workspace?.id &&
    (!!input.trim() || inputFiles.length > 0) &&
    !isUploading

  const renderItems = useMemo(() => {
    return messages.map((message, index) => {
      let showSeparator = false
      let isGrouped = false

      if (index === 0) {
        showSeparator = true
      } else {
        const prev = messages[index - 1]
        showSeparator = !isSameDay(message.timestamp, prev.timestamp)
        const sameSender =
          prev.isCurrentUser === message.isCurrentUser && prev.sender.id === message.sender.id
        isGrouped =
          !showSeparator &&
          sameSender &&
          message.timestamp.getTime() - prev.timestamp.getTime() <= GROUP_GAP_MS
      }

      return { message, showSeparator, isGrouped }
    })
  }, [messages])

  useEffect(() => {
    if (status !== "connected" || !workspace?.id) return

    const joined = sendMessage({
      event: "join_channel",
      content: {
        server_id: workspace.id,
        channel_id: chatId,
      },
    })
    if (joined) {
      void queryClient.invalidateQueries({
        queryKey: messageQueryKeys.all,
        predicate: ({ queryKey }) => queryKey[3] === chatId,
      })
    }
  }, [chatId, queryClient, sendMessage, status, workspace?.id])

  useEffect(() => {
    typingHeartBeatRef.current = 0
  }, [chatId])

  useEffect(() => {
    const animationFrame = window.requestAnimationFrame(() => {
      setAllowEntranceAnimations(true)
    })

    return () => window.cancelAnimationFrame(animationFrame)
  }, [])

  const handleInputChange = (e: ChangeEvent<HTMLTextAreaElement>) => {
    const value = e.target.value
    setInput(value)

    if (!value.trim() || !workspace?.id || status !== "connected") return
    const now = Date.now()
    if (now - typingHeartBeatRef.current < TYPING_HEARTBEAT_MS) return
    typingHeartBeatRef.current = now

    sendMessage({
      event: "typing",
      content: {
        server_id: workspace.id,
        channel_id: chatId,
        typing: true
      },
    })
    setSentTypingEvent(true);
  }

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

  const handleSend = async () => {
    const content = input.trim()
    if (!workspace?.id || status !== "connected" || isUploading) return
    if (!content && inputFiles.length === 0) return

    if (content && sentTypingEvent) {
      sendMessage({
        event: "typing",
        content: {
          server_id: workspace.id,
          channel_id: chatId,
          typing: false
        },
      })
      setSentTypingEvent(false);
    }

    const serverId = workspace.id

    if (inputFiles.length > 0) {
      setIsUploading(true)
      setErrorIndexes([])

      const results = await Promise.allSettled(
        inputFiles.map((file) => uploadMedia({ file, serverId, channelId: chatId }))
      )

      const uploaded: { mediaId: string; index: number }[] = []
      const failedIndexes: number[] = []
      results.forEach((result, index) => {
        if (result.status === "fulfilled") {
          uploaded.push({ mediaId: result.value.media_id, index })
        } else {
          failedIndexes.push(index)
        }
      })

      let sentCount = 0
      for (const { mediaId } of uploaded) {
        const sent = sendMessage({
          event: "message",
          content: {
            server_id: serverId,
            channel_id: chatId,
            type_of: "image",
            content: mediaId,
          },
        })
        if (!sent) break
        sentCount++
      }

      setIsUploading(false)

      const retryableIndexes = [
        ...failedIndexes,
        ...uploaded.slice(sentCount).map(({ index }) => index),
      ]

      if (retryableIndexes.length > 0) {
        setInputFiles(retryableIndexes.map((index) => inputFiles[index]))
        setErrorIndexes(retryableIndexes.map((_, index) => index))
        if (failedIndexes.length > 0) {
          toast.error(`Failed to upload ${failedIndexes.length} of ${inputFiles.length} images`, {
            description: "They're marked red — press Enter to retry.",
          })
        } else {
          toast.error("Chat disconnected", {
            description: "Unsent images were kept for retry.",
          })
        }
        return
      }

      setInputFiles([])
    }

    if (content) {
      const sent = sendMessage({
        event: "message",
        content: {
          server_id: serverId,
          channel_id: chatId,
          type_of: "text",
          content,
        },
      })

      if (sent) setInput("")
    }
  }

  const handlePaste = (e: ClipboardEvent<HTMLTextAreaElement>) => {
    const files = Array.from(e.clipboardData?.files ?? [])
    if (files.length === 0) return

    e.preventDefault()
    setInputFiles((prev) => [...prev, ...files])
  }

  const removeFile = (index: number) => {
    setInputFiles((prev) => prev.filter((_, i) => i !== index))
    setErrorIndexes((prev) =>
      prev.filter((i) => i !== index).map((i) => (i > index ? i - 1 : i))
    )
  }

  const handleKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  return (
    <div className={cn("flex h-full flex-col min-w-0 w-full", className)}>
      <div ref={scrollRef} className="flex-1 min-h-0 overflow-y-auto px-8.5 py-4">
        {messages.length === 0 ? (
          <div className="flex items-center justify-center h-full text-center">
            <div className="max-w-md">
              <p className="text-muted-foreground">No messages yet. Start a conversation!</p>
            </div>
          </div>
        ) : (
          renderItems.map(({ message, showSeparator, isGrouped }, index) => {
            return (
              <Fragment key={message.id}>
                {showSeparator && (
                  <div className="mt-6 mb-1 flex items-center gap-3">
                    <span className="h-px flex-1 bg-border/60" />
                    <span className="h-1 w-1 rotate-45 bg-primary/50 shrink-0" />
                    <span className="text-[11px] font-medium uppercase tracking-[0.08em] text-muted-foreground shrink-0 whitespace-nowrap">
                      {formatDayLabel(message.timestamp)}
                    </span>
                    <span className="h-1 w-1 rotate-45 bg-primary/50 shrink-0" />
                    <span className="h-px flex-1 bg-border/60" />
                  </div>
                )}
                <MessageEntrance
                  animateOnMount={allowEntranceAnimations && message.animateEntrance}
                  className={cn(
                    message.isCurrentUser && "flex-row-reverse",
                    index > 0 && (showSeparator ? "mt-2" : isGrouped ? "mt-1" : "mt-5")
                  )}
                >
                {/* Avatar / hover-time gutter */}
                {isGrouped ? (
                  <div
                    className={cn(
                      "w-8 shrink-0 flex",
                      message.isCurrentUser ? "justify-end" : "justify-start"
                    )}
                  >
                  </div>
                ) : (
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
                )}

                {/* Bubble + meta */}
                <div
                  className={cn(
                    "flex flex-col min-w-0 max-w-[72%] w-fit",
                    message.isCurrentUser && "items-end"
                  )}
                >
                  {!isGrouped && (
                    <div
                      className={cn(
                        "flex items-baseline gap-2 mb-1",
                        message.isCurrentUser && "flex-row-reverse"
                      )}
                    >
                      <span className="font-medium text-xs text-foreground">{message.sender.name}</span>
                      <span className="text-[11px] text-muted-foreground shrink-0">
                        {formatTime(message.timestamp)}
                      </span>
                    </div>
                  )}
                  <MessageReactions
                    messageId={message.id}
                    channelId={chatId}
                    reactions={message.reactions}
                    myReaction={message.myReaction}
                    previewReactionUsers={message.previewReactionUsers}
                    isCurrentUser={message.isCurrentUser}
                    disabled={status !== "connected"}
                  >
                    <MessageContent
                      content={message.content}
                      typeOf={message.typeOf}
                      isCurrentUser={message.isCurrentUser}
                    />
                  </MessageReactions>
                </div>
                {isGrouped && (
                  <span className="self-center whitespace-nowrap text-[11px] text-muted-foreground/80 opacity-0 pointer-events-none transition-opacity duration-150 group-hover:opacity-100">
                    {formatTime(message.timestamp)}
                  </span>
                )}
                </MessageEntrance>
              </Fragment>
            )
          })
        )}
      </div>

      {/* Input area */}
      <div className="relative w-full min-w-0 max-w-full shrink-0 px-6 py-4">
        <TypingIndicator channelId={chatId}/>
        <div className="relative flex w-full min-w-0 max-w-full flex-col items-end overflow-hidden rounded-xl border border-input bg-input focus-within:ring-2 focus-within:ring-primary/50">
          {inputFiles.length > 0 && (
            <div className="w-full min-w-0 max-w-full touch-pan-x overflow-x-auto overflow-y-hidden overscroll-x-contain [contain:inline-size]">
              <div className="flex w-max min-w-full items-center gap-2 px-2 py-2">
                {inputFiles.map((file, index) => (
                  <PastedFile
                    key={index}
                    file={file}
                    onRemove={() => removeFile(index)}
                    status={
                      isUploading
                        ? "uploading"
                        : errorIndexes.includes(index)
                          ? "error"
                          : undefined
                    }
                    style={{ animationDelay: `${index * 40}ms` }}
                  />
                ))}
              </div>
            </div>
          )}
          <div className="h-full w-full min-w-0">
            <textarea
            ref={textareaRef}
            value={input}
            onChange={handleInputChange}
            onKeyDown={handleKeyDown}
            onPaste={handlePaste}
            placeholder={status === "connected" ? "Type a message..." : "Chat is disconnected"}
            disabled={status !== "connected"}
            rows={1}
            className="flex-1 min-h-11 max-h-50 px-4 py-3 pr-14 bg-transparent text-foreground placeholder:text-muted-foreground/60 focus-visible:outline-none resize-none overflow-hidden text-sm w-full"
            style={{ height: '44px' }}
            />
            <button
              onClick={handleSend}
              disabled={!canSend}
              className={cn(
                "absolute right-2 bottom-1.5 flex h-8 w-8 items-center justify-center rounded-lg transition-all duration-150",
                canSend
                  ? "bg-primary text-primary-foreground hover:bg-primary/90 cursor-pointer"
                  : "bg-muted text-muted-foreground cursor-not-allowed"
              )}
            >
              <ArrowUpIcon className="h-5 w-5" />
            </button>
          </div>
        </div>
        <p className="mt-1.5 text-[11px] text-muted-foreground/60 text-center">
          {status === "connected" ? (
            <>Press <kbd className="font-mono">Enter</kbd> to send · <kbd className="font-mono">Shift+Enter</kbd> for new line</>
          ) : status === "connecting" ? (
            "Connecting to chat..."
          ) : (
            "Chat is disconnected"
          )}
        </p>
      </div>
    </div>
  )
}
