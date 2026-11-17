import type { ConversationMessage } from "@/components/chat/conversation"
import type { ReactionId, ReactionUser } from "@/types/chat"

const PREVIEW_USERNAMES = [
  "Ari",
  "Maya",
  "Noah",
  "Zara",
  "Theo",
  "Nina",
  "Ishan",
  "Lena",
]

function makeUsers(reactionId: ReactionId, count: number, offset = 0): ReactionUser[] {
  return Array.from({ length: Math.min(count, PREVIEW_USERNAMES.length) }, (_, index) => ({
    id: `reaction-preview-${reactionId}-${index}`,
    username: PREVIEW_USERNAMES[(index + offset) % PREVIEW_USERNAMES.length],
    role_id: "reaction-preview",
  }))
}

function makeReactionUsers(
  reactions: Partial<Record<ReactionId, number>>,
): Partial<Record<ReactionId, ReactionUser[]>> {
  return Object.fromEntries(
    Object.entries(reactions).map(([reactionId, count], index) => [
      reactionId,
      makeUsers(reactionId as ReactionId, count ?? 0, index),
    ]),
  )
}

export function createReactionPreviewMessages(
  currentUserId: string | null | undefined,
): ConversationMessage[] {
  const now = Date.now()
  const previewSender = { id: "reaction-preview-user", name: "Reaction preview" }
  const currentSender = { id: currentUserId ?? "reaction-preview-current-user", name: "You" }
  const fixtures: Array<{
    content: string
    reactions: Partial<Record<ReactionId, number>>
    myReaction: ReactionId | null
    isCurrentUser: boolean
  }> = [
    {
      content: "No reactions, hover to add one",
      reactions: {},
      myReaction: null,
      isCurrentUser: false,
    },
    {
      content: "One reaction",
      reactions: { "👍": 1 },
      myReaction: null,
      isCurrentUser: false,
    },
    {
      content: "Your reaction is selected",
      reactions: { "❤️": 1 },
      myReaction: "❤️",
      isCurrentUser: false,
    },
    {
      content: "A mixed reaction summary",
      reactions: { "😂": 2, "🎉": 4, "😮": 1 },
      myReaction: null,
      isCurrentUser: true,
    },
    {
      content: "More emoji types than the summary can show",
      reactions: { "👍": 6, "❤️": 3, "😂": 12, "🎉": 4, "😮": 2, "👎": 1 },
      myReaction: "😂",
      isCurrentUser: true,
    },
    {
      content: "Large totals",
      reactions: { "👍": 128, "❤️": 64, "😂": 32 },
      myReaction: "👍",
      isCurrentUser: false,
    },
  ]

  return fixtures.map((fixture, index) => ({
    id: `reaction-preview-message-${index}`,
    sender: fixture.isCurrentUser ? currentSender : previewSender,
    content: fixture.content,
    typeOf: "text",
    timestamp: new Date(now + index * 30_000),
    isCurrentUser: fixture.isCurrentUser,
    animateEntrance: false,
    reactions: fixture.reactions,
    myReaction: fixture.myReaction,
    previewReactionUsers: makeReactionUsers(fixture.reactions),
  }))
}
