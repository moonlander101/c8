export const TYPING_TTL_MS = 3000;
export const TYPING_SWEEP_MS = 10_000;

export type TypingUser = {
  id: string;
  username: string;
};

type TypingEntry = {
  username: string;
  expiresAt: number;
};

type SnapshotCacheEntry = {
  version: number;
  users: TypingUser[];
};

const EMPTY_USERS: TypingUser[] = [];

const channels = new Map<string, Map<string, TypingEntry>>();
const expiryTimers = new Map<string, ReturnType<typeof setTimeout>>();
const listeners = new Set<() => void>();
const snapshotCache = new Map<string, SnapshotCacheEntry>();
let sweepTimer: ReturnType<typeof setInterval> | null = null;
let version = 0;

function notify() {
  for (const listener of listeners) {
    listener();
  }
}

function expiryKey(channelId: string, userId: string) {
  return `${channelId}\u0000${userId}`;
}

function clearExpiryTimer(channelId: string, userId: string) {
  const key = expiryKey(channelId, userId);
  const timer = expiryTimers.get(key);
  if (timer) {
    clearTimeout(timer);
    expiryTimers.delete(key);
  }
}

function armExpiryTimer(channelId: string, userId: string) {
  clearExpiryTimer(channelId, userId);
  expiryTimers.set(
    expiryKey(channelId, userId),
    setTimeout(() => {
      expiryTimers.delete(expiryKey(channelId, userId));
      version++;
      notify();
    }, TYPING_TTL_MS),
  );
}

export function setTyping(
  channelId: string,
  userId: string,
  username: string,
  typing: boolean,
) {
  if (typing) {
    const channel = channels.get(channelId) ?? new Map<string, TypingEntry>();
    channel.set(userId, { username, expiresAt: Date.now() + TYPING_TTL_MS });
    channels.set(channelId, channel);
    armExpiryTimer(channelId, userId);
  } else {
    const channel = channels.get(channelId);
    if (!channel?.delete(userId)) return;
    if (channel.size === 0) channels.delete(channelId);
    clearExpiryTimer(channelId, userId);
  }

  version++;
  notify();
}

export function sweepTyping() {
  const now = Date.now();
  let changed = false;

  for (const [channelId, channel] of channels) {
    for (const [userId, entry] of channel) {
      if (entry.expiresAt > now) continue;
      channel.delete(userId);
      clearExpiryTimer(channelId, userId);
      changed = true;
    }
    if (channel.size === 0) channels.delete(channelId);
  }

  if (!changed) return;
  version++;
  notify();
}

export function clearTyping() {
  for (const timer of expiryTimers.values()) {
    clearTimeout(timer);
  }
  expiryTimers.clear();

  if (channels.size === 0 && snapshotCache.size === 0) return;
  channels.clear();
  snapshotCache.clear();
  version++;
  notify();
}

export function subscribeToTyping(listener: () => void) {
  listeners.add(listener);
  if (listeners.size === 1) {
    sweepTimer = setInterval(sweepTyping, TYPING_SWEEP_MS);
  }
  return () => {
    listeners.delete(listener);
    if (listeners.size === 0 && sweepTimer) {
      clearInterval(sweepTimer);
      sweepTimer = null;
    }
  };
}

function sameUsers(a: TypingUser[], b: TypingUser[]) {
  if (a.length !== b.length) return false;
  for (let i = 0; i < a.length; i++) {
    if (a[i].id !== b[i].id || a[i].username !== b[i].username) return false;
  }
  return true;
}

export function getTypingUsers(
  channelId: string | null,
  currentUserId: string | null,
): TypingUser[] {
  if (!channelId) return EMPTY_USERS;

  const cacheKey = `${channelId}\u0000${currentUserId ?? ""}`;
  const cached = snapshotCache.get(cacheKey);
  if (cached && cached.version === version) return cached.users;

  const channel = channels.get(channelId);
  const now = Date.now();
  const users: TypingUser[] = [];

  if (channel) {
    for (const [id, entry] of channel) {
      if (entry.expiresAt <= now) continue;
      if (id === currentUserId) continue;
      users.push({ id, username: entry.username });
    }
  }

  if (cached && sameUsers(cached.users, users)) {
    cached.version = version;
    return cached.users;
  }

  snapshotCache.set(cacheKey, { version, users });
  return users;
}

export function getServerTypingUsers(): TypingUser[] {
  return EMPTY_USERS;
}
