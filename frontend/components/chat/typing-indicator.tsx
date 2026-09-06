"use client"

import { useEffect, useState } from "react"
import { useAuth } from "@/hooks/use-auth"
import { useTypingUsers, type TypingUser } from "@/hooks/use-typing-users"
import { cn } from "@/lib/utils"

const MAX_AVATARS = 3

function typingLabel(users: TypingUser[]) {
  if (users.length === 1) return `${users[0].username} is typing...`
  if (users.length === 2) return `${users[0].username} and ${users[1].username} are typing...`
  return `${users.length} people are typing...`
}

function TypingAvatar({ username, index }: { username: string; index: number }) {
  const initial = username.trim().charAt(0).toUpperCase() || "?"

  return (
    <div
      className={cn(
        "flex h-6 w-6 shrink-0 animate-in zoom-in-75 fill-mode-backwards items-center justify-center rounded-full bg-primary-foreground text-[11px] font-medium text-primary duration-200",
        index > 0 && "-ml-1.5"
      )}
      style={{ animationDelay: `${index * 50}ms` }}
    >
      {initial}
    </div>
  )
}

function TypingDots() {
  return (
    <span aria-hidden="true" className="flex items-center gap-1">
      {[0, 1, 2].map((i) => (
        <span
          key={i}
          className="typing-dot h-1.5 w-1.5 rounded-full bg-muted-foreground"
          style={{ animationDelay: `${i * 150}ms` }}
        />
      ))}
    </span>
  )
}

export default function TypingIndicator({ channelId }: { channelId: string }) {
  const { userId } = useAuth()
  const typingUsers = useTypingUsers(channelId, userId)

  const [shownUsers, setShownUsers] = useState<TypingUser[]>(typingUsers)
  if (typingUsers.length > 0 && typingUsers !== shownUsers) {
    setShownUsers(typingUsers)
  }
  const exiting = typingUsers.length === 0 && shownUsers.length > 0

  useEffect(() => {
    if (!exiting) return
    const timer = setTimeout(() => setShownUsers([]), 400)
    return () => clearTimeout(timer)
  }, [exiting])

  const visible = shownUsers.slice(0, MAX_AVATARS)
  const overflow = shownUsers.length - visible.length

  return (
    <div className="pointer-events-none absolute inset-x-0 bottom-[calc(100%-0.625rem)] z-10 flex justify-center">
      {shownUsers.length > 0 && (
        <div
          role="status"
          aria-live="polite"
          title={exiting ? undefined : typingLabel(shownUsers)}
          onAnimationEnd={(event) => {
            if (exiting && event.target === event.currentTarget) {
              setShownUsers([])
            }
          }}
          className={cn(
            "pointer-events-auto inline-flex h-7 items-center gap-1.5 rounded-full bg-accent pl-1 pr-2.5 shadow-sm backdrop-blur-sm duration-300",
            exiting
              ? "animate-out fade-out slide-out-to-bottom-1 fill-mode-forwards"
              : "animate-in fade-in slide-in-from-bottom-1"
          )}
        >
          <span className="flex items-center">
            {visible.map((user, index) => (
              <TypingAvatar key={user.id} username={user.username} index={index} />
            ))}
            {overflow > 0 && (
              <div
                className="-ml-1.5 flex h-5 min-w-5 shrink-0 animate-in zoom-in-75 fill-mode-backwards items-center justify-center rounded-full bg-primary-foreground px-1 text-[11px] font-medium text-primary duration-200"
                style={{ animationDelay: `${visible.length * 50}ms` }}
              >
                +{overflow}
              </div>
            )}
          </span>
          <TypingDots />
          {!exiting && <span className="sr-only">{typingLabel(shownUsers)}</span>}
        </div>
      )}
    </div>
  )
}
