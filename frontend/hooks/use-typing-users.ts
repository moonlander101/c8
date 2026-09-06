"use client";

import { getServerTypingUsers, getTypingUsers, subscribeToTyping, type TypingUser } from "@/lib/typing-store";
import { useCallback, useSyncExternalStore } from "react";

export type { TypingUser } from "@/lib/typing-store";

export function useTypingUsers(
  channelId: string | null,
  currentUserId: string | null,
): TypingUser[] {
  const getSnapshot = useCallback(
    () => getTypingUsers(channelId, currentUserId),
    [channelId, currentUserId],
  );

  return useSyncExternalStore(
    subscribeToTyping,
    getSnapshot,
    getServerTypingUsers,
  );
}
