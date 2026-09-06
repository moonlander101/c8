import { messageQueryKeys } from "@/repositories/chat.repository";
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
  return (
    typeof content === "object" &&
    content !== null &&
    "channel_id" in content &&
    typeof content.channel_id === "string"
  );
}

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

  void queryClient.invalidateQueries({
    queryKey: messageQueryKeys.all,
    predicate: ({ queryKey }) =>
      queryKey[3] === content.channel_id,
  });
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
