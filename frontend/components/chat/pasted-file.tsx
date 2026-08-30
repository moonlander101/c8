"use client"

import { useEffect, useMemo } from "react"
import type { CSSProperties } from "react"
import {
  File,
  FileArchive,
  FileAudio,
  FileCode,
  FileSpreadsheet,
  FileText,
  FileVideo,
  X,
} from "lucide-react"
import type { LucideIcon } from "lucide-react"
import { Spinner } from "@/components/ui/spinner"
import { cn } from "@/lib/utils"

type FileCategory = "code" | "pdf" | "sheet" | "archive" | "audio" | "video" | "doc" | "file"

const CODE_EXTENSIONS = new Set([
  "ts", "tsx", "js", "jsx", "mjs", "cjs", "py", "rs", "go", "java", "kt", "kts", "c", "h",
  "cpp", "hpp", "cs", "rb", "php", "swift", "lua", "sh", "bash", "zsh", "ps1", "css", "scss",
  "html", "htm", "json", "yml", "yaml", "toml", "sql", "vue", "svelte",
])
const SHEET_EXTENSIONS = new Set(["csv", "xlsx", "xls", "tsv", "ods"])
const ARCHIVE_EXTENSIONS = new Set(["zip", "tar", "gz", "tgz", "rar", "7z", "bz2", "xz"])
const DOC_EXTENSIONS = new Set(["doc", "docx", "txt", "md", "mdx", "rtf", "odt", "pages"])

const CATEGORY_STYLES: Record<FileCategory, { icon: LucideIcon; tile: string }> = {
  code: { icon: FileCode, tile: "border-primary/25 bg-primary/10 text-primary" },
  pdf: {
    icon: FileText,
    tile: "border-rose-500/25 bg-rose-500/10 text-rose-600 dark:text-rose-400",
  },
  sheet: {
    icon: FileSpreadsheet,
    tile: "border-emerald-500/25 bg-emerald-500/10 text-emerald-600 dark:text-emerald-400",
  },
  archive: {
    icon: FileArchive,
    tile: "border-amber-500/30 bg-amber-500/10 text-amber-600 dark:text-amber-400",
  },
  audio: {
    icon: FileAudio,
    tile: "border-fuchsia-500/25 bg-fuchsia-500/10 text-fuchsia-600 dark:text-fuchsia-400",
  },
  video: {
    icon: FileVideo,
    tile: "border-violet-500/25 bg-violet-500/10 text-violet-600 dark:text-violet-400",
  },
  doc: {
    icon: FileText,
    tile: "border-sky-500/25 bg-sky-500/10 text-sky-600 dark:text-sky-400",
  },
  file: { icon: File, tile: "border-border bg-muted text-muted-foreground" },
}

function getExtension(name: string) {
  const dot = name.lastIndexOf(".")
  return dot === -1 ? "" : name.slice(dot + 1).toLowerCase()
}

function categorize(file: File): FileCategory {
  const ext = getExtension(file.name)
  if (file.type === "application/pdf" || ext === "pdf") return "pdf"
  if (file.type.startsWith("audio/")) return "audio"
  if (file.type.startsWith("video/")) return "video"
  if (CODE_EXTENSIONS.has(ext)) return "code"
  if (SHEET_EXTENSIONS.has(ext)) return "sheet"
  if (ARCHIVE_EXTENSIONS.has(ext)) return "archive"
  if (file.type.startsWith("text/") || DOC_EXTENSIONS.has(ext)) return "doc"
  return "file"
}

type PastedFileStatus = "uploading" | "error"

interface PastedFileProps {
  file: File
  onRemove: () => void
  status?: PastedFileStatus
  className?: string
  style?: CSSProperties
}

export function PastedFile({ file, onRemove, status, className, style }: PastedFileProps) {
  const isImage = file.type.startsWith("image/")
  const { icon: Icon, tile } = CATEGORY_STYLES[categorize(file)]
  const extension = getExtension(file.name)

  const thumbnailUrl = useMemo(
    () => (isImage ? URL.createObjectURL(file) : null),
    [file, isImage]
  )

  useEffect(() => {
    return () => {
      if (thumbnailUrl) URL.revokeObjectURL(thumbnailUrl)
    }
  }, [thumbnailUrl])

  return (
    <div
      className={cn(
        "group/tile relative flex w-40 shrink-0 items-center gap-2 rounded-xl border border-border/60 bg-background/35 p-1.5 pr-4 shadow-sm animate-in fade-in zoom-in-95 slide-in-from-bottom-1 duration-200",
        status === "error" && "border-destructive/60 bg-destructive/5",
        className
      )}
      style={style}
    >
      {isImage ? (
        <div className="h-14 w-14 shrink-0 overflow-hidden rounded-[10px] shadow-sm ring-1 ring-black/10 dark:ring-white/15">
          {/* eslint-disable-next-line @next/next/no-img-element -- blob object URLs are ephemeral; next/image cannot size or cache them */}
          <img
            src={thumbnailUrl ?? ""}
            alt={file.name}
            draggable={false}
            className="h-full w-full select-none object-cover transition-transform duration-200 ease-out group-hover/tile:scale-110"
          />
        </div>
      ) : (
        <div
          className={cn(
            "flex h-14 w-14 shrink-0 flex-col items-center justify-center gap-1 rounded-[10px] border shadow-sm",
            tile
          )}
        >
          <Icon className="h-5 w-5" strokeWidth={1.75} />
          {extension && (
            <span className="font-mono text-[9px] font-semibold uppercase leading-none tracking-wider opacity-75">
              {extension.slice(0, 4)}
            </span>
          )}
        </div>
      )}
      <div className="min-w-0 flex-1">
        <span
          title={file.name}
          className={cn(
            "block truncate text-xs font-medium",
            status === "error" ? "text-destructive" : "text-foreground/85"
          )}
        >
          {file.name}
        </span>
      </div>
      <button
        type="button"
        onClick={onRemove}
        aria-label={`Remove ${file.name}`}
        className="absolute -right-1.5 -top-1.5 flex h-5 w-5 cursor-pointer items-center justify-center rounded-full border border-border bg-background/90 text-muted-foreground opacity-0 shadow-sm backdrop-blur-sm transition-all duration-150 hover:rotate-90 hover:text-foreground focus-visible:opacity-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50 group-hover/tile:opacity-100"
      >
        <X className="h-3 w-3" strokeWidth={2.5} />
      </button>
      {status === "uploading" && (
        <div className="absolute inset-0 z-10 flex items-center justify-center rounded-xl bg-background/60 backdrop-blur-[1px]">
          <Spinner className="size-5 text-foreground/70" />
        </div>
      )}
    </div>
  )
}
