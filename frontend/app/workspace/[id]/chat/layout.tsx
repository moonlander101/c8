"use client"

import { useWebSocket } from "@/contexts/websocket"
import { useWorkspace } from "@/contexts/workspace"
import { issueWebSocketTicket } from "@/repositories/auth.repository"
import axios from "axios"
import { useEffect, type ReactNode } from "react"

export default function ChatRouteLayout({ children }: { children: ReactNode }) {
  const workspace = useWorkspace()
  const { connect, disconnect } = useWebSocket()

  useEffect(() => {
    if (!workspace?.id) return
    const serverId = workspace.id

    const controller = new AbortController()

    async function initializeConnection() {
      try {
        const ticket = await issueWebSocketTicket(controller.signal)
        if (!controller.signal.aborted) {
          connect(ticket, serverId)
        }
      } catch (error) {
        if (!axios.isCancel(error)) {
          console.error("Failed to initialize chat connection:", error)
        }
      }
    }

    void initializeConnection()

    return () => {
      controller.abort()
      disconnect()
    }
  }, [connect, disconnect, workspace?.id])

  return children
}
