import { 
  GitPullRequest, 
  GitMerge, 
  CheckCircle2, 
  MessageSquare, 
  Clock, 
  GitCommit, 
  MoreHorizontal,
  ChevronRight,
  ChevronDown,
  FileCode2,
  AlertCircle
} from "lucide-react"

const PULL_REQUESTS = [
  {
    id: "PR-108",
    title: "feat: implement workspace-first architecture",
    author: "sarah_dev",
    time: "2h ago",
    status: "open",
    comments: 4,
    active: true,
  },
  {
    id: "PR-107",
    title: "fix: navigation routing edge cases",
    author: "alex_coder",
    time: "5h ago",
    status: "approved",
    comments: 2,
    active: false,
  },
  {
    id: "PR-106",
    title: "chore: update dependencies & tailwind config",
    author: "bot_auto",
    time: "1d ago",
    status: "merged",
    comments: 0,
    active: false,
  }
];

const DIFF_LINES = [
  { type: "context", oldNum: 45, newNum: 45, content: "  return (" },
  { type: "context", oldNum: 46, newNum: 46, content: "    <div className=\"flex flex-col min-h-screen\">" },
  { type: "removed", oldNum: 47, newNum: null, content: "-     <Header />" },
  { type: "removed", oldNum: 48, newNum: null, content: "-     <main className=\"flex-1 p-4\">" },
  { type: "added",   oldNum: null, newNum: 47, content: "+     <WorkspaceLayout>" },
  { type: "added",   oldNum: null, newNum: 48, content: "+       <Sidebar />" },
  { type: "added",   oldNum: null, newNum: 49, content: "+       <main className=\"flex-1 relative overflow-hidden\">" },
  { type: "context", oldNum: 49, newNum: 50, content: "          {children}" },
  { type: "removed", oldNum: 50, newNum: null, content: "-     </main>" },
  { type: "removed", oldNum: 51, newNum: null, content: "-     <Footer />" },
  { type: "added",   oldNum: null, newNum: 51, content: "+       </main>" },
  { type: "added",   oldNum: null, newNum: 52, content: "+     </WorkspaceLayout>" },
  { type: "context", oldNum: 52, newNum: 53, content: "    </div>" },
  { type: "context", oldNum: 53, newNum: 54, content: "  )" },
];

