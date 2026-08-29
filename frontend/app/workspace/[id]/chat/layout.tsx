"use client"

import { useWebSocket } from "@/contexts/websocket"
import { issueWebSocketTicket } from "@/repositories/auth.repository"
import axios from "axios"
import { useParams } from "next/navigation"
import { useEffect, type ReactNode } from "react"

export default function ChatRouteLayout({ children }: { children: ReactNode }) {
  const params = useParams<{ id: string }>()
  const { connect, disconnect } = useWebSocket()

  useEffect(() => {
    if (!params.id) return
    const serverId = params.id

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
  }, [connect, disconnect, params.id])

  return children
}
