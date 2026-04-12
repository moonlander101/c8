import {
  Building2, Zap, Globe, Briefcase, Code, Rocket, Star, Heart, Cpu, Database, Cloud, Book,
  Box, Camera, Compass, Flag, Flame, Gamepad2, Ghost, Hexagon, Laptop, Leaf,
  Lightbulb, Palette, Puzzle, Shield, Target, Terminal, Umbrella,
} from "lucide-react"
import type { LucideIcon } from "lucide-react"

export const PRESET_ICONS: { urn: string; label: string; Icon: LucideIcon }[] = [
  { urn: "urn:icon:building", label: "Building", Icon: Building2 },
  { urn: "urn:icon:spark", label: "Spark", Icon: Zap },
  { urn: "urn:icon:globe", label: "Globe", Icon: Globe },
  { urn: "urn:icon:suitcase", label: "Suitcase", Icon: Briefcase },
  { urn: "urn:icon:code", label: "Code", Icon: Code },
  { urn: "urn:icon:rocket", label: "Rocket", Icon: Rocket },
  { urn: "urn:icon:star", label: "Star", Icon: Star },
  { urn: "urn:icon:heart", label: "Heart", Icon: Heart },
  { urn: "urn:icon:cpu", label: "CPU", Icon: Cpu },
  { urn: "urn:icon:database", label: "Database", Icon: Database },
  { urn: "urn:icon:cloud", label: "Cloud", Icon: Cloud },
  { urn: "urn:icon:book", label: "Book", Icon: Book },
  { urn: "urn:icon:box", label: "Box", Icon: Box },
  { urn: "urn:icon:camera", label: "Camera", Icon: Camera },
  { urn: "urn:icon:compass", label: "Compass", Icon: Compass },
  { urn: "urn:icon:flag", label: "Flag", Icon: Flag },
  { urn: "urn:icon:flame", label: "Flame", Icon: Flame },
  { urn: "urn:icon:gamepad", label: "Gamepad", Icon: Gamepad2 },
  { urn: "urn:icon:ghost", label: "Ghost", Icon: Ghost },
  { urn: "urn:icon:hexagon", label: "Hexagon", Icon: Hexagon },
  { urn: "urn:icon:laptop", label: "Laptop", Icon: Laptop },
  { urn: "urn:icon:leaf", label: "Leaf", Icon: Leaf },
  { urn: "urn:icon:lightbulb", label: "Lightbulb", Icon: Lightbulb },
  { urn: "urn:icon:palette", label: "Palette", Icon: Palette },
  { urn: "urn:icon:puzzle", label: "Puzzle", Icon: Puzzle },
  { urn: "urn:icon:shield", label: "Shield", Icon: Shield },
  { urn: "urn:icon:target", label: "Target", Icon: Target },
  { urn: "urn:icon:terminal", label: "Terminal", Icon: Terminal },
  { urn: "urn:icon:umbrella", label: "Umbrella", Icon: Umbrella },
]

export const ICON_BY_URN: Record<string, LucideIcon> = Object.fromEntries(
  PRESET_ICONS.map(({ urn, Icon }) => [urn, Icon]),
)
