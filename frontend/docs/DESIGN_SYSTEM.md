# C8 Frontend Design System

A corporate design system built with Next.js, Tailwind CSS v4, and shadcn/ui.

## Overview

This design system features a custom green/teal color palette with full dark mode support, built on modern web technologies.

### Tech Stack
- **Framework**: Next.js 16.1.3 with App Router
- **Styling**: Tailwind CSS v4 with custom theme
- **UI Components**: shadcn/ui component library
- **Theme**: next-themes for dark mode support
- **Font**: Rubik (Google Fonts)
- **TypeScript**: Full type safety
- **Linting**: ESLint configured

## Color Palette

### Primary Green/Teal Scale (50-950)

| Shade | Hex | Usage |
|-------|-----|-------|
| 50 | `#d9f0e7` | Accent colors, highlights, hover backgrounds |
| 100 | `#9EC8B9` | Secondary backgrounds, borders |
| 200 | `#65a28e` | Light backgrounds |
| 300 | `#5C8374` | Muted elements, secondary text |
| 400 | `#395f51` | Medium accents |
| 500 | `#2e5454` | **Main brand color** - buttons, links, primary text |
| 600 | `#1B4242` | Darker accents, borders |
| 700 | `#203a4a` | Deep accents |
| 800 | `#092635` | Dark mode backgrounds |
| 900 | `#061d28` | Dark mode cards |
| 950 | `#04151c` | Deepest dark backgrounds |

### Semantic Variables

The design system uses semantic CSS variables that automatically adapt between light/dark modes.

#### Light Mode
| Variable | Value | Usage |
|----------|--------|-------|
| `--background` | White (`#ffffff`) | Page background |
| `--foreground` | Dark green (`#0d1414`) | Primary text |
| `--primary` | Main brand (`#2e5454`) | Primary buttons, links |
| `--primary-foreground` | White | Text on primary buttons |
| `--secondary` | Light green (`#9EC8B9`) | Secondary buttons, accents |
| `--secondary-foreground` | Dark green | Text on secondary buttons |
| `--muted` | Light green (`#9EC8B9`) | Disabled states, subtle backgrounds |
| `--muted-foreground` | Dark green | Secondary text, disabled text |
| `--accent` | Very light green (`#d9f0e7`) | Hover states, highlights |
| `--accent-foreground` | Dark green | Text on accent backgrounds |
| `--destructive` | Red (`#EF4444`) | Error states, destructive actions |
| `--destructive-foreground` | White | Text on destructive buttons |
| `--border` | Very light green (`#d9f0e7`) | Input borders, dividers |
| `--input` | Very light green (`#d9f0e7`) | Input field backgrounds |
| `--ring` | Main brand (`#2e5454`) | Focus rings |

#### Dark Mode
| Variable | Value | Usage |
|----------|--------|-------|
| `--background` | Deep dark (`#092635`) | Page background |
| `--foreground` | Light green (`#b3c8c3`) | Primary text |
| `--primary` | Main brand (`#2e5454`) | Primary buttons, links |
| `--primary-foreground` | White | Text on primary buttons |
| `--secondary` | Medium green (`#5C8374`) | Secondary elements |
| `--secondary-foreground` | Light green | Text on secondary buttons |
| `--muted` | Medium green (`#5C8374`) | Muted elements |
| `--muted-foreground` | Light green (`#b3c8c3`) | Secondary text |
| `--accent` | Darker green (`#203a4a`) | Hover states |
| `--accent-foreground` | Light green | Text on accent backgrounds |
| `--destructive` | Red (`#DC2626`) | Error states, destructive actions |
| `--destructive-foreground` | White | Text on destructive buttons |
| `--border` | Dark green (`#2a4848`) | Input borders, dividers |
| `--input` | Dark green (`#2a4848`) | Input field backgrounds |
| `--ring` | Main brand (`#2e5454`) | Focus rings |

### Other Color Scales

