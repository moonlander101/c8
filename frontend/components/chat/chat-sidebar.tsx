"use client"

import {
  ChevronDown,
  MessageSquare,
  Users,
  Folder,
  Plus,
  Search,
  User,
} from "lucide-react"
import {
  Sidebar,
  SidebarContent,
  SidebarGroup,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarFooter,
} from "@/components/ui/sidebar"
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible"
import { ChatItem } from "@/components/chat/chat-item"

const categories = [
  {
    id: "recent",
    title: "Recent",
    icon: MessageSquare,
    chats: [
      { id: "1", name: "Design System Discussion" },
      { id: "2", name: "Project Alpha Sprint" },
      { id: "3", name: "API Integration" },
    ],
    defaultOpen: true,
  },
  {
    id: "work-projects",
    title: "Work Projects",
    icon: Folder,
    chats: [
      { id: "4", name: "Q4 Planning" },
      { id: "5", name: "Marketing Campaign" },
      { id: "6", name: "Customer Feedback" },
      { id: "7", name: "Product Roadmap" },
    ],
    defaultOpen: true,
  },
  {
    id: "teams",
    title: "Teams",
    icon: Users,
    chats: [
      { id: "8", name: "Engineering Team" },
      { id: "9", name: "Design Team" },
      { id: "10", name: "Product Team" },
    ],
    defaultOpen: false,
  },
  {
    id: "teams2",
    title: "Teams",
    icon: Users,
    chats: [
      { id: "8", name: "Engineering Team" },
      { id: "9", name: "Design Team" },
      { id: "10", name: "Product Team" },
    ],
    defaultOpen: false,
  },
  {
    id: "teams3",
    title: "Teams",
    icon: Users,
    chats: [
      { id: "8", name: "Engineering Team" },
      { id: "9", name: "Design Team" },
      { id: "10", name: "Product Team" },
    ],
    defaultOpen: false,
  },
]

const directMessages = [
  { id: "dm-1", name: "Alice Smith", status: "online", color: "bg-emerald-500", role: "Frontend Developer" },
  { id: "dm-2", name: "Bob Jones", status: "offline", color: "bg-blue-500", role: "Product Manager" },
  { id: "dm-3", name: "Charlie Davis", status: "busy", color: "bg-amber-500", role: "Designer" },
  { id: "dm-4", name: "Diana Prince", status: "online", color: "bg-purple-500", role: "Lead Engineer" },
  { id: "dm-5", name: "Diana Prince", status: "online", color: "bg-purple-500", role: "Lead Engineer" },
  { id: "dm-6", name: "Diana Prince", status: "online", color: "bg-purple-500", role: "Lead Engineer" },
  { id: "dm-7", name: "Diana Prince", status: "online", color: "bg-purple-500", role: "Lead Engineer" },
  { id: "dm-8", name: "Diana Prince", status: "online", color: "bg-purple-500", role: "Lead Engineer" },
  { id: "dm-9", name: "Diana Prince", status: "online", color: "bg-purple-500", role: "Lead Engineer" },
  { id: "dm-10", name: "Diana Prince", status: "online", color: "bg-purple-500", role: "Lead Engineer" },
  { id: "dm-11", name: "Diana Prince", status: "online", color: "bg-purple-500", role: "Lead Engineer" },
]

interface ChatSidebarProps {
  selectedChatId?: string
  onChatSelect?: (chatId: string) => void
}

