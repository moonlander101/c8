"use client"

import {
  ChevronDown,
  MessageSquare,
  Plus,
  Search,
} from "lucide-react"
import {
  Sidebar,
  SidebarContent,
  SidebarGroup,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from "@/components/ui/sidebar"
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@/components/ui/collapsible"
import { ChatItem } from "@/components/chat/chat-item"
import type { Category } from "@/types/chat"
import { ICON_BY_URN, PRESET_ICONS } from "@/lib/icons";
import { useState } from "react"

interface ChatSidebarProps {
  selectedChatId?: string
  onChatSelect?: (chatId: string) => void
  categories?: Category[]
}

export function ChatSidebar({ selectedChatId, onChatSelect, categories = [] }: ChatSidebarProps) {
  const [openCategories, setOpenCategories] = useState<Record<string, boolean>>({})

  return (
    <Sidebar
      collapsible="offcanvas"
      className="data-[side=left]:left-18"
    >
      <SidebarHeader>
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
              <CollapsibleContent className="overflow-hidden duration-[260ms] ease-[cubic-bezier(0.16,1,0.3,1)] data-[state=closed]:animate-collapsible-up data-[state=open]:animate-collapsible-down">
                <div className="mt-2 space-y-2 overflow-y-auto pr-1 scrollbar-thin scrollbar-thumb-muted-foreground/20 hover:scrollbar-thumb-muted-foreground/40 scrollbar-track-transparent">
                  {categories.map((category) => (
                    <Collapsible
                      key={category.id}
                      open={!!openCategories[category.id]}
                      onOpenChange={(open) =>
                        setOpenCategories((prev) => ({ ...prev, [category.id]: open }))
                      }
                      className="group/collapsible"
                    >
                      <SidebarGroup className="p-0 transition-all duration-200">
                        <CollapsibleTrigger asChild>
                          <SidebarMenuButton className="transition-all duration-200 hover:bg-muted/80 cursor-pointer rounded-lg px-2">
                            {category.icon && ICON_BY_URN[category.icon]
                              ? (() => {
                                  const IconComponent = ICON_BY_URN[category.icon]
                                  return <IconComponent className="h-4 w-4" />
                                })()
                              : <MessageSquare className="h-4 w-4" />
                            }
                            <span className="text-xs font-medium">{category.name}</span>
                            <ChevronDown className="ml-auto h-4 w-4 transition-all duration-200 group-data-[state=open]/collapsible:rotate-180 text-muted-foreground" />
                          </SidebarMenuButton>
                        </CollapsibleTrigger>
                        <CollapsibleContent className="overflow-hidden duration-[260ms] ease-[cubic-bezier(0.16,1,0.3,1)] data-[state=closed]:animate-collapsible-up data-[state=open]:animate-collapsible-down">
                          <div className="relative mt-1">
                            <div className="absolute left-[15.5px] top-2 bottom-2 w-px bg-primary/60 my-3 z-10" />
                            <div className="relative flex flex-col gap-[2px]">
                              {category.channels.map((channel) => (
                                <ChatItem
                                  key={channel.id}
                                  id={channel.id}
                                  name={channel.name}
                                  isActive={selectedChatId === channel.id}
                                  onClick={() => onChatSelect?.(channel.id)}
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
        </div>
      </SidebarContent>
    </Sidebar>
  )
}
