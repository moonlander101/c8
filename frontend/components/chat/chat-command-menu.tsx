"use client"

import { useEffect, useState } from "react"
import { BellOff, Hash, MessageSquarePlus, Search } from "lucide-react"
import { SidebarMenuButton, SidebarMenuItem } from "@/components/ui/sidebar"
import {
  Command,
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandSeparator,
  CommandShortcut,
} from "@/components/ui/command"

const sampleChannels = ["general", "design", "random", "engineering"]

export function ChatCommandMenu() {
  const [open, setOpen] = useState(false)

  useEffect(() => {
    const down = (e: KeyboardEvent) => {
      if (e.key === "k" && (e.metaKey || e.ctrlKey)) {
        e.preventDefault()
        setOpen((prev) => !prev)
      }
    }
    document.addEventListener("keydown", down)
    return () => document.removeEventListener("keydown", down)
  }, [])

  return (
    <>
      <SidebarMenuItem>
        <SidebarMenuButton asChild>
          <button
            className="w-auto justify-start text-muted-foreground hover:text-foreground hover:bg-muted/80"
            onClick={() => setOpen(true)}
          >
            <Search/>
            {/* <span className="text-sm">Search chats...</span>
            <kbd className="ml-auto rounded-sm border border-border bg-muted px-1.5 py-0.5 font-mono text-[10px]">
              ⌘K
            </kbd> */}
          </button>
        </SidebarMenuButton>
      </SidebarMenuItem>
      <CommandDialog open={open} onOpenChange={setOpen}>
        <Command>
          <CommandInput placeholder="Type a channel or command..." />
          <CommandList>
            <CommandEmpty>No results found.</CommandEmpty>
            <CommandGroup heading="Channels">
              {sampleChannels.map((channel) => (
                <CommandItem key={channel} onSelect={() => setOpen(false)}>
                  <Hash />
                  {channel}
                </CommandItem>
              ))}
            </CommandGroup>
            <CommandSeparator />
            <CommandGroup heading="Actions">
              <CommandItem onSelect={() => setOpen(false)}>
                <MessageSquarePlus />
                New chat
                <CommandShortcut>⌘N</CommandShortcut>
              </CommandItem>
              <CommandItem onSelect={() => setOpen(false)}>
                <Search />
                Search messages
              </CommandItem>
              <CommandItem onSelect={() => setOpen(false)}>
                <BellOff />
                Mute notifications
              </CommandItem>
            </CommandGroup>
          </CommandList>
        </Command>
      </CommandDialog>
    </>
  )
}
