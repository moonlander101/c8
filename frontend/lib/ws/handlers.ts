import { messageQueryKeys } from "@/repositories/chat.repository";
import type {
  ChatMessageContent,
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
    }
  } catch {
    console.error("Invalid WebSocket message:", data);
  }
}

export function handleError(error: Event) {
  console.error("WebSocket error:", error);
}
