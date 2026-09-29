"use client";

import {
  handleClose,
  handleError,
  handleMessage,
} from "@/lib/ws/handlers";
import type { ClientWebSocketEvent } from "@/types/ws";
import { useQueryClient } from "@tanstack/react-query";
import { useAuth } from "@/hooks/use-auth";
import { messageQueryKeys } from "@/repositories/chat.repository";
import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";

const WEBSOCKET_URL =
  process.env.NEXT_PUBLIC_CHAT_WS_URL ??
  "ws://localhost:8080/ws/";

type ConnectionStatus =
  | "disconnected"
  | "connecting"
  | "connected";

type WebSocketContextValue = {
  status: ConnectionStatus;
  connect: (ticket: string, serverId: string) => void;
  disconnect: () => void;
  sendMessage: (event: ClientWebSocketEvent) => boolean;
};

const WebSocketCtx =
  createContext<WebSocketContextValue | null>(null);

export function WebSocketProvider({
  children,
}: {
  children: ReactNode;
}) {
  const queryClient = useQueryClient();
  const { userId } = useAuth();
  const socketRef = useRef<WebSocket | null>(null);
  const [status, setStatus] =
    useState<ConnectionStatus>("disconnected");

  const connect = useCallback((ticket: string, serverId: string) => {
    const existingSocket = socketRef.current;

    if (
      existingSocket?.readyState === WebSocket.OPEN ||
      existingSocket?.readyState === WebSocket.CONNECTING
    ) {
      return;
    }

    setStatus("connecting");

    const socketUrl = new URL(WEBSOCKET_URL);
    socketUrl.searchParams.set("ticket", ticket);
    socketUrl.searchParams.set("server_id", serverId);

    const socket = new WebSocket(socketUrl);

    socketRef.current = socket;

    socket.addEventListener("open", () => {
      if (socketRef.current === socket) {
        setStatus("connected");
        void queryClient.invalidateQueries({ queryKey: messageQueryKeys.all });
      }
    });
    socket.addEventListener("message", (messageEvent) => {
      handleMessage(messageEvent, queryClient, userId);
    });
    socket.addEventListener("error", handleError);
    socket.addEventListener("close", () => {
      handleClose();
      if (socketRef.current === socket) {
        socketRef.current = null;
        setStatus("disconnected");
      }
    });
  }, [queryClient, userId]);

  const disconnect = useCallback(() => {
    const socket = socketRef.current;

    if (!socket) {
      return;
    }

    socketRef.current = null;
    socket.close(1000, "client navigated");
    setStatus("disconnected");
  }, []);

  const sendMessage = useCallback(
    (event: ClientWebSocketEvent): boolean => {
      const socket = socketRef.current;

      if (socket?.readyState !== WebSocket.OPEN) {
        return false;
      }

      socket.send(JSON.stringify(event));
      return true;
    },
    [],
  );

  const value = useMemo(
    () => ({
      status,
      connect,
      disconnect,
      sendMessage,
    }),
    [status, connect, disconnect, sendMessage],
  );

  return (
    <WebSocketCtx.Provider value={value}>
      {children}
    </WebSocketCtx.Provider>
  );
}

export function useWebSocket() {
  const context = useContext(WebSocketCtx);

  if (!context) {
    throw new Error(
      "useWebSocket must be used inside WebSocketProvider",
    );
  }

  return context;
}
