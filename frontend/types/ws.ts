export type WebSocketEvent<TContent = unknown> = {
  event: string;
  content: TContent;
};

export type ChatMessageContent = {
  id: string;
  created_at: string;
  type_of: string;
  content: string;
  channel_id: string;
  user_id: string;
};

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

export type ClientWebSocketEvent =
  | SendChatMessageEvent
  | JoinChannelEvent
  | SendTypingEvent;
