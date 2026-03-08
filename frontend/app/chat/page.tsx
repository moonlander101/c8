import { SidebarProvider } from "@/components/ui/sidebar"
import { ChatLayout } from "@/components/chat/chat-layout"

export default function ChatPage() {
  return (
    <SidebarProvider>
      <ChatLayout>
        <div className="flex h-full items-center justify-center">
          <div className="text-center">
            <h2 className="text-xl font-semibold mb-2">Select a chat</h2>
            <p className="text-muted-foreground">Choose a conversation from the sidebar to start chatting</p>
          </div>
        </div>
      </ChatLayout>
    </SidebarProvider>
  )
}
