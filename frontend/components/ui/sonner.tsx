"use client"

import { useTheme } from "next-themes"
import { Toaster as Sonner, type ToasterProps } from "sonner"
import { CircleCheckIcon, InfoIcon, TriangleAlertIcon, OctagonXIcon, Loader2Icon } from "lucide-react"

const Toaster = ({ ...props }: ToasterProps) => {
  const { theme = "system" } = useTheme()

  return (
    <Sonner
      theme={theme as ToasterProps["theme"]}
      className="toaster group"
      icons={{
        success: (
          <CircleCheckIcon className="size-4" />
        ),
        info: (
          <InfoIcon className="size-4" />
        ),
        warning: (
          <TriangleAlertIcon className="size-4" />
        ),
        error: (
          <OctagonXIcon className="size-4" />
        ),
        loading: (
          <Loader2Icon className="size-4 animate-spin" />
        ),
      }}
      style={
        {
          "--normal-bg": "var(--popover)",
          "--normal-text": "var(--popover-foreground)",
          "--normal-border": "var(--border)",
          "--border-radius": "var(--radius)",
        } as React.CSSProperties
      }
      toastOptions={{
        classNames: {
          toast: "cn-toast",
          success: "!bg-success-50 !text-success-900 !border-success-200 dark:!bg-success-900/20 dark:!text-success-300 dark:!border-success-800",
          warning: "!bg-warning-50 !text-warning-900 !border-warning-200 dark:!bg-warning-900/20 dark:!text-warning-300 dark:!border-warning-800",
          error: "!bg-error-50 !text-error-900 !border-error-200 dark:!bg-error-900/20 dark:!text-error-300 dark:!border-error-800",
        },
      }}
      {...props}
    />
  )
}

export { Toaster }
