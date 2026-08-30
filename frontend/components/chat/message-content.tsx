"use client"

import { ImageOff } from "lucide-react"
import { Skeleton } from "@/components/ui/skeleton"
import { useMediaUrl } from "@/repositories/chat.repository"
import { cn } from "@/lib/utils"
import type { MessageType } from "@/types/chat"

interface MessageContentProps {
  content: string
  typeOf: MessageType
  isCurrentUser: boolean
}

export function MessageContent({ content, typeOf, isCurrentUser }: MessageContentProps) {
  if (typeOf === "image") {
    return <MessageImage mediaId={content} />
  }

  return (
    <div
      className={cn(
        "rounded-2xl px-4 py-2.5 text-sm leading-relaxed whitespace-pre-wrap wrap-break-word min-w-0 w-fit",
        isCurrentUser
          ? "bg-primary text-primary-foreground rounded-tr-sm"
          : "bg-muted text-foreground rounded-tl-sm"
      )}
    >
      {content}
    </div>
  )
}

function MessageImage({ mediaId }: { mediaId: string }) {
  const { data: url, isError } = useMediaUrl(mediaId)

  if (isError) {
    return (
      <div className="flex items-center gap-2 rounded-2xl px-4 py-3 bg-muted text-muted-foreground text-sm">
        <ImageOff className="h-4 w-4 shrink-0" />
        <span>Couldn&apos;t load image</span>
      </div>
    )
  }

  if (!url) {
    return <Skeleton className="w-64 h-44 rounded-2xl" />
  }

  return (
    <a href={url} target="_blank" rel="noreferrer" className="block w-fit">
      {/* eslint-disable-next-line @next/next/no-img-element -- presigned URLs expire and are unique per fetch; next/image cannot cache or size them */}
      <img
        src={url}
        alt="Image message"
        className="block max-w-[320px] max-h-60 w-auto h-auto rounded-2xl object-contain"
      />
    </a>
  )
}
