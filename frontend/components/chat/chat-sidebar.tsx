"use client"

import * as React from "react"
import {
  ChevronDown,
  MessageSquare,
  Users,
  Folder,
  Settings,
  Plus,
  Search,
  User,
  LogOut,
} from "lucide-react"
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarSeparator,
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
]

export function ChatSidebar() {
  return (
    <Sidebar collapsible="offcanvas">
      <SidebarHeader>
        <SidebarMenu>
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
        </SidebarMenu>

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

      <SidebarContent>
        <div className="px-2">
          {categories.map((category) => (
            <Collapsible
              key={category.id}
              defaultOpen={category.defaultOpen}
              className="group/collapsible"
            >
              <SidebarGroup className="py-0 pb-2 transition-all duration-200">
              <CollapsibleTrigger asChild>
                <SidebarMenuButton className="transition-all duration-200">
                  <category.icon className="h-4 w-4" />
                  <span className="text-xs">{category.title}</span>
                  <ChevronDown className="ml-auto h-4 w-4 transition-all duration-200 group-data-[state=open]/collapsible:rotate-180" />
                </SidebarMenuButton>
              </CollapsibleTrigger>
              <CollapsibleContent className="overflow-hidden transition-all duration-200 data-[state=closed]:animate-accordion-up data-[state=open]:animate-accordion-down  collapsible-content">
                  <div className="relative">
                    <div className="absolute left-[17.5px] top-0 bottom-0 w-px bg-border" />
                    <div className="relative flex flex-col">
                      {category.chats.map((chat) => (
                        <ChatItem
                          key={chat.id}
                          id={chat.id}
                          name={chat.name}
                        />
                      ))}
                    </div>
                  </div>
                </CollapsibleContent>
              </SidebarGroup>
            </Collapsible>
          ))}

          <SidebarSeparator />

          <SidebarGroup>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton asChild>
                  <button className="w-full justify-start text-sm">
                    <Settings className="mr-2 h-4 w-4" />
                    <span>Settings</span>
                  </button>
                </SidebarMenuButton>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarGroup>
        </div>
      </SidebarContent>

      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" asChild>
              <button className="w-full justify-start">
                <div className="flex aspect-square h-8 items-center justify-center rounded-full bg-muted">
                  <User className="h-4 w-4" />
                </div>
                <div className="grid flex-1 text-left text-sm leading-tight">
                  <span className="truncate font-medium">John Doe</span>
                  <span className="truncate text-xs text-muted-foreground">
                    john@example.com
                  </span>
                </div>
                <LogOut className="ml-auto h-4 w-4 text-muted-foreground" />
              </button>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
    </Sidebar>
  )
}
