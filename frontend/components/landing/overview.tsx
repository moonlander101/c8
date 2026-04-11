import { cn } from "@/lib/utils";
import { MessageSquare, FileText, GitPullRequest, Layout } from "lucide-react";

export default function Overview() {
  return (
    <section className="relative w-full max-w-7xl mx-auto px-6 lg:px-8 py-24 md:py-32">
      
      {/* Top Centered Header to differentiate from Hero's left-aligned text */}
      <div className="flex flex-col items-center text-center max-w-3xl mx-auto mb-20">
        <h2 className="text-4xl md:text-5xl lg:text-6xl font-semibold tracking-tight text-foreground leading-tight mb-6">
          Everything you need in <span className="text-primary">one place</span>
        </h2>
        <p className="text-lg md:text-xl text-muted-foreground leading-relaxed">
          C8 combines the core tools engineering teams use every day into a single, unified workspace architecture. Stop context switching and start building.
        </p>
      </div>

      {/* Feature Grid - Masonry/Bento style */}
      <div className="grid grid-cols-1 md:grid-cols-12 gap-6 lg:gap-8">
        
        {/* Chat Card - Spans 7 columns on md+ */}
        <div className="md:col-span-7 group flex flex-col p-8 rounded-3xl bg-card border hover:border-blue-500 transition-colors duration-300 overflow-hidden relative min-h-[380px]">
          <div className="absolute top-0 right-0 w-[400px] h-[400px] bg-blue-500/5 blur-[100px] rounded-full pointer-events-none" />
          
          <div className="flex items-center gap-3 mb-4 relative z-10">
            <div className="w-10 h-10 rounded-xl bg-blue-500/10 flex items-center justify-center border border-blue-500/20">
              <MessageSquare className="w-5 h-5 text-blue-500" />
            </div>
            <h3 className="text-xl font-semibold">Chat & Collaborate</h3>
          </div>
          
          <p className="text-muted-foreground mb-8 max-w-md relative z-10">
            Real-time communication integrated directly into your workspace. Keep conversations in context.
          </p>

          {/* Chat Visual Graphic */}
          <div className="mt-auto relative z-10 w-full max-w-sm ml-auto">
            <div className="bg-background/80 backdrop-blur-sm border border-border rounded-2xl p-4 shadow-lg space-y-4">
              <div className="flex gap-3">
                <div className="w-8 h-8 rounded-full bg-primary/20 flex-shrink-0" />
                <div className="bg-muted p-3 rounded-2xl rounded-tl-sm text-xs text-foreground w-[78%] border border-border">
                  Did we decide on the new API structure for the v2 release?
                </div>
              </div>
              <div className="flex gap-3 flex-row-reverse">
                <div className="w-8 h-8 rounded-full bg-blue-500/20 flex-shrink-0" />
                <div className="bg-blue-500/10 text-blue-600 dark:text-blue-400 p-3 rounded-2xl rounded-tr-sm text-xs w-[75%] border border-blue-500/20 text-right">
                  Yes, check the docs app. I just updated the schema there.
                </div>
              </div>
            </div>
          </div>
        </div>

        {/* Docs Card - Spans 5 columns on md+ */}
        <div className={cn("border hover:border-orange-500", "md:col-span-5 group flex flex-col p-8 rounded-3xl bg-card transition-colors duration-300 overflow-hidden relative min-h-[380px]")}>
          <div className="absolute bottom-0 right-0 w-[300px] h-[300px] bg-orange-500/5 blur-[80px] rounded-full pointer-events-none" />
          
          <div className="flex items-center gap-3 mb-4 relative z-10">
            <div className="w-10 h-10 rounded-xl bg-orange-500/10 flex items-center justify-center border border-orange-500/20">
              <FileText className="w-5 h-5 text-orange-500" />
            </div>
            <h3 className="text-xl font-semibold">Living Docs</h3>
          </div>
          
          <p className="text-muted-foreground mb-8 relative z-10">
            Create and organize project documentation alongside your code.
          </p>

          {/* Docs Visual Graphic */}
          <div className="mt-auto relative z-10 bg-background/80 backdrop-blur-sm border border-border rounded-xl p-5 shadow-lg w-full max-w-sm">
            <div className="h-4 w-3/4 bg-foreground/10 rounded mb-6" />
            <div className="space-y-3">
              <div className="h-2 w-full bg-muted rounded" />
              {/* <div className="h-2 w-full bg-muted rounded" /> */}
              <div className="h-2 w-5/6 bg-muted rounded" />
              {/* <div className="h-2 w-4/6 bg-muted rounded" /> */}
            </div>
            <div className="mt-6 flex gap-2">
              <div className="h-6 w-16 bg-orange-500/10 rounded border border-orange-500/20" />
              <div className="h-6 w-20 bg-muted rounded border border-border" />
            </div>
          </div>
        </div>

        {/* Code Review Card - Spans full width (12 cols) */}
        <div className="md:col-span-12 group flex flex-col md:flex-row p-8 lg:p-10 rounded-3xl bg-card border border-border hover:border-green-500 transition-colors duration-300 overflow-hidden relative">
          <div className="absolute top-1/2 left-1/4 w-[500px] h-[200px] bg-green-500/5 blur-[100px] rounded-full pointer-events-none -translate-y-1/2" />
          
          <div className="md:w-1/2 flex flex-col justify-center relative z-10 pr-8 mb-8 md:mb-0">
            <div className="flex items-center gap-3 mb-4">
              <div className="w-10 h-10 rounded-xl bg-green-500/10 flex items-center justify-center border border-green-500/20">
                <GitPullRequest className="w-5 h-5 text-green-500" />
              </div>
              <h3 className="text-2xl font-semibold">Code Reviews</h3>
            </div>
            
            <p className="text-lg text-muted-foreground mb-6">
              Streamlined PR reviews with inline comments and instant feedback loops. Catch bugs before they merge and ship with confidence.
            </p>
            
            <div className="flex items-center gap-4">
              <div className="flex -space-x-2">
                {[1, 2, 3].map((i) => (
                  <div key={i} className="w-8 h-8 rounded-full border-2 border-card bg-muted" />
                ))}
              </div>
              <span className="text-sm font-medium text-muted-foreground">3 reviewers requested</span>
            </div>
          </div>

          {/* Code Review Visual Graphic */}
          <div className="md:w-1/2 relative z-10 flex items-center justify-end">
            <div className="w-full bg-[#0d1117] border border-white/10 rounded-2xl overflow-hidden shadow-2xl font-mono text-xs sm:text-sm">
              {/* Fake Window Header */}
              <div className="bg-[#161b22] px-4 py-3 border-b border-white/10 flex items-center gap-2">
                <div className="w-3 h-3 rounded-full bg-red-500/80" />
                <div className="w-3 h-3 rounded-full bg-yellow-500/80" />
                <div className="w-3 h-3 rounded-full bg-green-500/80" />
                <span className="ml-2 text-muted-foreground text-[10px]">api/router.ts</span>
              </div>
              
              {/* Diff Content */}
              <div className="p-4 leading-relaxed overflow-x-auto">
                <div className="flex text-muted-foreground/60 mb-1">
                  <span className="w-6 text-right select-none mr-4">42</span>
                  <span>{'  async function handleRequest(req) {'}</span>
                </div>
                
                <div className="flex bg-red-500/10 text-red-400 py-1 -mx-4 px-4 border-l-2 border-red-500/50">
                  <span className="w-6 text-right select-none mr-4 text-red-500/50">43</span>
                  <span>{'-   const data = fetchSync(req.url);'}</span>
                </div>
                
                <div className="flex bg-green-500/10 text-green-400 py-1 -mx-4 px-4 border-l-2 border-green-500/50">
                  <span className="w-6 text-right select-none mr-4 text-green-500/50">43</span>
                  <span>{'+   const data = await fetchAsync(req.url);'}</span>
                </div>
                <div className="flex bg-green-500/10 text-green-400 py-1 -mx-4 px-4 border-l-2 border-green-500/50">
                  <span className="w-6 text-right select-none mr-4 text-green-500/50">44</span>
                  <span>{'+   if (!data) throw new Error("Not found");'}</span>
                </div>
                
                <div className="flex text-muted-foreground/60 mt-1">
                  <span className="w-6 text-right select-none mr-4">45</span>
                  <span>{'    return res.json(data);'}</span>
                </div>
                <div className="flex text-muted-foreground/60">
                  <span className="w-6 text-right select-none mr-4">46</span>
                  <span>{'  }'}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

      </div>
    </section>
  );
}
