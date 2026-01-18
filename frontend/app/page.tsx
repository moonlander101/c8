import { ThemeToggle } from "@/components/theme-toggle";
import { Search } from "lucide-react";

export default function Home() {
  return (
    <div className="min-h-screen relative overflow-hidden">
      <nav className="fixed top-0 left-0 right-0 z-50 backdrop-blur-md bg-background/50">
        <div className="max-w-7xl mx-auto px-6">
          <div className="flex items-center justify-between h-16">
            <h1 className="text-xl font-bold text-primary">C8</h1>
            <ThemeToggle />
          </div>
        </div>
      </nav>


      <main className="min-h-screen flex items-center bg-linear-to-r bg-background dark:from-primary-900/10">
        <div className="max-w-7xl mx-auto px-6 w-full">
          <div className="flex flex-col md:flex-row gap-8 md:gap-16 items-center">
            <div className="flex-1 flex flex-col justify-center">
              <h1 className="text-4xl md:text-5xl lg:text-6xl font-bold leading-tight mt-8">
                <span className="text-primary">Collaboration</span>, <span className="font-normal">Made </span>
                <span className="text-primary-200">Simple</span>
              </h1>
              
              <div className="flex items-center gap-4 mt-8">
                <button className="bg-primary text-primary-foreground hover:bg-primary/90 transition-colors rounded-lg px-4 py-2 font-medium text-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2">
                  Browse <Search className="inline-block pb-0.5 h-5 w-5" />
                </button>
                <span className="text-lg text-muted-foreground">from 1000+ servers</span>
              </div>
            </div>

            <div className="flex-1 hidden md:block h-[600px] w-full relative">
              <svg viewBox="0 0 600 600" className="w-full h-full" preserveAspectRatio="xMidYMid meet">
                <defs>
                  <linearGradient id="curve1" x1="0%" y1="0%" x2="100%" y2="100%">
                    <stop offset="0%" stopColor="#2e5454" stopOpacity="0.9" />
                    <stop offset="100%" stopColor="#5C8374" stopOpacity="0.7" />
                  </linearGradient>
                  <linearGradient id="curve2" x1="0%" y1="100%" x2="100%" y2="0%">
                    <stop offset="0%" stopColor="#5C8374" stopOpacity="0.6" />
                    <stop offset="100%" stopColor="#9EC8B9" stopOpacity="0.4" />
                  </linearGradient>
                  <linearGradient id="curve3" x1="50%" y1="0%" x2="50%" y2="100%">
                    <stop offset="0%" stopColor="#395f51" stopOpacity="0.8" />
                    <stop offset="100%" stopColor="#65a28e" stopOpacity="0.5" />
                  </linearGradient>
                  <linearGradient id="curve4" x1="100%" y1="50%" x2="0%" y2="50%">
                    <stop offset="0%" stopColor="#9EC8B9" stopOpacity="0.5" />
                    <stop offset="100%" stopColor="#d9f0e7" stopOpacity="0.3" />
                  </linearGradient>
                </defs>

                <path
                  d="M0,300 C100,200 200,400 300,300 C400,200 500,400 600,300 C500,250 400,350 300,300 C200,250 100,350 0,300 Z"
                  stroke="url(#curve1)"
                  strokeWidth="4"
                  fill="none"
                />

                <path
                  d="M0,250 C80,350 180,150 280,250 C380,350 480,150 580,250 C480,200 380,300 280,250 C180,200 80,300 0,250 Z"
                  stroke="url(#curve2)"
                  strokeWidth="3"
                  fill="none"
                />

                <path
                  d="M50,400 C150,300 250,500 350,400 C450,300 550,500 600,400"
                  stroke="url(#curve3)"
                  strokeWidth="5"
                  fill="none"
                />

                <path
                  d="M0,450 C100,380 200,520 300,450 C400,380 500,520 600,450"
                  stroke="url(#curve4)"
                  strokeWidth="2"
                  fill="none"
                />

                <path
                  d="M100,200 C200,100 300,300 400,200 C500,100 600,200 600,200"
                  stroke="#2e5454"
                  strokeWidth="3"
                  fill="none"
                  opacity="0.5"
                />

                <path
                  d="M0,350 C120,280 240,420 360,350 C480,280 600,350 600,350"
                  stroke="#5C8374"
                  strokeWidth="2.5"
                  fill="none"
                  opacity="0.4"
                />

                <path
                  d="M150,500 C250,400 350,550 450,500 C500,475 550,500 600,500"
                  stroke="#395f51"
                  strokeWidth="2"
                  fill="none"
                  opacity="0.6"
                />
              </svg>
            </div>
          </div>
        </div>
      </main>
    </div>
  );
}
