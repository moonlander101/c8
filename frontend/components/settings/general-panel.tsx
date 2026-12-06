"use client"

import { useEffect, useRef, useState, type ChangeEvent, type FormEvent } from "react"
import Image from "next/image"
import { Globe, ImageIcon, Loader2, Lock, Palette, Save, Upload } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Textarea } from "@/components/ui/textarea"
import { ICON_BY_URN, PRESET_ICONS, WORKSPACE_ICON_COLORS } from "@/lib/icons"
import { cn } from "@/lib/utils"
import { useFetchWorkspaceDetails, useUpdateWorkspaceSettings, type ApiError } from "@/repositories/workspace.repository"
import type { Workspace } from "@/types/workspace"

const VISIBILITY_OPTIONS = [
  { value: "private", label: "Private", Icon: Lock, description: "Hidden from Discover. Self-joining is disabled." },
  { value: "public", label: "Public", Icon: Globe, description: "Listed in Discover. Signed-in users can join." },
] as const

const IMAGE_TYPES = "image/png,image/jpeg,.png,.jpg,.jpeg"

type ImageDraft = { file: File; preview: string }
type PresetDraft = { urn: string; color: string }
type GeneralDraft = {
  banner?: ImageDraft | null
  icon?: ImageDraft | PresetDraft
  description?: string
  access?: (typeof VISIBILITY_OPTIONS)[number]["value"]
}