export function ChatSidebar({ selectedChatId, onChatSelect }: ChatSidebarProps) {
  return (
    <Sidebar
      collapsible="offcanvas"
      className="data-[side=left]:left-18"
    >
      <SidebarHeader>
        {/* <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" asChild>
              <div className="flex items-center gap-2 font-bold text-primary">
                <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary/10">
                  <MessageSquare className="h-5 w-5" />
                </div>
                <span className="text-lg">C8 Chat</span>
              </div>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu> */}

        <div className="mt-2 px-2">
          <SidebarMenu>
            <SidebarMenuItem>
              <SidebarMenuButton asChild>
                <button className="w-full justify-start text-muted-foreground hover:text-foreground">
                  <Search className="h-4 w-4" />
                  <span className="text-sm">Search chats...</span>
                </button>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </div>

        <div className="mt-2 px-2">
          <SidebarMenu>
            <SidebarMenuItem>
              <SidebarMenuButton asChild>
                <button className="w-full justify-start text-primary bg-primary">
                  <Plus className="h-4 w-4 text-background" />
                  <span className="text-sm font-medium text-background">New Chat</span>
                </button>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </div>
      </SidebarHeader>

      <SidebarContent className="flex flex-col h-full overflow-hidden">
        <div className="flex-1 overflow-y-auto px-3 py-4 space-y-4 scrollbar-thin scrollbar-thumb-muted-foreground/20 hover:scrollbar-thumb-muted-foreground/40 scrollbar-track-transparent">
          <Collapsible
            defaultOpen={true}
            className="group/main-collapsible bg-card/50 backdrop-blur supports-backdrop-filter:bg-card/30 rounded-xl border border-border/50 overflow-hidden"
          >
            <SidebarGroup className="p-2 transition-all duration-200">
              <CollapsibleTrigger asChild>
                <SidebarMenuButton className="transition-all duration-200 hover:bg-muted/80 cursor-pointer flex justify-between w-full rounded-lg">
                  <div className="flex items-center gap-2">
                    <span className="text-sm font-medium">Categories</span>
                  </div>
                  <ChevronDown className="h-4 w-4 transition-all duration-200 group-data-[state=open]/main-collapsible:rotate-180 text-muted-foreground font-bol" />
                </SidebarMenuButton>
              </CollapsibleTrigger>
              <CollapsibleContent className="overflow-hidden transition-all duration-200 data-[state=closed]:animate-accordion-up data-[state=open]:animate-accordion-down collapsible-content">
                <div className="mt-2 space-y-2 overflow-y-auto pr-1 scrollbar-thin scrollbar-thumb-muted-foreground/20 hover:scrollbar-thumb-muted-foreground/40 scrollbar-track-transparent">
                  {categories.map((category) => (
                    <Collapsible
                      key={category.id}
                      defaultOpen={category.defaultOpen}
                      className="group/collapsible"
                    >
                      <SidebarGroup className="p-0 transition-all duration-200">
                        <CollapsibleTrigger asChild>
                          <SidebarMenuButton className="transition-all duration-200 hover:bg-muted/80 cursor-pointer rounded-lg px-2">
                            <category.icon className="h-4 w-4" />
                            <span className="text-xs font-medium">{category.title}</span>
                            <ChevronDown className="ml-auto h-4 w-4 transition-all duration-200 group-data-[state=open]/collapsible:rotate-180 text-muted-foreground" />
                          </SidebarMenuButton>
                        </CollapsibleTrigger>
                        <CollapsibleContent className="overflow-hidden transition-all duration-200 data-[state=closed]:animate-accordion-up data-[state=open]:animate-accordion-down collapsible-content">
                          <div className="relative mt-1">
                            <div className="absolute left-[15.5px] top-2 bottom-2 w-px bg-border/60" />
                            <div className="relative flex flex-col gap-[2px]">
                              {category.chats.map((chat) => (
                                <ChatItem
                                  key={chat.id}
                                  id={chat.id}
                                  name={chat.name}
                                  isActive={selectedChatId === chat.id}
                                  onClick={() => onChatSelect?.(chat.id)}
                                />
                              ))}
                            </div>
                          </div>
                        </CollapsibleContent>
                      </SidebarGroup>
                    </Collapsible>
                  ))}
                </div>
              </CollapsibleContent>
            </SidebarGroup>
          </Collapsible>

          <Collapsible
            defaultOpen={true}
            className="group/collapsible bg-card/50 backdrop-blur supports-backdrop-filter:bg-card/30 rounded-xl border border-border/50 overflow-hidden"
          >
            <SidebarGroup className="p-2 transition-all duration-200">
              <CollapsibleTrigger asChild>
                <SidebarMenuButton className="transition-all duration-200 hover:bg-muted/80 cursor-pointer flex justify-between w-full rounded-lg">
                  <div className="flex items-center gap-2">
                    <span className="text-sm font-medium">Direct Messages</span>
                  </div>
                  <div className="flex items-center gap-2 text-muted-foreground">
                    <span className="flex h-4 items-center justify-center rounded-full bg-primary/10 px-1.5 text-[9px] font-bold text-primary">
                      {directMessages.length}
                    </span>
                    <ChevronDown className="h-4 w-4 transition-all duration-200 group-data-[state=open]/collapsible:rotate-180" />
                  </div>
                </SidebarMenuButton>
              </CollapsibleTrigger>
              <CollapsibleContent className="overflow-hidden transition-all duration-200 data-[state=closed]:animate-accordion-up data-[state=open]:animate-accordion-down collapsible-content">
                <div className="mt-2 space-y-1 overflow-y-auto pr-1 scrollbar-thin scrollbar-thumb-muted-foreground/20 hover:scrollbar-thumb-muted-foreground/40 scrollbar-track-transparent">
                  {directMessages.map((dm) => (
                    <button
                      key={dm.id}
                      onClick={() => onChatSelect?.(dm.id)}
                      className={`w-full group relative flex items-center gap-3 rounded-lg px-2 py-2 transition-all duration-200 hover:bg-muted/80 ${selectedChatId === dm.id ? "bg-muted" : ""}`}
                    >
                      <div className="relative shrink-0">
                        <div className={`flex h-8 w-8 items-center justify-center rounded-full ${dm.color} text-[11px] font-bold text-white shadow-sm ring-1 ring-background/10`}>
                          {dm.name.split(' ').map(n => n[0]).join('')}
                        </div>
                        {/* Status Indicator */}
                        <span 
                          className={`absolute -bottom-0.5 -right-0.5 h-2.5 w-2.5 rounded-full border-2 border-background ${dm.status === 'online' ? 'bg-emerald-500' : dm.status === 'busy' ? 'bg-rose-500' : 'bg-muted-foreground/50'}`} 
                        />
                      </div>
                      
                      <div className="flex flex-col items-start overflow-hidden flex-1">
                        <span className="truncate text-sm font-medium leading-none text-foreground/90 group-hover:text-foreground transition-colors">{dm.name}</span>
                        <span className="truncate text-[10px] text-muted-foreground mt-1 font-medium">{dm.role}</span>
                      </div>

                      {/* Optional: subtle active indicator on the side */}
                      {selectedChatId === dm.id && (
                        <div className="absolute left-0 top-1/2 -translate-y-1/2 w-1 h-5 bg-primary rounded-r-full" />
                      )}
                    </button>
                  ))}
                </div>
              </CollapsibleContent>
            </SidebarGroup>
          </Collapsible>
        </div>
      </SidebarContent>
    </Sidebar>
  )
}
