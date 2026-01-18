import { ThemeToggle } from "@/components/theme-toggle";

export default function Home() {
  return (
    <div className="min-h-screen bg-background">
      <nav className="flex items-center justify-between border-b border-border px-6 py-4">
        <h1 className="text-xl font-bold text-primary">C8 Design System</h1>
        <ThemeToggle />
      </nav>

      <main className="max-w-6xl mx-auto px-6 py-12 space-y-16">
        <section className="space-y-4">
          <h2 className="text-3xl font-bold text-foreground">Typography</h2>
          <div className="space-y-4">
            <h1 className="text-4xl font-bold text-foreground">Heading 1 - Bold 40px</h1>
            <h2 className="text-3xl font-bold text-foreground">Heading 2 - Bold 32px</h2>
            <h3 className="text-2xl font-medium text-foreground">Heading 3 - Medium 24px</h3>
            <p className="text-base text-foreground">Body text - Regular 16px. This is how paragraph text looks in your design system. It should be legible and comfortable to read.</p>
            <p className="text-sm text-muted-foreground">Small text - Regular 14px. Used for secondary information.</p>
          </div>
        </section>

        <section className="space-y-4">
          <h2 className="text-3xl font-bold text-foreground">Primary Color Palette</h2>
          <div className="grid grid-cols-2 md:grid-cols-5 gap-4">
            <div className="space-y-2">
              <div className="h-20 rounded-md bg-primary-50 border border-border" />
              <p className="text-sm text-muted-foreground">Primary 50</p>
            </div>
            <div className="space-y-2">
              <div className="h-20 rounded-md bg-primary-100 border border-border" />
              <p className="text-sm text-muted-foreground">Primary 100</p>
            </div>
            <div className="space-y-2">
              <div className="h-20 rounded-md bg-primary-200 border border-border" />
              <p className="text-sm text-muted-foreground">Primary 200</p>
            </div>
            <div className="space-y-2">
              <div className="h-20 rounded-md bg-primary-300 border border-border" />
              <p className="text-sm text-muted-foreground">Primary 300</p>
            </div>
            <div className="space-y-2">
              <div className="h-20 rounded-md bg-primary-400 border border-border" />
              <p className="text-sm text-muted-foreground">Primary 400</p>
            </div>
            <div className="space-y-2">
              <div className="h-20 rounded-md bg-primary-500 border border-border" />
              <p className="text-sm text-muted-foreground">Primary 500</p>
            </div>
            <div className="space-y-2">
              <div className="h-20 rounded-md bg-primary-600 border border-border" />
              <p className="text-sm text-muted-foreground">Primary 600</p>
            </div>
            <div className="space-y-2">
              <div className="h-20 rounded-md bg-primary-700 border border-border" />
              <p className="text-sm text-muted-foreground">Primary 700</p>
            </div>
            <div className="space-y-2">
              <div className="h-20 rounded-md bg-primary-800 border border-border" />
              <p className="text-sm text-muted-foreground">Primary 800</p>
            </div>
            <div className="space-y-2">
              <div className="h-20 rounded-md bg-primary-900 border border-border" />
              <p className="text-sm text-muted-foreground">Primary 900</p>
            </div>
            <div className="space-y-2">
              <div className="h-20 rounded-md bg-primary-950 border border-border" />
              <p className="text-sm text-muted-foreground">Primary 950</p>
            </div>
          </div>
        </section>

        <section className="space-y-4">
          <h2 className="text-3xl font-bold text-foreground">Semantic Colors</h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-8">
            <div className="space-y-4">
              <h3 className="text-lg font-semibold text-foreground">Success</h3>
              <div className="space-y-2">
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-success-100 border border-border" />
                  <p className="text-xs text-muted-foreground">Success 100</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-success-300 border border-border" />
                  <p className="text-xs text-muted-foreground">Success 300</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-success-500 border border-border" />
                  <p className="text-xs text-muted-foreground">Success 500</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-success-700 border border-border" />
                  <p className="text-xs text-muted-foreground">Success 700</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-success-900 border border-border" />
                  <p className="text-xs text-muted-foreground">Success 900</p>
                </div>
              </div>
            </div>
            <div className="space-y-4">
              <h3 className="text-lg font-semibold text-foreground">Warning</h3>
              <div className="space-y-2">
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-warning-100 border border-border" />
                  <p className="text-xs text-muted-foreground">Warning 100</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-warning-300 border border-border" />
                  <p className="text-xs text-muted-foreground">Warning 300</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-warning-500 border border-border" />
                  <p className="text-xs text-muted-foreground">Warning 500</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-warning-700 border border-border" />
                  <p className="text-xs text-muted-foreground">Warning 700</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-warning-900 border border-border" />
                  <p className="text-xs text-muted-foreground">Warning 900</p>
                </div>
              </div>
            </div>
            <div className="space-y-4">
              <h3 className="text-lg font-semibold text-foreground">Error</h3>
              <div className="space-y-2">
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-error-100 border border-border" />
                  <p className="text-xs text-muted-foreground">Error 100</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-error-300 border border-border" />
                  <p className="text-xs text-muted-foreground">Error 300</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-error-500 border border-border" />
                  <p className="text-xs text-muted-foreground">Error 500</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-error-700 border border-border" />
                  <p className="text-xs text-muted-foreground">Error 700</p>
                </div>
                <div className="space-y-1">
                  <div className="h-12 rounded-md bg-error-900 border border-border" />
                  <p className="text-xs text-muted-foreground">Error 900</p>
                </div>
              </div>
            </div>
          </div>
        </section>

        <section className="space-y-4">
          <h2 className="text-3xl font-bold text-foreground">Gray Scale</h2>
          <div className="grid grid-cols-2 md:grid-cols-6 gap-4">
            <div className="space-y-2">
              <div className="h-16 rounded-md bg-gray-50 border border-border" />
              <p className="text-xs text-muted-foreground">Gray 50</p>
            </div>
            <div className="space-y-2">
              <div className="h-16 rounded-md bg-gray-100 border border-border" />
              <p className="text-xs text-muted-foreground">Gray 100</p>
            </div>
            <div className="space-y-2">
              <div className="h-16 rounded-md bg-gray-200 border border-border" />
              <p className="text-xs text-muted-foreground">Gray 200</p>
            </div>
            <div className="space-y-2">
              <div className="h-16 rounded-md bg-gray-300 border border-border" />
              <p className="text-xs text-muted-foreground">Gray 300</p>
            </div>
            <div className="space-y-2">
              <div className="h-16 rounded-md bg-gray-400 border border-border" />
              <p className="text-xs text-muted-foreground">Gray 400</p>
            </div>
            <div className="space-y-2">
              <div className="h-16 rounded-md bg-gray-500 border border-border" />
              <p className="text-xs text-muted-foreground">Gray 500</p>
            </div>
            <div className="space-y-2">
              <div className="h-16 rounded-md bg-gray-600 border border-border" />
              <p className="text-xs text-muted-foreground">Gray 600</p>
            </div>
            <div className="space-y-2">
              <div className="h-16 rounded-md bg-gray-700 border border-border" />
              <p className="text-xs text-muted-foreground">Gray 700</p>
            </div>
            <div className="space-y-2">
              <div className="h-16 rounded-md bg-gray-800 border border-border" />
              <p className="text-xs text-muted-foreground">Gray 800</p>
            </div>
            <div className="space-y-2">
              <div className="h-16 rounded-md bg-gray-900 border border-border" />
              <p className="text-xs text-muted-foreground">Gray 900</p>
            </div>
            <div className="space-y-2">
              <div className="h-16 rounded-md bg-gray-950 border border-border" />
              <p className="text-xs text-muted-foreground">Gray 950</p>
            </div>
          </div>
        </section>

        <section className="space-y-4">
          <h2 className="text-3xl font-bold text-foreground">UI Components Examples</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-8">
            <div className="p-6 rounded-lg border border-border bg-card">
              <h3 className="text-lg font-semibold text-foreground mb-4">Buttons</h3>
              <div className="space-y-3">
                <button className="w-full h-10 px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary-600 transition-colors font-medium">
                  Primary Button
                </button>
                <button className="w-full h-10 px-4 py-2 bg-secondary text-secondary-foreground rounded-md hover:bg-secondary/80 transition-colors font-medium">
                  Secondary Button
                </button>
                <button className="w-full h-10 px-4 py-2 bg-destructive text-destructive-foreground rounded-md hover:bg-destructive/90 transition-colors font-medium">
                  Destructive Button
                </button>
              </div>
            </div>

            <div className="p-6 rounded-lg border border-border bg-card space-y-4">
              <h3 className="text-lg font-semibold text-foreground">Cards</h3>
              <div className="p-4 rounded-md border border-border bg-background space-y-2">
                <h4 className="text-lg font-semibold text-foreground">Card Title</h4>
                <p className="text-sm text-muted-foreground">
                  This is a card component with standard spacing and borders.
                </p>
              </div>
              <div className="p-4 rounded-md border-2 border-primary bg-primary/5 space-y-2">
                <h4 className="text-lg font-semibold text-primary">Highlighted Card</h4>
                <p className="text-sm text-muted-foreground">
                  A card with primary color accent.
                </p>
              </div>
            </div>
          </div>
        </section>

        <section className="space-y-4">
          <h2 className="text-3xl font-bold text-foreground">Dark Mode Support</h2>
          <p className="text-base text-muted-foreground">
            Click the theme toggle in the navigation to switch between light and dark modes. 
            All colors and components adapt automatically.
          </p>
        </section>
      </main>
    </div>
  );
}