export default function ReviewPage() {
  return (
    <div className="flex h-full w-full bg-background overflow-hidden selection:bg-primary/20">
      
      {/* Left Sidebar - PR List */}
      <div className="w-80 border-r border-border flex flex-col bg-muted/10 shrink-0">
        <div className="p-4 border-b border-border flex items-center justify-between">
          <h2 className="font-semibold text-sm flex items-center gap-2">
            <GitPullRequest className="w-4 h-4" />
            Active Reviews
          </h2>
          <span className="text-xs bg-muted px-2 py-0.5 rounded-full text-muted-foreground font-medium">
            12 Open
          </span>
        </div>
        
        <div className="flex-1 overflow-y-auto p-2 space-y-1">
          {PULL_REQUESTS.map((pr) => (
            <div 
              key={pr.id} 
              className={`p-3 rounded-lg border cursor-pointer transition-all duration-200 ${
                pr.active 
                  ? "bg-background border-primary/20 shadow-sm ring-1 ring-primary/10" 
                  : "bg-transparent border-transparent hover:bg-muted/50"
              }`}
            >
              <div className="flex items-start justify-between mb-1.5">
                <span className="text-xs font-mono text-muted-foreground">{pr.id}</span>
                <span className="text-[10px] text-muted-foreground flex items-center gap-1">
                  <Clock className="w-3 h-3" /> {pr.time}
                </span>
              </div>
              <h3 className={`text-sm font-medium leading-snug mb-2 ${pr.active ? "text-foreground" : "text-muted-foreground"}`}>
                {pr.title}
              </h3>
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-1.5">
                  <div className="w-5 h-5 rounded-full bg-gradient-to-tr from-primary/20 to-primary/40 flex items-center justify-center text-[9px] font-bold">
                    {pr.author.charAt(0).toUpperCase()}
                  </div>
                  <span className="text-xs text-muted-foreground truncate max-w-[80px]">
                    {pr.author}
                  </span>
                </div>
                <div className="flex items-center gap-2">
                  {pr.comments > 0 && (
                    <div className="flex items-center gap-1 text-xs text-muted-foreground">
                      <MessageSquare className="w-3 h-3" />
                      <span>{pr.comments}</span>
                    </div>
                  )}
                  {pr.status === "open" && <div className="w-2 h-2 rounded-full bg-green-500" />}
                  {pr.status === "approved" && <CheckCircle2 className="w-3.5 h-3.5 text-green-500" />}
                  {pr.status === "merged" && <GitMerge className="w-3.5 h-3.5 text-purple-500" />}
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Main Content - PR Detail & Diff */}
      <div className="flex-1 flex flex-col min-w-0 bg-background">
        
        {/* PR Header */}
        <div className="px-6 py-5 border-b border-border flex flex-col gap-4">
          <div className="flex items-start justify-between">
            <div>
              <h1 className="text-xl font-semibold tracking-tight mb-2 flex items-center gap-3">
                feat: implement workspace-first architecture
                <span className="text-sm font-mono text-muted-foreground font-normal bg-muted px-2 py-0.5 rounded-md">#108</span>
              </h1>
              <div className="flex items-center gap-3 text-sm text-muted-foreground">
                <div className="flex items-center gap-1.5 text-green-600 dark:text-green-500 bg-green-500/10 px-2 py-0.5 rounded-full font-medium text-xs border border-green-500/20">
                  <GitPullRequest className="w-3.5 h-3.5" />
                  Open
                </div>
                <span className="flex items-center gap-1.5">
                  <span className="font-medium text-foreground">sarah_dev</span> wants to merge 3 commits into
                </span>
                <span className="font-mono text-xs bg-muted px-1.5 py-0.5 rounded">main</span>
                <span>from</span>
                <span className="font-mono text-xs bg-primary/10 text-primary px-1.5 py-0.5 rounded">feature/workspace-arch</span>
              </div>
            </div>
            <div className="flex items-center gap-2">
              <button className="px-3 py-1.5 text-sm font-medium bg-muted hover:bg-muted/80 rounded-md transition-colors">
                Review Changes
              </button>
              <button className="px-3 py-1.5 text-sm font-medium bg-primary text-primary-foreground hover:bg-primary/90 rounded-md transition-colors flex items-center gap-2 shadow-sm">
                <CheckCircle2 className="w-4 h-4" />
                Approve
              </button>
              <button className="p-1.5 text-muted-foreground hover:bg-muted rounded-md transition-colors">
                <MoreHorizontal className="w-5 h-5" />
              </button>
            </div>
          </div>

          {/* Tabs */}
          <div className="flex items-center gap-6 border-b border-border -mb-5">
            <button className="pb-3 text-sm font-medium text-muted-foreground hover:text-foreground transition-colors relative">
              Conversation
              <span className="ml-2 text-xs bg-muted px-1.5 py-0.5 rounded-full">4</span>
            </button>
            <button className="pb-3 text-sm font-medium text-muted-foreground hover:text-foreground transition-colors relative">
              Commits
              <span className="ml-2 text-xs bg-muted px-1.5 py-0.5 rounded-full">3</span>
            </button>
            <button className="pb-3 text-sm font-medium text-foreground border-b-2 border-primary relative">
              Files changed
              <span className="ml-2 text-xs bg-primary/10 text-primary px-1.5 py-0.5 rounded-full">1</span>
            </button>
          </div>
        </div>

        {/* Diff Viewer */}
        <div className="flex-1 overflow-y-auto p-6 bg-muted/20">
          <div className="max-w-5xl mx-auto">
            
            {/* File Diff Card */}
            <div className="border border-border rounded-xl bg-background shadow-sm overflow-hidden">
              
              {/* File Header */}
              <div className="px-4 py-3 border-b border-border bg-muted/30 flex items-center justify-between group">
                <div className="flex items-center gap-2">
                  <button className="p-0.5 hover:bg-muted rounded text-muted-foreground">
                    <ChevronDown className="w-4 h-4" />
                  </button>
                  <FileCode2 className="w-4 h-4 text-muted-foreground" />
                  <span className="text-sm font-medium font-mono">components/layout.tsx</span>
                  <span className="text-xs text-muted-foreground ml-2 flex items-center gap-3">
                    <span className="text-green-500 font-mono">+4</span>
                    <span className="text-red-500 font-mono">-3</span>
                  </span>
                </div>
                <div className="flex items-center gap-2 opacity-0 group-hover:opacity-100 transition-opacity">
                  <button className="text-xs font-medium text-muted-foreground hover:text-foreground bg-background border px-2 py-1 rounded shadow-sm">
                    View File
                  </button>
                </div>
              </div>

              {/* Diff Content */}
              <div className="font-mono text-[13px] leading-relaxed overflow-x-auto">
                <div className="min-w-fit">
                  {DIFF_LINES.map((line, i) => (
                    <div 
                      key={i} 
                      className={`flex group hover:bg-muted/50 ${
                        line.type === "added" ? "bg-green-500/[0.08] hover:bg-green-500/[0.12]" :
                        line.type === "removed" ? "bg-red-500/[0.08] hover:bg-red-500/[0.12]" : ""
                      }`}
                    >
                      <div className="w-12 shrink-0 text-right pr-3 py-0.5 text-muted-foreground/60 select-none border-r border-border/50 group-hover:text-muted-foreground transition-colors">
                        {line.oldNum || ""}
                      </div>
                      <div className="w-12 shrink-0 text-right pr-3 py-0.5 text-muted-foreground/60 select-none border-r border-border/50 group-hover:text-muted-foreground transition-colors">
                        {line.newNum || ""}
                      </div>
                      <div className={`w-6 shrink-0 text-center py-0.5 select-none ${
                        line.type === "added" ? "text-green-500" :
                        line.type === "removed" ? "text-red-500" : "text-transparent"
                      }`}>
                        {line.type === "added" ? "+" : line.type === "removed" ? "-" : " "}
                      </div>
                      <div className={`py-0.5 pr-4 whitespace-pre ${
                        line.type === "added" ? "text-green-700 dark:text-green-400" :
                        line.type === "removed" ? "text-red-700 dark:text-red-400" : "text-foreground/80"
                      }`}>
                        {line.content.substring(1)}
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </div>

            {/* Inline Comment Example */}
            <div className="mt-6 flex gap-4 max-w-3xl">
              <div className="w-8 h-8 rounded-full bg-primary/20 flex items-center justify-center shrink-0">
                <span className="text-xs font-bold text-primary">A</span>
              </div>
              <div className="flex-1 border border-border rounded-xl bg-background shadow-sm overflow-hidden">
                <div className="px-4 py-2.5 border-b border-border bg-muted/30 flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <span className="font-medium text-sm">alex_coder</span>
                    <span className="text-xs text-muted-foreground">left a comment</span>
                  </div>
                  <span className="text-xs text-muted-foreground">1h ago</span>
                </div>
                <div className="p-4 text-sm text-foreground/90 leading-relaxed">
                  I love the move to the `WorkspaceLayout` component here. Much cleaner! 
                  Just one question: does the `Sidebar` now handle its own mobile responsive state, or should we pass a prop for that?
                </div>
                <div className="px-4 py-3 bg-muted/10 border-t border-border flex items-center gap-2">
                  <input 
                    type="text" 
                    placeholder="Reply..." 
                    className="flex-1 bg-background border border-border rounded-md px-3 py-1.5 text-sm focus:outline-none focus:ring-1 focus:ring-primary"
                  />
                  <button className="px-3 py-1.5 bg-primary text-primary-foreground text-sm font-medium rounded-md shadow-sm">
                    Reply
                  </button>
                </div>
              </div>
            </div>

          </div>
        </div>
      </div>
    </div>
  )
}