#### Success Colors (Green)
- 50: `#F0FDF4`, 100: `#DCFCE7`, 200: `#BBF7D0`, 300: `#86EFAC`, 400: `#4ADE80`
- 500: `#22C55E`, 600: `#16A34A`, 700: `#15803D`, 800: `#166534`, 900: `#14532D`

#### Warning Colors (Yellow)
- 50: `#FEFCE8`, 100: `#FEF9C3`, 200: `#FEF08A`, 300: `#FDE047`, 400: `#FACC15`
- 500: `#EAB308`, 600: `#CA8A04`, 700: `#A16207`, 800: `#854D0E`, 900: `#713F12`

#### Error Colors (Red)
- 50: `#FEF2F2`, 100: `#FEE2E2`, 200: `#FECACA`, 300: `#FCA5A5`, 400: `#F87171`
- 500: `#EF4444`, 600: `#DC2626`, 700: `#B91C1C`, 800: `#991B1B`, 900: `#7F1D1D`

#### Gray Scale (Cool Gray - Blue Tint)
- Used for text, borders, backgrounds
- 50: `#F8FAFC`, 100: `#F1F5F9`, 200: `#E2E8F0`, 300: `#CBD5E1`, 400: `#94A3B8`
- 500: `#64748B`, 600: `#475569`, 700: `#334155`, 800: `#1E293B`, 900: `#0F172A`, 950: `#020617`

## Typography

**Font Family**: Rubik (Google Fonts)
- **Weights**: 300 (Light), 400 (Regular), 500 (Medium), 700 (Bold)
- **Display**: `swap` for better performance

**Type Scale**
| Class | Size | Usage |
|-------|------|-------|
| `text-xs` | 12px | Small labels, captions |
| `text-sm` | 14px | Secondary information |
| `text-base` | 16px | Body text, paragraphs |
| `text-lg` | 18px | Emphasized body text |
| `text-xl` | 20px | Subheadings |
| `text-2xl` | 24px | Section headings |
| `text-3xl` | 30px | Page headings |
| `text-4xl` | 36px | Hero headings |

**Font Weights**
- `font-light`: 300
- `font-normal`: 400
- `font-medium`: 500
- `font-bold`: 700

## Component Structure

```
frontend/
├── app/
│   ├── layout.tsx          # Root layout with theme provider
│   ├── page.tsx            # Design system showcase
│   └── globals.css          # Tailwind config with custom colors
├── components/
│   ├── theme-provider.tsx  # Dark mode provider
│   ├── theme-toggle.tsx     # Theme switch button
│   └── ui/                 # shadcn/ui components
└── lib/
    └── utils.ts            # Utility functions (cn helper)
```

## Usage Examples

### Buttons

```tsx
// Primary button (brand color)
<button className="bg-primary text-primary-foreground hover:bg-primary-600 rounded-md px-4 py-2">
  Submit
</button>

// Secondary button
<button className="bg-secondary text-secondary-foreground hover:bg-secondary/80 rounded-md px-4 py-2">
  Cancel
</button>

// Destructive button
<button className="bg-destructive text-destructive-foreground hover:bg-destructive/90 rounded-md px-4 py-2">
  Delete
</button>
```

### Cards

```tsx
// Standard card
<div className="bg-card border border-border rounded-md p-6">
  <h3 className="text-xl font-semibold">Card Title</h3>
  <p className="text-muted-foreground">Card content goes here</p>
</div>

// Highlighted card
<div className="bg-card border-2 border-primary bg-primary/5 rounded-md p-6">
  <h3 className="text-xl font-semibold text-primary">Highlighted Card</h3>
  <p className="text-muted-foreground">Brand color accent</p>
</div>
```

### Text

```tsx
// Primary text
<p className="text-foreground">Regular body text</p>

// Muted text
<p className="text-muted-foreground">Secondary information</p>

// Text with brand color
<p className="text-primary">Important or highlighted text</p>

// Success text
<p className="text-success-500">Success message</p>

// Error text
<p className="text-error-500">Error message</p>
```

### Direct Color Usage