export function GeneralPanel({ workspace }: { workspace: Workspace }) {
  const { metadata } = workspace
  const { data: details, isLoading: isLoadingBanner } = useFetchWorkspaceDetails(metadata.banner_id ? workspace.id : null)
  const { mutate: updateWorkspace, isPending } = useUpdateWorkspaceSettings(workspace.id)
  const [draft, setDraft] = useState<GeneralDraft>({})
  const [showPresets, setShowPresets] = useState(false)
  const bannerInput = useRef<HTMLInputElement>(null)
  const iconInput = useRef<HTMLInputElement>(null)

  const savedAccess = workspace.access === "public" ? "public" : "private"
  const savedPreset = metadata.icon_type === "preset" ? metadata.icon_ref : undefined
  const savedColor = metadata.background_color || WORKSPACE_ICON_COLORS[0].value
  const preset = draft.icon && "urn" in draft.icon ? draft.icon : undefined
  const uploadedIcon = draft.icon && "file" in draft.icon ? draft.icon : undefined
  const iconURN = draft.icon ? preset?.urn : savedPreset
  const iconColor = preset?.color ?? savedColor
  const PresetIcon = iconURN ? ICON_BY_URN[iconURN] : undefined
  const iconPreview = uploadedIcon?.preview
  const bannerPreview = draft.banner?.preview
  const savedIconURL = metadata.icon_type === "upload" && metadata.icon_ref.startsWith("http") ? metadata.icon_ref : undefined
  const iconSource = draft.icon ? iconPreview : savedIconURL
  const bannerSource = draft.banner === undefined ? details?.banner_ref : bannerPreview
  const hasBanner = draft.banner === undefined ? Boolean(metadata.banner_id) : draft.banner !== null

  const description = draft.description ?? metadata.description
  const access = draft.access ?? savedAccess
  const descriptionChanged = description !== metadata.description
  const accessChanged = access !== savedAccess
  const bannerChanged = draft.banner === null ? Boolean(metadata.banner_id) : draft.banner !== undefined
  const iconChanged = uploadedIcon !== undefined || (preset !== undefined && (preset.urn !== savedPreset || preset.color !== savedColor))
  const isDirty = descriptionChanged || accessChanged || bannerChanged || iconChanged

  useEffect(() => {
    if (bannerPreview) return () => URL.revokeObjectURL(bannerPreview)
  }, [bannerPreview])

  useEffect(() => {
    if (iconPreview) return () => URL.revokeObjectURL(iconPreview)
  }, [iconPreview])

  const handleUpload = (event: ChangeEvent<HTMLInputElement>, field: "banner" | "icon") => {
    const file = event.currentTarget.files?.[0]
    event.currentTarget.value = ""
    if (!file) return
    if (file.type && file.type !== "image/png" && file.type !== "image/jpeg") {
      toast.error("Choose a PNG or JPG image.")
      return
    }
    const image = { file, preview: URL.createObjectURL(file) }
    setDraft((current) => ({ ...current, [field]: image }))
    if (field === "icon") setShowPresets(false)
  }

  const selectPreset = (urn: string, color: string) => {
    setDraft((current) => ({ ...current, icon: { urn, color } }))
  }

  const handleSave = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!isDirty || isPending) return

    const data = new FormData()
    if (descriptionChanged) data.set("description", description)
    if (accessChanged) data.set("access", access)
    if (draft.banner) data.set("banner", draft.banner.file)
    if (draft.banner === null && bannerChanged) data.set("remove_banner", "true")
    if (uploadedIcon) {
      data.set("icon", uploadedIcon.file)
    } else if (preset && iconChanged) {
      data.set("icon_urn", preset.urn)
      data.set("icon_background_color", preset.color)
    }

    updateWorkspace(data, {
      onSuccess: () => {
        setDraft({})
        toast.success("Workspace settings saved.")
      },
      onError: (error) => {
        toast.error((error as Partial<ApiError>)?.message || "Could not save workspace settings.")
      },
    })
  }

  return (
    <section aria-labelledby="general-settings-title" className="mx-auto w-full max-w-4xl px-5 py-8 sm:px-8 sm:py-12 lg:px-12 lg:py-16">
      <div className="mb-10">
        <h2 id="general-settings-title" className="text-base font-semibold">General</h2>
        <p className="mt-1 text-sm leading-6 text-muted-foreground">
          Manage how {workspace.name} appears and who can join.
        </p>
      </div>

      <form onSubmit={handleSave}>
        <fieldset disabled={isPending} className="min-w-0 space-y-7">
          <div className="space-y-2">
            <label htmlFor="workspace-description" className="text-sm font-medium">Description</label>
            <Textarea
              id="workspace-description"
              value={description}
              onChange={(event) => setDraft((current) => ({ ...current, description: event.target.value }))}
              placeholder="What is this workspace for?"
              rows={3}
              className="min-h-24"
            />
          </div>

          <div className="space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <h3 className="text-sm font-medium">Banner</h3>
              <div className="flex flex-wrap gap-2">
                {hasBanner && (
                  <Button type="button" variant="ghost" size="sm" onClick={() => setDraft((current) => ({ ...current, banner: null }))}>
                    Remove
                  </Button>
                )}
                <Button type="button" variant="outline" size="sm" onClick={() => bannerInput.current?.click()}>
                  <Upload />
                  {hasBanner ? "Replace" : "Upload"}
                </Button>
              </div>
              <input ref={bannerInput} type="file" accept={IMAGE_TYPES} onChange={(event) => handleUpload(event, "banner")} hidden />
            </div>
            <div className={cn(
              "relative flex aspect-[3/1] min-h-24 max-h-56 items-center justify-center overflow-hidden rounded-lg border bg-muted/30",
              !bannerSource && "border-dashed",
            )}>
              {bannerSource ? (
                <Image src={bannerSource} alt="Workspace banner preview" fill unoptimized className="object-cover" />
              ) : (
                <div className="flex items-center gap-2 text-xs text-muted-foreground">
                  {hasBanner && isLoadingBanner ? <Loader2 className="size-4 animate-spin" /> : <ImageIcon className="size-4" />}
                  {hasBanner ? (isLoadingBanner ? "Loading banner…" : "Banner preview unavailable") : "No banner"}
                </div>
              )}
            </div>
          </div>

          <div className="space-y-3">
            <h3 className="text-sm font-medium">Icon</h3>
            <div className="flex flex-wrap items-center gap-4">
              <div
                className="relative flex size-16 shrink-0 items-center justify-center overflow-hidden rounded-2xl bg-muted text-xl font-semibold text-white"
                style={{ backgroundColor: iconSource ? undefined : iconColor }}
              >
                {iconSource ? (
                  <Image src={iconSource} alt="Workspace icon preview" fill unoptimized className="object-cover" />
                ) : PresetIcon ? (
                  <PresetIcon className="size-7" aria-hidden="true" />
                ) : (
                  workspace.name.charAt(0).toUpperCase()
                )}
              </div>
              <div className="flex flex-wrap gap-2">
                <Button type="button" variant="outline" size="sm" onClick={() => iconInput.current?.click()}>
                  <Upload />
                  Upload icon
                </Button>
                <Button type="button" variant="outline" size="sm" aria-expanded={showPresets} onClick={() => setShowPresets((open) => !open)}>
                  <Palette />
                  Choose preset
                </Button>
              </div>
              <input ref={iconInput} type="file" accept={IMAGE_TYPES} onChange={(event) => handleUpload(event, "icon")} hidden />
            </div>
            {showPresets && (
              <div role="group" aria-label="Preset icons" className="flex flex-wrap gap-1.5 rounded-lg border border-border bg-card/50 p-2">
                {PRESET_ICONS.map(({ urn, label, Icon }) => (
                  <Button
                    key={urn}
                    type="button"
                    variant={iconURN === urn ? "secondary" : "ghost"}
                    size="icon"
                    className="size-12"
                    aria-label={label}
                    aria-pressed={iconURN === urn}
                    title={label}
                    onClick={() => selectPreset(urn, iconColor)}
                  >
                    <Icon className="size-7" />
                  </Button>
                ))}
              </div>
            )}
            {iconURN && (
              <div role="group" aria-label="Icon background color" className="space-y-2">
                <p className="text-xs text-muted-foreground">Background color</p>
                <div className="flex flex-wrap gap-2">
                  {WORKSPACE_ICON_COLORS.map(({ value: color, name }) => (
                    <button
                      key={color}
                      type="button"
                      aria-label={name}
                      aria-pressed={iconColor.toUpperCase() === color}
                      onClick={() => selectPreset(iconURN, color)}
                      className={cn(
                        "size-6 rounded-full border border-border outline-none transition-shadow focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background",
                        iconColor.toUpperCase() === color && "ring-1 ring-foreground ring-offset-2 ring-offset-background",
                      )}
                      style={{ backgroundColor: color }}
                    />
                  ))}
                </div>
              </div>
            )}
          </div>

          <div className="space-y-3">
            <h3 id="workspace-visibility" className="text-sm font-medium">Visibility</h3>
            <div role="radiogroup" aria-labelledby="workspace-visibility" className="grid gap-2 sm:grid-cols-2">
              {VISIBILITY_OPTIONS.map(({ value, label, description, Icon }) => (
                <label
                  key={value}
                  className={cn(
                    "flex cursor-pointer items-start gap-3 rounded-lg border border-border px-3 py-3 transition-colors hover:bg-muted/50",
                    access === value && "border-ring bg-muted/50",
                  )}
                >
                  <Icon className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
                  <span className="min-w-0 flex-1">
                    <span className="block text-sm font-medium">{label}</span>
                    <span className="mt-1 block text-xs leading-5 text-muted-foreground">{description}</span>
                  </span>
                  <input
                    type="radio"
                    name="workspace-access"
                    value={value}
                    checked={access === value}
                    onChange={() => setDraft((current) => ({ ...current, access: value }))}
                    className="mt-0.5 size-4 shrink-0 accent-foreground"
                  />
                </label>
              ))}
            </div>
          </div>
        </fieldset>

        <div className="mt-5 flex flex-wrap justify-end gap-2">
          {isDirty && (
            <Button type="button" variant="ghost" size="sm" disabled={isPending} onClick={() => setDraft({})}>
              Discard changes
            </Button>
          )}
          <Button type="submit" size="sm" disabled={!isDirty || isPending}>
            {isPending ? <Loader2 className="animate-spin" /> : <Save />}
            {isPending ? "Saving…" : "Save changes"}
          </Button>
        </div>
      </form>
    </section>
  )
}
