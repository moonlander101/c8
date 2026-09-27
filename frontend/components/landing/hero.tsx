"use client";

import { ArrowRight, BookOpen, GitPullRequest, MessageSquare } from "lucide-react";
import { useAuth } from "@/hooks/use-auth";
import Image from "next/image";
import { useRouter } from "next/navigation";

export function Hero() {
  const { isAuthenticated } = useAuth();
  const router = useRouter();

  return (
    <section className="relative max-h-[100vh] flex items-center bg-background overflow-hidden selection:bg-primary/20">
      <div className="w-full max-w-7xl mx-auto px-6 lg:px-8 relative z-10">
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-16 items-center pt-20">
          
          {/* Left Content - Minimal */}
          <div className="flex flex-col justify-center max-w-xl z-20">
            <h1 className="text-5xl sm:text-6xl lg:text-7xl font-semibold tracking-tight text-foreground leading-[1.05]">
              Your team&apos;s <br />
              <span className="text-primary">unified workspace.</span>
            </h1>
            
            <p className="mt-6 text-lg text-muted-foreground max-w-md leading-relaxed">
              Everything your engineering team needs to build software together—all in one place.
            </p>
            
            <div className="flex items-center gap-4 mt-10">
              <button 
                onClick={() => router.push("/workspace")}
                className="inline-flex items-center justify-center gap-2 bg-primary text-primary-foreground font-medium px-7 py-3.5 rounded-lg shadow-sm hover:bg-primary/90 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
              >
                {isAuthenticated ? "Go to Workspace" : "Create Workspace"}
                <ArrowRight className="w-4 h-4" />
              </button>
            </div>
          </div>

          {/* Right Content - Structured Workspace Visual */}
          <div className="relative hidden lg:flex items-center justify-center h-[600px]">
            {/* Background geometric mesh (Grid) */}
            <svg className="absolute inset-0 w-full h-full opacity-[0.15] text-primary pointer-events-none" viewBox="0 0 600 600" preserveAspectRatio="xMidYMid meet">
              <defs>
                <pattern id="grid-pattern" width="40" height="40" patternUnits="userSpaceOnUse">
                  <path d="M 40 0 L 0 0 0 40" fill="none" stroke="currentColor" strokeWidth="1" />
                </pattern>
              </defs>
              <rect width="100%" height="100%" fill="url(#grid-pattern)" />
            </svg>

            {/* Connecting Orthogonal Dotted Lines */}
            <svg className="absolute inset-0 w-full h-full -z-10 pointer-events-none" viewBox="0 0 600 600" preserveAspectRatio="xMidYMid meet">
              {/* Line to Docs (Top) */}
              <line x1="300" y1="300" x2="300" y2="108" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-primary/40" strokeDasharray="6 6" />
              
              {/* Line to Chat (Left) */}
              <line x1="300" y1="300" x2="108" y2="300" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-primary/40" strokeDasharray="6 6" />
              
              {/* Line to Review (Right) */}
              <line x1="300" y1="300" x2="492" y2="300" fill="none" stroke="currentColor" strokeWidth="1.5" className="text-primary/40" strokeDasharray="6 6" />
            </svg>

            <div className="relative w-full h-full max-w-[600px] flex items-center justify-center">
              
              {/* Central Hub Glow */}
              <div className="absolute left-1/2 top-1/2 -translate-x-1/2 -translate-y-1/2 w-56 h-56 bg-primary/20 blur-2xl rounded-full z-30 pointer-events-none" />

              {/* Central Hub */}
              <div 
                className="absolute left-1/2 top-1/2 -translate-x-1/2 -translate-y-1/2 w-40 h-40 bg-primary flex items-center justify-center z-40 shadow-[0_0_40px_rgba(var(--primary),0.4)] transition-transform hover:scale-105 duration-300"
                style={{ clipPath: 'polygon(30% 0%, 70% 0%, 100% 30%, 100% 70%, 70% 100%, 30% 100%, 0% 70%, 0% 30%)' }}
              >
                <Image
                  src="/logo-white.png"
                  alt="C8"
                  width={104}
                  height={104}
                  className="size-24 object-contain"
                />
              </div>

              {/* App 1: Docs (Top) */}
              <div className="absolute top-[60px] left-1/2 -translate-x-1/2 w-24 h-24 bg-background/80 backdrop-blur-md border border-border rounded-2xl shadow-sm flex items-center justify-center transition-transform hover:-translate-y-2 duration-300 z-30 group">
                <BookOpen className="w-10 h-10 text-muted-foreground group-hover:text-primary transition-colors duration-300" />
              </div>

              {/* App 2: Chat (Left) */}
              <div className="absolute left-[60px] top-1/2 -translate-y-1/2 w-24 h-24 bg-background/80 backdrop-blur-md border border-border rounded-2xl shadow-sm flex items-center justify-center transition-transform hover:-translate-x-2 duration-300 z-30 group">
                <MessageSquare className="w-10 h-10 text-muted-foreground group-hover:text-primary transition-colors duration-300" />
              </div>

              {/* App 3: Code Review (Right) */}
              <div className="absolute right-[60px] top-1/2 -translate-y-1/2 w-24 h-24 bg-background/80 backdrop-blur-md border border-border rounded-2xl shadow-sm flex items-center justify-center transition-transform hover:translate-x-2 duration-300 z-30 group">
                <GitPullRequest className="w-10 h-10 text-muted-foreground group-hover:text-primary transition-colors duration-300" />
              </div>

            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
