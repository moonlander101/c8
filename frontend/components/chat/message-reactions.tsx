"use client"

import * as React from "react"
import { SmilePlus } from "lucide-react"
import { useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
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
import { REACTION_IDS, type ReactionId } from "@/types/chat"

interface MessageReactionsProps {
  messageId: string
  channelId: string
  reactions: Partial<Record<ReactionId, number>>
  myReaction: ReactionId | null
  isCurrentUser: boolean
  disabled: boolean
}

interface ReactionChipProps {
  messageId: string
  reactionId: ReactionId
  count: number
  reacted: boolean
  disabled: boolean
  onToggle: (reactionId: ReactionId) => void
}

function ReactionChip({
  messageId,
  reactionId,
  count,
  reacted,
  disabled,
  onToggle,
}: ReactionChipProps) {
  const queryClient = useQueryClient()
  const [open, setOpen] = React.useState(false)
  const reactionUsers = useReactionUsers(messageId, reactionId, open)
  const users = reactionUsers.data?.pages.flatMap((page) => page.users) ?? []
  const totalCount = reactionUsers.data?.pages[0]?.total_count ?? count
  const names = users.slice(0, 5).map((user) => user.username)

  const prefetchUsers = () => {
    void queryClient.prefetchInfiniteQuery(reactionUsersQueryOptions(messageId, reactionId))
  }

  const tooltipText = names.length > 0
    ? `${names.join(", ")}${totalCount > names.length ? ` and ${totalCount - names.length} more` : ""}`
    : `${count} ${count === 1 ? "person" : "people"} reacted`

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <div
        className={cn(
          "inline-flex h-7 overflow-hidden rounded-full border bg-background/80 shadow-sm backdrop-blur-sm transition-colors",
          reacted
            ? "border-primary/45 bg-primary/10 text-foreground"
            : "border-border/80 text-muted-foreground hover:border-primary/30 hover:text-foreground",
        )}
      >
        <button
          type="button"
          onClick={() => onToggle(reactionId)}
          disabled={disabled}
          aria-label={`${reacted ? "Remove" : "Add"} ${reactionId} reaction`}
          aria-pressed={reacted}
          className="flex w-8 items-center justify-center text-[15px] transition-colors hover:bg-primary/10 disabled:cursor-not-allowed disabled:opacity-60"
        >
          {reactionId}
        </button>
        <Tooltip>
          <TooltipTrigger asChild>
            <button
              type="button"
              onClick={() => setOpen(true)}
              onMouseEnter={prefetchUsers}
              onFocus={prefetchUsers}
              aria-label={`View ${count} ${reactionId} reactions`}
              className="min-w-7 border-l border-current/10 px-2 text-[11px] font-semibold tabular-nums transition-colors hover:bg-primary/10"
            >
              {count}
            </button>
          </TooltipTrigger>
          <TooltipContent sideOffset={6}>{tooltipText}</TooltipContent>
        </Tooltip>
      </div>

      <DialogContent className="max-h-[min(34rem,calc(100vh-2rem))] overflow-hidden sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <span className="text-xl" aria-hidden>{reactionId}</span>
            Reactions
          </DialogTitle>
          <DialogDescription>
            {totalCount} {totalCount === 1 ? "person has" : "people have"} reacted to this message.
          </DialogDescription>
        </DialogHeader>

        <div className="-mx-1 max-h-80 space-y-1 overflow-y-auto px-1">
          {reactionUsers.isPending ? (
            <div className="space-y-2 py-1" aria-label="Loading reactions">
              {[0, 1, 2].map((item) => (
                <div key={item} className="h-10 animate-pulse rounded-lg bg-muted" />
              ))}
            </div>
          ) : reactionUsers.isError ? (
            <p className="rounded-lg bg-destructive/10 px-3 py-2 text-sm text-destructive">
              Couldn&apos;t load the people who reacted.
            </p>
          ) : users.length === 0 ? (
            <p className="py-6 text-center text-sm text-muted-foreground">No reactions to show.</p>
          ) : (
            users.map((user) => (
              <div key={user.id} className="flex items-center gap-3 rounded-lg px-2 py-2 hover:bg-muted/70">
                <div className="flex size-8 shrink-0 items-center justify-center rounded-full bg-primary/12 text-xs font-semibold text-primary">
                  {user.username.slice(0, 1).toUpperCase()}
                </div>
                <span className="min-w-0 truncate text-sm font-medium">{user.username}</span>
              </div>
            ))
          )}
        </div>

        {reactionUsers.hasNextPage && (
          <Button
            type="button"
            variant="outline"
            onClick={() => void reactionUsers.fetchNextPage()}
            disabled={reactionUsers.isFetchingNextPage}
          >
            {reactionUsers.isFetchingNextPage ? "Loading..." : "Load more"}
          </Button>
        )}
      </DialogContent>
    </Dialog>
  )
}

export function MessageReactions({
  messageId,
  channelId,
  reactions,
  myReaction,
  isCurrentUser,
  disabled,
}: MessageReactionsProps) {
  const { sendMessage } = useWebSocket()
  const visibleReactions = REACTION_IDS.filter((reactionId) => (reactions[reactionId] ?? 0) > 0)

  const toggleReaction = (reactionId: ReactionId) => {
    if (disabled) return
    const reacted = myReaction === reactionId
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
          "mt-1.5 flex flex-wrap items-center gap-1",
          isCurrentUser && "justify-end",
        )}
      >
        {visibleReactions.map((reactionId) => (
          <ReactionChip
            key={reactionId}
            messageId={messageId}
            reactionId={reactionId}
            count={reactions[reactionId] ?? 0}
            reacted={myReaction === reactionId}
            disabled={disabled}
            onToggle={toggleReaction}
          />
        ))}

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
                  className="rounded-full border border-transparent text-muted-foreground opacity-55 transition-all hover:border-border hover:bg-background hover:opacity-100 focus-visible:opacity-100 group-hover:opacity-100"
                >
                  <SmilePlus />
                </Button>
              </DropdownMenuTrigger>
            </TooltipTrigger>
            <TooltipContent sideOffset={6}>Add reaction</TooltipContent>
          </Tooltip>
          <DropdownMenuContent
            align={isCurrentUser ? "end" : "start"}
            className="flex w-auto min-w-0 gap-0.5 p-1.5"
          >
            {REACTION_IDS.map((reactionId) => (
              <DropdownMenuItem
                key={reactionId}
                onSelect={() => toggleReaction(reactionId)}
                aria-label={`${myReaction === reactionId ? "Remove" : "Add"} ${reactionId} reaction`}
                className={cn(
                  "flex size-9 cursor-pointer justify-center p-0 text-lg",
                  myReaction === reactionId && "bg-primary/10 ring-1 ring-primary/30",
                )}
              >
                {reactionId}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </TooltipProvider>
  )
}
