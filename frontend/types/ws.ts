import type { Message, ReactionId } from "@/types/chat";

export type WebSocketEvent<TContent = unknown> = {
  event: string;
  content: TContent;
};

export type ChatMessageContent = Message;

export type SendChatMessageEvent = WebSocketEvent<{
  server_id: string;
  channel_id: string;
  type_of: "text" | "image";
  content: string;
}> & {
  event: "message";
};

export type JoinChannelEvent = WebSocketEvent<{
  server_id: string;
  channel_id: string;
}> & {
  event: "join_channel";
};

export type TypingContent = {
  server_id: string;
  channel_id: string;
  user_id: string;
  username: string;
  typing: boolean;
};

export type SendTypingEvent = WebSocketEvent<{
  server_id: string;
  channel_id: string;
  typing: boolean;
}> & {
  event: "typing";
};

export type SendReactionEvent = WebSocketEvent<{
  message_id: string;
  channel_id: string;
  reaction_id: ReactionId;
  operation: "add" | "remove";
}> & {
  event: "reaction";
};

export type ReactionChangedContent = {
  message_id: string;
  channel_id: string;
  reaction_id: ReactionId;
  user_id: string;
  operation: "add" | "remove";
  delta: 1 | -1;
};

export type ReactionReplacedContent = {
  message_id: string;
  channel_id: string;
  user_id: string;
  previous_reaction_id: ReactionId;
  current_reaction_id: ReactionId;
};

export type ReactionAckContent = {
  message_id: string;
  reaction_id: ReactionId;
  current_reaction_id: ReactionId | null;
  reacted: boolean;
  changed: boolean;
};

export type ClientWebSocketEvent =
  | SendChatMessageEvent
  | JoinChannelEvent
  | SendTypingEvent
  | SendReactionEvent;
