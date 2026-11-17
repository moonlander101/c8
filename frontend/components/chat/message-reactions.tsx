"use client"

import * as React from "react"
import { SmilePlus } from "lucide-react"
import { Popover as PopoverPrimitive } from "radix-ui"
import { useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { useWebSocket } from "@/contexts/websocket"
import { cn } from "@/lib/utils"
import {
  reactionUsersQueryOptions,
  useReactionUsers,
} from "@/repositories/chat.repository"
import { REACTION_IDS, type ReactionId, type ReactionUser } from "@/types/chat"

interface MessageReactionsProps {
  children: React.ReactNode
  messageId: string
  channelId: string
  reactions: Partial<Record<ReactionId, number>>
  myReaction: ReactionId | null
  previewReactionUsers?: Partial<Record<ReactionId, ReactionUser[]>>
  isCurrentUser: boolean
  disabled: boolean
}

interface ReactionSummaryProps {
  messageId: string
  reactions: Partial<Record<ReactionId, number>>
  reactionIds: ReactionId[]
  myReaction: ReactionId | null
  previewReactionUsers?: Partial<Record<ReactionId, ReactionUser[]>>
  isCurrentUser: boolean
}

function ReactionSummary({
  messageId,
  reactions,
  reactionIds,
  myReaction,
  previewReactionUsers,
  isCurrentUser,
}: ReactionSummaryProps) {
  const queryClient = useQueryClient()
  const initialReaction =
    (myReaction && reactionIds.includes(myReaction) ? myReaction : reactionIds[0]) ??
    REACTION_IDS[0]
  const [open, setOpen] = React.useState(false)
  const [selectedReaction, setSelectedReaction] = React.useState<ReactionId>(initialReaction)
  const activeReaction = reactionIds.includes(selectedReaction)
    ? selectedReaction
    : initialReaction
  const hasPreviewUsers = previewReactionUsers !== undefined
  const reactionUsers = useReactionUsers(messageId, activeReaction, open && !hasPreviewUsers)
  const users = hasPreviewUsers
    ? previewReactionUsers[activeReaction] ?? []
    : reactionUsers.data?.pages.flatMap((page) => page.users) ?? []
  const totalCount = reactionIds.reduce(
    (total, reactionId) => total + (reactions[reactionId] ?? 0),
    0,
  )
  const previewReactions = [...reactionIds]
    .sort((left, right) => (reactions[right] ?? 0) - (reactions[left] ?? 0))
    .slice(0, 3)
  const breakdown = reactionIds
    .map((reactionId) => `${reactionId} ${reactions[reactionId] ?? 0}`)
    .join(", ")

  const prefetchSelectedReaction = () => {
    if (hasPreviewUsers) return
    void queryClient.prefetchInfiniteQuery(
      reactionUsersQueryOptions(messageId, activeReaction),
    )
  }

  return (
    <PopoverPrimitive.Root open={open} onOpenChange={setOpen}>
      <PopoverPrimitive.Trigger asChild>
        <button
          type="button"
          onMouseEnter={prefetchSelectedReaction}
          onFocus={prefetchSelectedReaction}
          aria-label={`View ${totalCount} ${totalCount === 1 ? "reaction" : "reactions"}: ${breakdown}`}
          className={cn(
            "inline-flex h-6 items-center gap-1 rounded-full border border-border/70 bg-background/95 px-1.5 text-foreground shadow-[0_2px_8px_rgba(0,0,0,0.14)] backdrop-blur-md transition-colors duration-150 hover:border-foreground/20 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50 motion-reduce:transition-none",
            myReaction && "border-primary/35 bg-primary/10",
          )}
        >
          <span className="flex items-center -space-x-0.5" aria-hidden>
            {previewReactions.map((reactionId) => (
              <span
                key={reactionId}
                className="grid size-4 place-items-center text-[13px] leading-none"
              >
                {reactionId}
              </span>
            ))}
          </span>
          <span className="min-w-3 text-center text-[11px] font-semibold tabular-nums text-muted-foreground">
            {totalCount}
          </span>
        </button>
      </PopoverPrimitive.Trigger>

      <PopoverPrimitive.Portal>
        <PopoverPrimitive.Content
          side="top"
          align={isCurrentUser ? "end" : "start"}
          sideOffset={8}
          collisionPadding={12}
          className="z-50 w-72 rounded-2xl border border-border/70 bg-popover/95 p-2 text-popover-foreground shadow-[0_18px_50px_rgba(0,0,0,0.24)] backdrop-blur-xl outline-none data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95"
        >
          <div className="flex items-center justify-between px-2 pb-2 pt-1">
            <p className="text-xs font-semibold tracking-tight">Reactions</p>
            <p className="text-[10px] font-medium tabular-nums text-muted-foreground">
              {totalCount}
            </p>
          </div>

          <div className="flex overflow-x-auto px-2">
            {reactionIds.map((reactionId) => {
              const isSelected = activeReaction === reactionId
              const isMine = myReaction === reactionId

              return (
                <button
                  key={reactionId}
                  type="button"
                  onClick={() => setSelectedReaction(reactionId)}
                  aria-label={`Show ${reactions[reactionId] ?? 0} ${reactionId} reactions${isMine ? ", including yours" : ""}`}
                  aria-pressed={isSelected}
                  className={cn(
                    "flex h-10 min-w-10 flex-1 shrink-0 items-center justify-center gap-1 border-b px-2 text-sm transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring/50",
                    isSelected
                      ? "border-foreground text-foreground"
                      : "border-border/60 text-muted-foreground hover:text-foreground",
                  )}
                >
                  <span className="text-base leading-none" aria-hidden>{reactionId}</span>
                  <span className="text-[10px] font-semibold tabular-nums">
                    {reactions[reactionId] ?? 0}
                  </span>
                </button>
              )
            })}
          </div>

          <div className="max-h-64 min-h-20 overflow-y-auto py-1">
            {!hasPreviewUsers && reactionUsers.isPending ? (
              <div className="animate-pulse" aria-label="Loading reactions">
                {[0, 1, 2].map((item) => (
                  <div key={item} className="flex items-center gap-2.5 px-2 py-1.5">
                    <span className="size-7 shrink-0 rounded-full bg-muted" />
                    <span className="h-3 w-24 rounded bg-muted" />
                  </div>
                ))}
              </div>
            ) : !hasPreviewUsers && reactionUsers.isError ? (
              <p className="px-3 py-6 text-center text-xs text-destructive">
                Couldn&apos;t load the people who reacted.
              </p>
            ) : users.length === 0 ? (
              <p className="px-3 py-6 text-center text-xs text-muted-foreground">
                No reactions to show.
              </p>
            ) : (
              users.map((user) => (
                <div
                  key={user.id}
                  className="flex items-center gap-2.5 px-2 py-1.5"
                >
                  <div className="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary/12 text-[10px] font-semibold text-primary">
                    {user.username.slice(0, 1).toUpperCase()}
                  </div>
                  <span className="min-w-0 flex-1 truncate text-xs font-medium">
                    {user.username}
                  </span>
                </div>
              ))
            )}
          </div>

          {!hasPreviewUsers && reactionUsers.hasNextPage && (
            <div className="flex justify-end border-t border-border/60 px-2 pt-2">
              <Button
                type="button"
                variant="ghost"
                size="xs"
                onClick={() => void reactionUsers.fetchNextPage()}
                disabled={reactionUsers.isFetchingNextPage}
                className="h-6 px-2 text-[10px]"
              >
                {reactionUsers.isFetchingNextPage ? "Loading..." : "Load more"}
              </Button>
            </div>
          )}

          <PopoverPrimitive.Arrow className="fill-popover" width={12} height={6} />
        </PopoverPrimitive.Content>
      </PopoverPrimitive.Portal>
    </PopoverPrimitive.Root>
  )
}

export function MessageReactions({
  children,
  messageId,
  channelId,
  reactions,
  myReaction,
  previewReactionUsers,
  isCurrentUser,
  disabled,
}: MessageReactionsProps) {
  const { sendMessage } = useWebSocket()
  const isPreview = previewReactionUsers !== undefined
  const [previewState, setPreviewState] = React.useState({ reactions, myReaction })
  const displayedReactions = isPreview ? previewState.reactions : reactions
  const displayedMyReaction = isPreview ? previewState.myReaction : myReaction
  const visibleReactions = REACTION_IDS.filter(
    (reactionId) => (displayedReactions[reactionId] ?? 0) > 0,
  )

  const toggleReaction = (reactionId: ReactionId) => {
    if (disabled) return
    if (isPreview) {
      setPreviewState((current) => {
        const nextReactions = { ...current.reactions }

        if (current.myReaction) {
          const previousCount = Math.max(0, (nextReactions[current.myReaction] ?? 0) - 1)
          if (previousCount === 0) {
            delete nextReactions[current.myReaction]
          } else {
            nextReactions[current.myReaction] = previousCount
          }
        }

        if (current.myReaction === reactionId) {
          return { reactions: nextReactions, myReaction: null }
        }

        nextReactions[reactionId] = (nextReactions[reactionId] ?? 0) + 1
        return { reactions: nextReactions, myReaction: reactionId }
      })
      return
    }

    const reacted = displayedMyReaction === reactionId
    const sent = sendMessage({
      event: "reaction",
      content: {
        message_id: messageId,
        channel_id: channelId,
        reaction_id: reactionId,
        operation: reacted ? "remove" : "add",
      },
    })
    if (!sent) {
      toast.error("Chat is disconnected", {
        description: "Reconnect before changing a reaction.",
      })
    }
  }

  return (
    <TooltipProvider delayDuration={250}>
      <div
        className={cn(
          "flex w-fit max-w-full flex-col",
          isCurrentUser && "items-end",
        )}
      >
        <div className="relative flex w-fit max-w-full flex-col">
          {children}
          <DropdownMenu>
            <Tooltip>
              <TooltipTrigger asChild>
                <DropdownMenuTrigger asChild>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-xs"
                    disabled={disabled}
                    aria-label="Add a reaction"
                    className={cn(
                      "pointer-events-none absolute top-1/2 z-20 size-7 -translate-y-1/2 rounded-full bg-background/95 text-muted-foreground opacity-0 shadow-md ring-1 ring-border/70 backdrop-blur-md transition-[opacity,background-color,color] duration-150 hover:bg-accent hover:text-foreground focus-visible:pointer-events-auto focus-visible:opacity-100 group-focus-within:pointer-events-auto group-focus-within:opacity-100 group-hover:pointer-events-auto group-hover:opacity-100 data-[state=open]:pointer-events-auto data-[state=open]:opacity-100 motion-reduce:transition-none",
                      isCurrentUser ? "-left-9" : "-right-9",
                    )}
                  >
                    <SmilePlus className="size-3.5" />
                  </Button>
                </DropdownMenuTrigger>
              </TooltipTrigger>
              <TooltipContent sideOffset={6}>Add reaction</TooltipContent>
            </Tooltip>
            <DropdownMenuContent
              side="top"
              sideOffset={7}
              align={isCurrentUser ? "end" : "start"}
              className="flex w-auto min-w-0 gap-0.5 rounded-full p-1.5"
            >
              {REACTION_IDS.map((reactionId) => (
                <DropdownMenuItem
                  key={reactionId}
                  onSelect={() => toggleReaction(reactionId)}
                  aria-label={`${displayedMyReaction === reactionId ? "Remove" : "Add"} ${reactionId} reaction`}
                  className={cn(
                    "flex size-8 cursor-pointer justify-center rounded-full p-0 text-base",
                    displayedMyReaction === reactionId && "bg-primary/10 ring-1 ring-primary/35",
                  )}
                >
                  {reactionId}
                </DropdownMenuItem>
              ))}
            </DropdownMenuContent>
          </DropdownMenu>
        </div>

        {visibleReactions.length > 0 && (
          <div
            className={cn(
              "relative z-10 -mt-1.5 flex h-6 px-2",
              isCurrentUser ? "justify-end" : "justify-start",
            )}
          >
            <ReactionSummary
              messageId={messageId}
              reactions={displayedReactions}
              reactionIds={visibleReactions}
              myReaction={displayedMyReaction}
              previewReactionUsers={previewReactionUsers}
              isCurrentUser={isCurrentUser}
            />
          </div>
        )}
      </div>
    </TooltipProvider>
  )
}
