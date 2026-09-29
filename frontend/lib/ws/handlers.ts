import {
  messageQueryKeys,
  reactionQueryKeys,
  type CachedMessage,
  type MessagesResponse,
} from "@/repositories/chat.repository";
import { setTyping, clearTyping } from "@/lib/typing-store";
import type {
  ChatMessageContent,
  ReactionAckContent,
  ReactionChangedContent,
  ReactionReplacedContent,
  TypingContent,
  WebSocketEvent,
} from "@/types/ws";
import { REACTION_IDS, type ReactionId } from "@/types/chat";
import type { QueryClient } from "@tanstack/react-query";

function isReactionId(value: unknown): value is ReactionId {
  return typeof value === "string" && (REACTION_IDS as readonly string[]).includes(value);
}

function isChatMessageContent(
  content: unknown,
): content is ChatMessageContent {
  if (typeof content !== "object" || content === null) {
    return false;
  }

  const message = content as Record<string, unknown>;
  const user = message.user;
  const reactions = message.reactions;
  const myReaction = message.my_reaction;

  return (
    typeof message.id === "string" &&
    typeof message.created_at === "string" &&
    (message.type_of === "text" || message.type_of === "image") &&
    typeof message.content === "string" &&
    typeof message.channel_id === "string" &&
    typeof reactions === "object" &&
    reactions !== null &&
    Object.entries(reactions).every(([reactionId, count]) =>
      isReactionId(reactionId) && typeof count === "number" && count > 0
    ) &&
    (myReaction === null || isReactionId(myReaction)) &&
    typeof user === "object" &&
    user !== null &&
    typeof (user as Record<string, unknown>).id === "string" &&
    typeof (user as Record<string, unknown>).username === "string" &&
    typeof (user as Record<string, unknown>).role_id === "string"
  );
}

function isReactionChangedContent(content: unknown): content is ReactionChangedContent {
  if (typeof content !== "object" || content === null) return false;
  const reaction = content as Record<string, unknown>;
  return (
    typeof reaction.message_id === "string" &&
    typeof reaction.channel_id === "string" &&
    isReactionId(reaction.reaction_id) &&
    typeof reaction.user_id === "string" &&
    (reaction.operation === "add" || reaction.operation === "remove") &&
    ((reaction.operation === "add" && reaction.delta === 1) ||
      (reaction.operation === "remove" && reaction.delta === -1))
  );
}

function isReactionReplacedContent(content: unknown): content is ReactionReplacedContent {
  if (typeof content !== "object" || content === null) return false;
  const reaction = content as Record<string, unknown>;
  return (
    typeof reaction.message_id === "string" &&
    typeof reaction.channel_id === "string" &&
    typeof reaction.user_id === "string" &&
    isReactionId(reaction.previous_reaction_id) &&
    isReactionId(reaction.current_reaction_id) &&
    reaction.previous_reaction_id !== reaction.current_reaction_id
  );
}

function isReactionAckContent(content: unknown): content is ReactionAckContent {
  if (typeof content !== "object" || content === null) return false;
  const ack = content as Record<string, unknown>;
  return (
    typeof ack.message_id === "string" &&
    isReactionId(ack.reaction_id) &&
    (ack.current_reaction_id === null || isReactionId(ack.current_reaction_id)) &&
    typeof ack.reacted === "boolean" &&
    typeof ack.changed === "boolean"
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

export function handleReactionChanged(
  content: unknown,
  queryClient: QueryClient,
  currentUserId: string | null,
) {
  if (!isReactionChangedContent(content)) {
    throw new Error("Invalid reaction change content");
  }

  const matchingQueries = queryClient.getQueryCache().findAll({
    queryKey: messageQueryKeys.all,
    predicate: ({ queryKey }) => queryKey[3] === content.channel_id,
  });

  for (const query of matchingQueries) {
    queryClient.setQueryData<MessagesResponse>(query.queryKey, (current) => {
      if (!current) return current;

      return {
        ...current,
        messages: current.messages.map((message) => {
          if (message.id !== content.message_id) return message;

          const reactions = { ...message.reactions };
          const nextCount = Math.max(0, (reactions[content.reaction_id] ?? 0) + content.delta);
          if (nextCount === 0) {
            delete reactions[content.reaction_id];
          } else {
            reactions[content.reaction_id] = nextCount;
          }

          let myReaction = message.my_reaction;
          if (content.user_id === currentUserId) {
            if (content.operation === "add") {
              myReaction = content.reaction_id;
            } else if (myReaction === content.reaction_id) {
              myReaction = null;
            }
          }

          return { ...message, reactions, my_reaction: myReaction };
        }),
      };
    });
  }

  void queryClient.invalidateQueries({
    queryKey: reactionQueryKeys.detail(content.message_id, content.reaction_id),
  });
}

export function handleReactionReplaced(
  content: unknown,
  queryClient: QueryClient,
  currentUserId: string | null,
) {
  if (!isReactionReplacedContent(content)) {
    throw new Error("Invalid reaction replacement content");
  }

  const matchingQueries = queryClient.getQueryCache().findAll({
    queryKey: messageQueryKeys.all,
    predicate: ({ queryKey }) => queryKey[3] === content.channel_id,
  });

  for (const query of matchingQueries) {
    queryClient.setQueryData<MessagesResponse>(query.queryKey, (current) => {
      if (!current) return current;

      return {
        ...current,
        messages: current.messages.map((message) => {
          if (message.id !== content.message_id) return message;

          const reactions = { ...message.reactions };
          const previousCount = Math.max(
            0,
            (reactions[content.previous_reaction_id] ?? 0) - 1,
          );

          if (previousCount === 0) {
            delete reactions[content.previous_reaction_id];
          } else {
            reactions[content.previous_reaction_id] = previousCount;
          }

          reactions[content.current_reaction_id] =
            (reactions[content.current_reaction_id] ?? 0) + 1;

          return {
            ...message,
            reactions,
            my_reaction:
              content.user_id === currentUserId
                ? content.current_reaction_id
                : message.my_reaction,
          };
        }),
      };
    });
  }

  void queryClient.invalidateQueries({
    queryKey: reactionQueryKeys.detail(
      content.message_id,
      content.previous_reaction_id,
    ),
  });
  void queryClient.invalidateQueries({
    queryKey: reactionQueryKeys.detail(
      content.message_id,
      content.current_reaction_id,
    ),
  });
}

export function handleReactionAck(content: unknown, queryClient: QueryClient) {
  if (!isReactionAckContent(content)) {
    throw new Error("Invalid reaction acknowledgement content");
  }

  const queries = queryClient.getQueryCache().findAll({ queryKey: messageQueryKeys.all });
  for (const query of queries) {
    queryClient.setQueryData<MessagesResponse>(query.queryKey, (current) => {
      if (!current) return current;
      return {
        ...current,
        messages: current.messages.map((message) =>
          message.id === content.message_id
            ? {
                ...message,
                my_reaction: content.current_reaction_id,
              }
            : message
        ),
      };
    });
  }
}

export function handleClose() {
  clearTyping();
}

export function handleMessage(
  messageEvent: MessageEvent,
  queryClient: QueryClient,
  currentUserId: string | null,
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
    } else if (event.event === "reaction_changed") {
      handleReactionChanged(event.content, queryClient, currentUserId);
    } else if (event.event === "reaction_replaced") {
      handleReactionReplaced(event.content, queryClient, currentUserId);
    } else if (event.event === "reaction_ack") {
      handleReactionAck(event.content, queryClient);
    }
  } catch {
    console.error("Invalid WebSocket message:", data);
  }
}

export function handleError() {
  console.warn("WebSocket connection error");
}
