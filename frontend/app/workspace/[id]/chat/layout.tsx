"use client"

import { useWebSocket } from "@/contexts/websocket"
import { issueWebSocketTicket } from "@/repositories/auth.repository"
import axios from "axios"
import { useParams } from "next/navigation"
import { useEffect, useState, type ReactNode } from "react"

export default function ChatRouteLayout({ children }: { children: ReactNode }) {
  const params = useParams<{ id: string }>()
  const { connect, disconnect, status } = useWebSocket()
  const [retryAttempt, setRetryAttempt] = useState(0)

  useEffect(() => {
    if (!params.id || status !== "disconnected") return
    const serverId = params.id

    const controller = new AbortController()
    let retryTimer: ReturnType<typeof setTimeout> | undefined

    async function initializeConnection() {
      try {
        const ticket = await issueWebSocketTicket(controller.signal)
        if (!controller.signal.aborted) {
          connect(ticket, serverId)
        }
      } catch (error) {
        if (!axios.isCancel(error)) {
          console.error("Failed to initialize chat connection:", error)
          retryTimer = setTimeout(() => {
            setRetryAttempt((attempt) => attempt + 1)
          }, Math.min(1_000 * 2 ** retryAttempt, 10_000))
        }
      }
    }

    void initializeConnection()

    return () => {
      controller.abort()
      if (retryTimer) clearTimeout(retryTimer)
    }
  }, [connect, params.id, retryAttempt, status])

  useEffect(() => {
    return () => disconnect()
  }, [disconnect, params.id])

  return children
}
