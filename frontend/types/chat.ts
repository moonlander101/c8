export type ChannelType = "text" | "voice"

export type Channel = {
  id: string
  category_id: string
  name: string
  type: ChannelType
  created_at: string
}

export type Category = {
  id: string
  name: string
  icon: string
  created_at: string
  server_id: string
  channels: Channel[]
}

export type MessageType = "text" | "image"

export const REACTION_IDS = ["👍", "❤️", "😂", "🎉", "😮", "👎"] as const

export type ReactionId = (typeof REACTION_IDS)[number]

export type Message = {
  id: string
  created_at: string
  type_of: MessageType
  content: string
  channel_id: string
  reactions: Partial<Record<ReactionId, number>>
  my_reaction: ReactionId | null
  user: {
    id: string
    username: string
    role_id: string
  }
}

export type ReactionUser = Message["user"]

export type ReactionUsersResponse = {
  users: ReactionUser[]
  total_count: number
  next_cursor?: string
}
