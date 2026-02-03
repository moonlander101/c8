import { Search } from "lucide-react";

export function Hero() {
  return (
    <section className="min-h-screen relative overflow-hidden flex items-center bg-transparent pt-16">
      <div className="w-full h-full">
        <div className="flex flex-col md:flex-row items-center h-full max-w-7xl mx-auto">
          <div className="w-full md:w-1/2 flex flex-col justify-center px-6">
            <h1 className="text-4xl md:text-5xl lg:text-6xl font-bold leading-tight">
              <span className="text-primary">Collaboration</span>, <span className="font-normal">Made </span>
              <span className="text-primary-200">Simple</span>
            </h1>
            
            <div className="flex items-center gap-4 mt-8">
              <button className="bg-primary text-primary-foreground hover:bg-primary/90 transition-colors rounded-lg px-4 py-2 text-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2">
                Browse <Search className="inline-block pb-0.5 h-5 w-5" />
              </button>
              <span className="text-lg text-muted-foreground">from 1000+ servers</span>
            </div>
          </div>

          <div className="w-full md:w-1/2 hidden md:flex items-center justify-center h-full min-h-[600px] px-6">
            <svg className="w-full h-full max-h-[600px]" viewBox="0 0 600 600" preserveAspectRatio="xMidYMid meet">
              <defs>
                <pattern id="grid" width="60" height="60" patternUnits="userSpaceOnUse">
                  <path d="M 60 0 L 0 0 L 0 60 L 60 60 L 60 0" fill="none" stroke="#5C8374" strokeWidth="1" opacity="0.3" />
                </pattern>
                <linearGradient id="line1" x1="0%" y1="0%" x2="100%" y2="100%">
                  <stop offset="0%" stopColor="#2e5454" stopOpacity="0.8" />
                  <stop offset="100%" stopColor="#5C8374" stopOpacity="0.5" />
                </linearGradient>
                <linearGradient id="line2" x1="100%" y1="0%" x2="0%" y2="100%">
                  <stop offset="0%" stopColor="#395f51" stopOpacity="0.7" />
                  <stop offset="100%" stopColor="#9EC8B9" stopOpacity="0.4" />
                </linearGradient>
              </defs>

              <rect width="100%" height="100%" fill="url(#grid)" />

            </svg>
          </div>
        </div>
      </div>
    </section>
  );
}
