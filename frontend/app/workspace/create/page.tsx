"use client";

import { useState, FormEvent, useRef, useEffect } from "react";
import { useRouter } from "next/navigation";
import { useCreateWorkspace } from "@/repositories/workspace.repository";
import { toast } from "sonner";
import { AxiosError } from "axios";
import { useQueryClient } from "@tanstack/react-query";
import { 
  Globe, Lock, Upload, Image as ImageIcon, Loader2, ArrowRight, ArrowLeft, Sparkles, 
  Building2, Zap, Briefcase, Code, Rocket, Star, Heart, Cpu, Database, Cloud, Book, 
  Box, Camera, Compass, Flag, Flame, Gamepad2, Ghost, Hexagon, Laptop, Leaf, 
  Lightbulb, Palette, Puzzle, Shield, Target, Terminal, Umbrella 
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

const COLORS = [
  "#3B82F6", "#EF4444", "#10B981", "#F59E0B", 
  "#8B5CF6", "#EC4899", "#06B6D4", "#6366F1"
];

const PRESET_ICONS = [
  { urn: "urn:icon:building", label: "Building", Icon: Building2 },
  { urn: "urn:icon:spark", label: "Spark", Icon: Zap },
  { urn: "urn:icon:globe", label: "Globe", Icon: Globe },
  { urn: "urn:icon:suitcase", label: "Suitcase", Icon: Briefcase },
  { urn: "urn:icon:code", label: "Code", Icon: Code },
  { urn: "urn:icon:rocket", label: "Rocket", Icon: Rocket },
  { urn: "urn:icon:star", label: "Star", Icon: Star },
  { urn: "urn:icon:heart", label: "Heart", Icon: Heart },
  { urn: "urn:icon:cpu", label: "CPU", Icon: Cpu },
  { urn: "urn:icon:database", label: "Database", Icon: Database },
  { urn: "urn:icon:cloud", label: "Cloud", Icon: Cloud },
  { urn: "urn:icon:book", label: "Book", Icon: Book },
  { urn: "urn:icon:box", label: "Box", Icon: Box },
  { urn: "urn:icon:camera", label: "Camera", Icon: Camera },
  { urn: "urn:icon:compass", label: "Compass", Icon: Compass },
  { urn: "urn:icon:flag", label: "Flag", Icon: Flag },
  { urn: "urn:icon:flame", label: "Flame", Icon: Flame },
  { urn: "urn:icon:gamepad", label: "Gamepad", Icon: Gamepad2 },
  { urn: "urn:icon:ghost", label: "Ghost", Icon: Ghost },
  { urn: "urn:icon:hexagon", label: "Hexagon", Icon: Hexagon },
  { urn: "urn:icon:laptop", label: "Laptop", Icon: Laptop },
  { urn: "urn:icon:leaf", label: "Leaf", Icon: Leaf },
  { urn: "urn:icon:lightbulb", label: "Lightbulb", Icon: Lightbulb },
  { urn: "urn:icon:palette", label: "Palette", Icon: Palette },
  { urn: "urn:icon:puzzle", label: "Puzzle", Icon: Puzzle },
  { urn: "urn:icon:shield", label: "Shield", Icon: Shield },
  { urn: "urn:icon:target", label: "Target", Icon: Target },
  { urn: "urn:icon:terminal", label: "Terminal", Icon: Terminal },
  { urn: "urn:icon:umbrella", label: "Umbrella", Icon: Umbrella }
] as const;

export default function CreateWorkspacePage() {
  const router = useRouter();
  const queryClient = useQueryClient();
  const { mutate: createWorkspace, isPending } = useCreateWorkspace();

  const [step, setStep] = useState(1);
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [access, setAccess] = useState<"private" | "public">("private");
  const [iconBgColor, setIconBgColor] = useState(COLORS[0]);
  
  const [iconFile, setIconFile] = useState<File | null>(null);
  const [iconPreview, setIconPreview] = useState<string | null>(null);
  const [presetIcon, setPresetIcon] = useState<string | null>(null);
  
  const [bannerFile, setBannerFile] = useState<File | null>(null);
  const [bannerPreview, setBannerPreview] = useState<string | null>(null);
  
  const [showIconSelector, setShowIconSelector] = useState(false);

  const iconInputRef = useRef<HTMLInputElement>(null);
  const bannerInputRef = useRef<HTMLInputElement>(null);

  const handleIconChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      if (!["image/png", "image/jpeg", "image/jpg", "image/webp"].includes(file.type)) {
        toast.error("Icon must be an image.");
        return;
      }
      setIconFile(file);
      setIconPreview(URL.createObjectURL(file));
      setPresetIcon(null);
    }
  };

  const handlePresetSelect = (urn: string) => {
    setPresetIcon(urn);
    setIconFile(null);
    if (iconPreview) {
      URL.revokeObjectURL(iconPreview);
      setIconPreview(null);
    }
  };

  const handleBannerChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      if (!["image/png", "image/jpeg", "image/jpg", "image/webp"].includes(file.type)) {
        toast.error("Banner must be an image.");
        return;
      }
      setBannerFile(file);
      setBannerPreview(URL.createObjectURL(file));
    }
  };

  const nextStep = () => {
    if (step === 1 && !name.trim()) {
      toast.error("Please provide a workspace name.");
      return;
    }
    if (step === 2 && !presetIcon && !iconFile) {
      toast.error("Please select a preset icon or upload a custom one.");
      return;
    }
    setStep(s => Math.min(s + 1, 3));
  };

  const prevStep = () => setStep(s => Math.max(s - 1, 1));

  const handleSubmit = (e?: FormEvent) => {
    if (e) e.preventDefault();
    if (step !== 3) {
      nextStep();
      return;
    }

    if (!name || (!presetIcon && !iconFile)) return;

    const formData = new FormData();
    formData.append("name", name);
    formData.append("description", description);
    formData.append("access", access);

    if (presetIcon) {
      formData.append("icon_urn", presetIcon);
      formData.append("icon_background_color", iconBgColor);
    } else if (iconFile) {
      formData.append("icon", iconFile);
    }

    if (bannerFile) {
      formData.append("banner", bannerFile);
    }

    createWorkspace(formData, {
      onSuccess: (data: any) => {
        toast.success("Workspace created");
        queryClient.invalidateQueries({ queryKey: ["fetchUserWorkspaces"] });
        router.push(`/workspace/${data.id}`);
      },
      onError: (err: any) => {
        const message =
          (err as AxiosError<{ message?: string }>)?.response?.data
            ?.message || "Failed to create workspace.";
        toast.error(message);
      },
    });
  };

  // Cleanup object URLs to avoid memory leaks
  useEffect(() => {
    return () => {
      if (iconPreview) URL.revokeObjectURL(iconPreview);
      if (bannerPreview) URL.revokeObjectURL(bannerPreview);
    };
  }, [iconPreview, bannerPreview]);

  return (
    <main className="min-h-screen w-full bg-background text-foreground overflow-hidden relative flex flex-col md:flex-row selection:bg-primary/40">
      {/* Left Column: Progress & Titles */}
      <div className="w-full md:w-[40%] flex flex-col justify-center p-8 md:p-16 relative z-20 bg-muted/30 dark:bg-muted/10 border-r border-border/50">
        <div className="w-full max-w-sm mx-auto md:mx-0">
          {/* Step Indicators */}
          <div className="flex items-center gap-3 mb-12">
            {[1, 2, 3].map((i) => (
              <div key={i} className="flex items-center gap-3">
                <div className={cn(
                  "h-1.5 rounded-full transition-all duration-500",
                  step >= i ? "w-12 bg-primary shadow-[0_0_15px_rgba(var(--primary),0.5)]" : "w-4 bg-muted-foreground/20"
                )} />
              </div>
            ))}
          </div>

          <div className="relative h-32 md:h-48">
            {/* Titles overlayed based on step */}
            <div className={cn("absolute inset-0 transition-all duration-700", step === 1 ? "opacity-100 translate-y-0" : "opacity-0 translate-y-8 pointer-events-none")}>
              <h1 className="text-4xl md:text-6xl font-bold tracking-tight text-foreground mb-4 leading-[1.1]">Name your workspace</h1>
              <p className="text-lg md:text-xl text-muted-foreground font-light leading-relaxed">This is where your team will collaborate, build, and ship.</p>
            </div>
            <div className={cn("absolute inset-0 transition-all duration-700", step === 2 ? "opacity-100 translate-y-0" : step > 2 ? "opacity-0 -translate-y-8 pointer-events-none" : "opacity-0 translate-y-8 pointer-events-none")}>
              <h1 className="text-4xl md:text-6xl font-bold tracking-tight text-foreground mb-4 leading-[1.1]">Make it yours</h1>
              <p className="text-lg md:text-xl text-muted-foreground font-light leading-relaxed">Visuals, colors, and who gets to see it.</p>
            </div>
            <div className={cn("absolute inset-0 transition-all duration-700", step === 3 ? "opacity-100 translate-y-0" : "opacity-0 translate-y-8 pointer-events-none")}>
              <h1 className="text-4xl md:text-6xl font-bold tracking-tight text-foreground mb-4 leading-[1.1]">Looks good?</h1>
              <p className="text-lg md:text-xl text-muted-foreground font-light leading-relaxed">Review everything before launching.</p>
            </div>
          </div>
        </div>

        <div className="hidden md:block absolute bottom-12 left-16">
          <Button variant="ghost" onClick={() => router.push("/workspace")} className="text-muted-foreground hover:text-foreground rounded-full px-6 -ml-4 transition-colors">
            Skip setup for now
          </Button>
        </div>
      </div>

      {/* Right Column: Main Content (Forms) */}
      <div className="flex-1 relative z-10 flex flex-col w-full h-[100dvh] bg-background">
        <form onSubmit={handleSubmit} className="flex-1 flex flex-col min-h-0 px-6 py-12 md:px-16 lg:px-24">
          
          <div className="w-full max-w-xl mx-auto flex-1 flex flex-col justify-center min-h-0 relative">
            
            {/* STEP 1: Basics */}
            <div className={cn(
              "transition-all duration-700 flex flex-col justify-center w-full",
              step === 1 ? "opacity-100 translate-y-0 relative z-10 pointer-events-auto" : "opacity-0 -translate-y-8 pointer-events-none absolute inset-0"
            )}>
              <div className="space-y-10 w-full">
                <div className="space-y-3">
                  <label className="text-sm font-medium text-muted-foreground px-1">Workspace Name</label>
                  <input 
                    type="text" 
                    placeholder="e.g. Acme Engineering" 
                    className="w-full bg-muted/10 border border-border/40 focus:border-primary/40 focus:bg-muted/20 outline-none rounded-3xl px-6 py-5 text-2xl md:text-3xl font-semibold tracking-tight text-foreground placeholder:text-muted-foreground/30 transition-all shadow-sm"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    autoFocus
                  />
                </div>

                <div className="space-y-3">
                  <label className="text-sm font-medium text-muted-foreground px-1">Description</label>
                  <textarea 
                    placeholder="Describe your workspace... (markdown is supported)" 
                    className="w-full bg-muted/10 border border-border/40 focus:border-primary/40 focus:bg-muted/20 outline-none rounded-3xl px-6 py-6 text-foreground placeholder:text-muted-foreground/30 transition-all min-h-[240px] resize-y shadow-sm font-mono text-sm leading-relaxed"
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                  />
                </div>
              </div>
            </div>

            {/* STEP 2: Visuals + Access */}
            <div className={cn(
              "transition-all duration-700 flex flex-col justify-center w-full",
              step === 2 ? "opacity-100 translate-y-0 relative z-10 pointer-events-auto" : step > 2 ? "opacity-0 -translate-y-8 pointer-events-none absolute inset-0" : "opacity-0 translate-y-8 pointer-events-none absolute inset-0"
            )}>
              <div className="space-y-10 w-full">
                
                <div className="flex flex-col sm:flex-row gap-8 items-start w-full">
                  {/* Icon */}
                  <div className="space-y-3 flex-shrink-0 relative">
                    <label className="text-sm font-medium text-muted-foreground px-1">Icon</label>
                    
                    <div className="flex gap-4">
                      {/* Icon Preview */}
                      <div 
                        className="w-32 h-32 rounded-3xl border border-border/40 flex items-center justify-center overflow-hidden shrink-0 shadow-sm transition-all"
                        style={!iconPreview ? { backgroundColor: iconBgColor, color: 'white' } : {}}
                      >
                        {iconPreview ? (
                          <img src={iconPreview} alt="Custom icon" className="w-full h-full object-cover" />
                        ) : presetIcon ? (
                          (() => {
                            const Match = PRESET_ICONS.find(p => p.urn === presetIcon)?.Icon;
                            return Match ? <Match className="w-12 h-12 text-white" /> : null;
                          })()
                        ) : (
                          <span className="text-4xl font-semibold text-white">{name ? name.charAt(0).toUpperCase() : "W"}</span>
                        )}
                      </div>

                      {/* Controls */}
                      <div className="flex flex-col gap-2 justify-center">
                        <button
                          type="button"
                          onClick={() => iconInputRef.current?.click()}
                          className="h-[60px] px-5 sm:px-6 rounded-2xl border border-border/40 hover:bg-muted/20 text-sm font-medium transition-colors flex items-center gap-2.5 shadow-sm text-foreground bg-background"
                        >
                          <Upload className="w-4 h-4 text-muted-foreground" /> Upload
                        </button>
                        <button
                          type="button"
                          onClick={() => setShowIconSelector(!showIconSelector)}
                          className={cn(
                            "h-[60px] px-5 sm:px-6 rounded-2xl border transition-all flex items-center gap-2.5 text-sm font-medium shadow-sm backdrop-blur-sm",
                            showIconSelector 
                              ? "border-border/80 bg-foreground/10 text-foreground" 
                              : "border-border/40 bg-background hover:bg-foreground/5 text-foreground"
                          )}
                        >
                          <Palette className={cn("w-4 h-4", showIconSelector ? "text-foreground" : "text-muted-foreground")} /> Select Icon
                        </button>
                      </div>
                    </div>

                    <input type="file" ref={iconInputRef} onChange={handleIconChange} accept="image/*" className="hidden" />

                    {/* Icon Selector Grid - Drops down */}
                    {showIconSelector && (
                      <div className="absolute top-full left-0 mt-3 z-30 w-full sm:w-auto bg-background/95 backdrop-blur-sm border border-border/40 p-3 rounded-3xl shadow-xl animate-in fade-in slide-in-from-top-2 duration-200">
                        <div className="grid grid-cols-6 sm:grid-cols-6 gap-2 max-h-[140px] overflow-y-auto pr-1 pb-1">
                          {PRESET_ICONS.map(({ urn, Icon, label }) => (
                            <button
                              key={urn}
                              type="button"
                              onClick={() => {
                                handlePresetSelect(urn);
                                setShowIconSelector(false); // Close on select
                              }}
                              className={cn(
                                "w-10 h-10 rounded-2xl flex items-center justify-center transition-all border",
                                presetIcon === urn
                                  ? "border-transparent text-white shadow-sm scale-110 relative z-10"
                                  : "border-border/40 bg-muted/20 text-muted-foreground hover:bg-muted/30 hover:text-foreground hover:scale-105"
                              )}
                              style={presetIcon === urn ? { backgroundColor: iconBgColor } : {}}
                              title={label}
                            >
                              <Icon className="w-5 h-5" />
                            </button>
                          ))}
                        </div>
                      </div>
                    )}
                  </div>

                  {/* Banner */}
                  <div className="space-y-3 flex-1 min-w-[200px]">
                    <label className="text-sm font-medium text-muted-foreground px-1">Cover Image</label>
                    <div 
                      onClick={() => bannerInputRef.current?.click()}
                      className={cn(
                        "relative w-full h-32 bg-muted/20 cursor-pointer hover:bg-muted/30 transition-all overflow-hidden group flex items-center justify-center rounded-3xl border border-border/40 shadow-sm",
                      )}
                    >
                      {bannerPreview ? (
                        <img src={bannerPreview} alt="Banner" className="w-full h-full object-cover transition-transform duration-700 group-hover:scale-105" />
                      ) : (
                        <span className="text-muted-foreground/60 text-sm font-medium flex items-center gap-2 group-hover:text-foreground transition-colors"><ImageIcon className="w-4 h-4" /> Upload Banner</span>
                      )}
                    </div>
                    <input type="file" ref={bannerInputRef} onChange={handleBannerChange} accept="image/*" className="hidden" />
                  </div>
                </div>

                <div className="space-y-3">
                  <label className="text-sm font-medium text-muted-foreground px-1">Accent Color</label>
                  <div className={cn("flex flex-wrap gap-3", iconFile && "opacity-40 pointer-events-none grayscale-[50%]")}>
                    {COLORS.map((c) => (
                      <button
                        key={c}
                        type="button"
                        onClick={() => setIconBgColor(c)}
                        disabled={!!iconFile}
                        className={cn(
                          "w-10 h-10 rounded-full transition-all outline-none",
                          iconBgColor === c ? "ring-2 ring-primary ring-offset-2 ring-offset-background shadow-sm" : "opacity-80 hover:opacity-100 border border-border/10"
                        )}
                        style={{ backgroundColor: c }}
                      />
                    ))}
                  </div>
                </div>

                <div className="space-y-3 pt-2">
                  <label className="text-sm font-medium text-muted-foreground px-1">Access Level</label>
                  <div className="grid grid-cols-2 gap-3">
                    <div 
                      onClick={() => setAccess("private")}
                      className={cn(
                        "group p-4 cursor-pointer rounded-3xl border transition-all duration-300 flex items-center gap-3",
                        access === "private" ? "border-primary bg-primary/5 shadow-sm" : "border-border/40 hover:bg-muted/20"
                      )}
                    >
                      <div className={cn("w-9 h-9 rounded-full flex items-center justify-center transition-colors flex-shrink-0", access === "private" ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground")}>
                        <Lock className="w-4 h-4" />
                      </div>
                      <div>
                        <h3 className="text-sm font-medium text-foreground">Private</h3>
                        <p className="text-muted-foreground text-xs">Invite only</p>
                      </div>
                    </div>

                    <div 
                      onClick={() => setAccess("public")}
                      className={cn(
                        "group p-4 cursor-pointer rounded-3xl border transition-all duration-300 flex items-center gap-3",
                        access === "public" ? "border-primary bg-primary/5 shadow-sm" : "border-border/40 hover:bg-muted/20"
                      )}
                    >
                      <div className={cn("w-9 h-9 rounded-full flex items-center justify-center transition-colors flex-shrink-0", access === "public" ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground")}>
                        <Globe className="w-4 h-4" />
                      </div>
                      <div>
                        <h3 className="text-sm font-medium text-foreground">Public</h3>
                        <p className="text-muted-foreground text-xs">Open to org</p>
                      </div>
                    </div>
                  </div>
                </div>

              </div>
            </div>

            {/* STEP 3: Review & Confirm */}
            <div className={cn(
              "transition-all duration-700 flex flex-col justify-center w-full",
              step === 3 ? "opacity-100 translate-y-0 relative z-10 pointer-events-auto" : "opacity-0 translate-y-8 pointer-events-none absolute inset-0"
            )}>
              <div className="space-y-6 w-full">
                
                <div className="flex items-center gap-5 p-5 rounded-3xl bg-muted/10 border border-border/40">
                  <div className="w-16 h-16 rounded-2xl overflow-hidden flex-shrink-0 flex items-center justify-center shadow-sm" style={presetIcon ? { backgroundColor: iconBgColor, color: "white" } : {}}>
                    {iconPreview ? (
                      <img src={iconPreview} alt="Preview" className="w-full h-full object-cover" />
                    ) : presetIcon ? (
                      (() => {
                        const match = PRESET_ICONS.find(p => p.urn === presetIcon);
                        return match ? <match.Icon className="w-7 h-7" /> : null;
                      })()
                    ) : (
                      <span className="font-semibold text-xl" style={{ color: iconBgColor }}>{name ? name.charAt(0).toUpperCase() : "W"}</span>
                    )}
                  </div>
                  <div className="flex-1 min-w-0">
                    <h4 className="text-xl font-semibold text-foreground truncate">{name || "Untitled"}</h4>
                    <p className="text-sm text-muted-foreground flex items-center gap-1.5 mt-0.5">
                      {access === 'private' ? <Lock className="w-3 h-3" /> : <Globe className="w-3 h-3" />}
                      <span className="capitalize">{access}</span>
                    </p>
                  </div>
                </div>

                {bannerPreview && (
                  <div className="rounded-3xl overflow-hidden border border-border/40">
                    <img src={bannerPreview} alt="Banner preview" className="w-full aspect-[21/9] object-cover" />
                  </div>
                )}

                <div className="space-y-4">
                  <div className="flex items-start gap-3 px-1">
                    <span className="text-sm font-medium text-muted-foreground w-24 flex-shrink-0 pt-0.5">Name</span>
                    <span className="text-sm text-foreground font-medium">{name || "—"}</span>
                  </div>

                  {description && (
                    <div className="flex items-start gap-3 px-1">
                      <span className="text-sm font-medium text-muted-foreground w-24 flex-shrink-0 pt-0.5">Description</span>
                      <span className="text-sm text-foreground/80 whitespace-pre-wrap font-mono text-xs leading-relaxed">{description}</span>
                    </div>
                  )}

                  <div className="flex items-center gap-3 px-1">
                    <span className="text-sm font-medium text-muted-foreground w-24 flex-shrink-0">Access</span>
                    <span className="text-sm text-foreground font-medium flex items-center gap-1.5">
                      {access === 'private' ? <Lock className="w-3.5 h-3.5" /> : <Globe className="w-3.5 h-3.5" />}
                      <span className="capitalize">{access}</span>
                    </span>
                  </div>

                  <div className="flex items-center gap-3 px-1">
                    <span className="text-sm font-medium text-muted-foreground w-24 flex-shrink-0">Color</span>
                    <div className="w-5 h-5 rounded-full border border-border/20" style={{ backgroundColor: iconBgColor }} />
                    <span className="text-sm text-foreground/60 font-mono">{iconBgColor}</span>
                  </div>

                  <div className="flex items-center gap-3 px-1">
                    <span className="text-sm font-medium text-muted-foreground w-24 flex-shrink-0">Icon</span>
                    <span className="text-sm text-foreground font-medium">
                      {presetIcon ? PRESET_ICONS.find(p => p.urn === presetIcon)?.label : iconFile ? "Custom upload" : "—"}
                    </span>
                  </div>
                </div>

              </div>
            </div>
          </div>

          {/* Navigation Footer */}
          <div className="w-full max-w-xl mx-auto flex justify-between items-center py-6">
            {step > 1 ? (
              <button 
                type="button" 
                onClick={prevStep}
                className="text-muted-foreground hover:text-foreground text-sm font-medium transition-all flex items-center gap-2 py-2 px-4 -ml-4 hover:bg-muted/30 rounded-full"
              >
                <ArrowLeft className="w-4 h-4" /> Back
              </button>
            ) : <div className="w-[100px]"/>}

            <button 
              type={step === 3 ? "submit" : "button"}
              onClick={step !== 3 ? (e) => { e.preventDefault(); handleSubmit(); } : undefined}
              disabled={isPending}
              className="bg-foreground text-background hover:bg-foreground/90 rounded-full px-6 py-3 text-sm font-medium shadow-md hover:shadow-lg hover:-translate-y-0.5 transition-all flex items-center gap-2"
            >
              {isPending ? (
                <><Loader2 className="w-4 h-4 animate-spin" /> Processing...</>
              ) : step === 3 ? (
                <>Create Workspace <Sparkles className="w-4 h-4" /></>
              ) : (
                <>Next <ArrowRight className="w-4 h-4" /></>
              )}
            </button>
          </div>
        </form>
      </div>
    </main>
  );
}