```tsx
// Using specific shade from primary palette
<div className="bg-primary-500 text-white">
  Direct primary-500 background
</div>

<div className="bg-primary-100 text-primary-900">
  Light background with dark text
</div>

// Using semantic variables
<div className="bg-background text-foreground">
  Follows current theme
</div>
```

### Inputs

```tsx
<input
  type="text"
  placeholder="Enter text"
  className="w-full px-4 py-2 rounded-md border border-input bg-background focus:outline-none focus:ring-2 focus:ring-ring"
/>
```

## Dark Mode

The design system supports dark mode with automatic theme switching.

### Using Theme Toggle

```tsx
import { ThemeToggle } from "@/components/theme-toggle";

<ThemeToggle />
```

### Using useTheme Hook

```tsx
import { useTheme } from "next-themes";

function MyComponent() {
  const { theme, setTheme } = useTheme();

  return (
    <div>
      <p>Current theme: {theme}</p>
      <button onClick={() => setTheme("dark")}>Switch to Dark</button>
      <button onClick={() => setTheme("light")}>Switch to Light</button>
      <button onClick={() => setTheme("system")}>Use System Preference</button>
    </div>
  );
}
```

### Theme-Specific Styling

Tailwind's `dark:` modifier automatically applies styles when dark mode is active:

```tsx
// Different styles for light/dark modes
<div className="bg-white dark:bg-gray-900 text-black dark:text-white">
  Theme-aware content
</div>

// Using semantic variables (automatic adaptation)
<div className="bg-background text-foreground">
  Automatically adapts to theme
</div>
```

## Design Tokens

### Spacing

Tailwind's default spacing scale (0.25rem increments):
- `p-4` = 1rem = 16px
- `gap-4` = 1rem = 16px
- `m-4` = 1rem = 16px

### Border Radius

- `rounded-sm` = 0.25rem = 4px
- `rounded-md` = 0.375rem = 6px
- `rounded-lg` = 0.5rem = 8px

### Shadows

Subtle corporate-style shadows for depth and hierarchy:
- `shadow-sm` - Subtle elevation
- `shadow-md` - Standard elevation
- `shadow-lg` - High elevation (modals, dropdowns)

## Development

### Start Development Server

```bash
cd frontend
npm run dev
```

Server runs at http://localhost:3000

### Build for Production

```bash
cd frontend
npm run build
```

### Run Linting

```bash
cd frontend
npm run lint
```

### Type Checking

TypeScript is configured with strict mode for type safety.

## Best Practices

1. **Use Semantic Variables**: Prefer `bg-primary` over `bg-primary-500` for better theme adaptability
2. **Follow Component Patterns**: Use shadcn/ui components as a foundation
3. **Test in Both Themes**: Always verify UI in both light and dark modes
4. **Use Contrast Ratios**: Ensure text colors meet WCAG accessibility standards
5. **Consistent Spacing**: Use Tailwind's spacing scale for consistent layouts
6. **Responsive Design**: Test on mobile, tablet, and desktop breakpoints
7. **Accessibility**: Include proper ARIA labels and keyboard navigation support

## Accessibility

### Focus States

All interactive elements should have visible focus states:

```tsx
<button className="focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring">
  Accessible button
</button>
```

### Color Contrast

- Light mode text: `#0d1414` on `#ffffff` (contrast ratio ~16:1)
- Dark mode text: `#b3c8c3` on `#092635` (contrast ratio ~7:1)
- Both exceed WCAG AA standard of 4.5:1

### ARIA Labels

Always include meaningful ARIA labels for interactive elements:

```tsx
<button aria-label="Close dialog">
  <X className="h-4 w-4" />
</button>
```

## Features

✅ Full dark mode support with smooth transitions
✅ Custom green/teal color palette
✅ Semantic color variables for theme adaptation
✅ shadcn/ui component system
✅ Responsive design with mobile-first approach
✅ TypeScript for type safety
✅ ESLint for code quality
✅ Modern Rubik font
✅ WCAG-compliant contrast ratios
✅ Accessible focus states
