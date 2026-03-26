import { Hero } from "@/components/hero";
import Overview from "@/components/overview";

export default function Home() {
  return (
    <div>
      <nav className="fixed top-0 left-0 right-0 z-50 backdrop-blur-md bg-background/50">
        <div className="max-w-7xl mx-auto px-6">
          <div className="flex items-center justify-between h-16">
            <h1 className="text-xl font-bold text-primary">C8</h1>
          </div>
        </div>
      </nav>

      <Hero />
      <div className="w-full bg-accent/20">
        <Overview/>
      </div>
    </div>
  );
}
