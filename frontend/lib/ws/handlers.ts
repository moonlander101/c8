import {
  messageQueryKeys,
  type CachedMessage,
  type MessagesResponse,
} from "@/repositories/chat.repository";
import { setTyping, clearTyping } from "@/lib/typing-store";
import type {
  ChatMessageContent,
  TypingContent,
  WebSocketEvent,
} from "@/types/ws";
import type { QueryClient } from "@tanstack/react-query";

function isChatMessageContent(
  content: unknown,
): content is ChatMessageContent {
  if (typeof content !== "object" || content === null) {
    return false;
  }

  const message = content as Record<string, unknown>;
  const user = message.user;

  return (
    typeof message.id === "string" &&
    typeof message.created_at === "string" &&
    (message.type_of === "text" || message.type_of === "image") &&
    typeof message.content === "string" &&
    typeof message.channel_id === "string" &&
    typeof user === "object" &&
    user !== null &&
    typeof (user as Record<string, unknown>).id === "string" &&
    typeof (user as Record<string, unknown>).username === "string" &&
    typeof (user as Record<string, unknown>).role_id === "string"
  );
}

// TODO: ZOD or something at somepoint instead of ts
function isTypingContent(
  content: unknown,
): content is TypingContent {
  return (
    typeof content === "object" &&
    content !== null &&
    "channel_id" in content &&
    typeof content.channel_id === "string" &&
    "user_id" in content &&
    typeof content.user_id === "string" &&
    "username" in content &&
    typeof content.username === "string" &&
    "typing" in content &&
    typeof content.typing === "boolean"
  );
}

export function handleChatMessage(
  content: unknown,
  queryClient: QueryClient,
) {
  if (!isChatMessageContent(content)) {
    throw new Error("Invalid chat message content");
  }

  const incomingMessage: CachedMessage = {
    ...content,
    source: "websocket",
  };

  const matchingQueries = queryClient.getQueryCache().findAll({
    queryKey: messageQueryKeys.all,
    predicate: ({ queryKey }) =>
      queryKey[3] === content.channel_id && queryKey[4] === 1,
  });

  for (const query of matchingQueries) {
    const requestedCount = typeof query.queryKey[5] === "number"
      ? query.queryKey[5]
      : 50;

    queryClient.setQueryData<MessagesResponse>(query.queryKey, (current) => {
      if (!current || current.messages.some((message) => message.id === content.id)) {
        return current;
      }

      return {
        ...current,
        messages: [incomingMessage, ...current.messages].slice(0, requestedCount),
        total_count: current.total_count + 1,
      };
    });
  }
}

export function handleTyping(content: unknown) {
  if (!isTypingContent(content)) {
    throw new Error("Invalid typing content");
  }

  setTyping(
    content.channel_id,
    content.user_id,
    content.username,
    content.typing,
  );
}

export function handleClose() {
  clearTyping();
}

export function handleMessage(
  messageEvent: MessageEvent,
  queryClient: QueryClient,
) {
  const data = messageEvent.data;

  if (typeof data !== "string" || data.trim() === "") {
    return;
  }

  try {
    const event = JSON.parse(data) as WebSocketEvent;

    if (event.event === "message") {
      handleChatMessage(event.content, queryClient);
    } else if (event.event === "typing") {
      handleTyping(event.content);
    }
  } catch {
    console.error("Invalid WebSocket message:", data);
  }
}

export function handleError() {
  console.warn("WebSocket connection error");
}
