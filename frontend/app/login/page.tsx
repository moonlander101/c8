"use client";

import { useAuth } from "@/hooks/use-auth";
import { useLogin } from "@/repositories/auth.repository";
import { AxiosError } from "axios";
import { toast } from "sonner";
import Image from "next/image";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useState } from "react";
import { Spinner } from "@/components/ui/spinner";

export default function LoginPage() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const { setToken } = useAuth();
  const router = useRouter();
  const { mutate: login, isPending } = useLogin();

  const handleSubmit = function (e: FormEvent) {
    e.preventDefault();
    login(
      { username, password },
      {
        onSuccess: (data) => {
          setToken(data.access_token, data.user_id);
          router.push("/workspace/create");
        },
        onError: (err) => {
          const message =
            (err as AxiosError<{ message?: string }>)?.response?.data
              ?.message || "Invalid email or password.";
          toast.error(message);
        },
      },
    );
  };

  return (
    <main className="min-h-screen lg:h-screen lg:overflow-hidden w-full grid grid-cols-1 lg:grid-cols-2 bg-background selection:bg-primary/30">
      
      {/* Left Side: Rich, Immersive Brand Experience (Dark Mode Forced) */}
      <div className="relative hidden lg:flex flex-col justify-between p-12 lg:p-20 overflow-hidden bg-[#04151c] text-white">
        
        {/* Background Graphic Effects - Deep & Colorful */}
        <div className="absolute inset-0 z-0 pointer-events-none overflow-hidden">
          {/* Vibrant Gradient Orbs - Subtle Primary & Less Blue */}
          <div className="absolute -top-[20%] -left-[10%] w-[70vw] h-[70vw] max-w-[800px] max-h-[800px] rounded-full bg-primary/20 blur-[120px] mix-blend-screen" />
          <div className="absolute top-[20%] -right-[20%] w-[50vw] h-[50vw] max-w-[600px] max-h-[600px] rounded-full bg-primary-800/40 blur-[100px] mix-blend-screen" />
          <div className="absolute -bottom-[20%] left-[10%] w-[60vw] h-[60vw] max-w-[700px] max-h-[700px] rounded-full bg-primary-900/40 blur-[120px] mix-blend-screen" />

          {/* SVG Noise Texture for organic feel */}
          <div 
            className="absolute inset-0 opacity-[0.04] mix-blend-overlay" 
            style={{ backgroundImage: 'url("data:image/svg+xml,%3Csvg viewBox=%220 0 200 200%22 xmlns=%22http://www.w3.org/2000/svg%22%3E%3Cfilter id=%22noiseFilter%22%3E%3CfeTurbulence type=%22fractalNoise%22 baseFrequency=%220.65%22 numOctaves=%223%22 stitchTiles=%22stitch%22/%3E%3C/filter%3E%3Crect width=%22100%25%22 height=%22100%25%22 filter=%22url(%23noiseFilter)%22/%3E%3C/svg%3E")' }}
          ></div>

          {/* Technical Engineering Grid */}
          <svg className="absolute inset-0 w-full h-full opacity-[0.15]" viewBox="0 0 100 100" preserveAspectRatio="none">
            <defs>
              <pattern id="grid-pattern-login" width="6" height="6" patternUnits="userSpaceOnUse">
                <path d="M 6 0 L 0 0 0 6" fill="none" stroke="currentColor" strokeWidth="0.05" />
              </pattern>
            </defs>
            <rect width="100%" height="100%" fill="url(#grid-pattern-login)" />
          </svg>

          {/* Code/Tech decorative lines */}
          <div className="absolute left-12 top-0 bottom-0 w-px bg-gradient-to-b from-transparent via-white/10 to-transparent" />
          <div className="absolute left-0 right-0 top-32 h-px bg-gradient-to-r from-transparent via-white/10 to-transparent" />
        </div>

        {/* Top: Logo */}
        <div className="relative z-10 flex items-center justify-between">
          <Link
            href="/"
            aria-label="C8 home"
            className="inline-flex items-center gap-3 rounded-md hover:opacity-80 transition-opacity focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white/70 focus-visible:ring-offset-2 focus-visible:ring-offset-[#04151c]"
          >
            <Image
              src="/logo-white.png"
              alt=""
              width={52}
              height={52}
              priority
              className="size-12 object-contain drop-shadow-[0_0_18px_rgba(255,255,255,0.2)]"
            />
            <span className="text-xl font-semibold tracking-tight text-white">C8</span>
          </Link>
          
          {/* <div className="px-4 py-1.5 rounded-full border border-white/10 bg-white/5 backdrop-blur-md text-xs font-medium tracking-wide text-white/70 flex items-center gap-2">
            <Sparkles className="w-3.5 h-3.5 text-blue-400" />
            v2.0 Early Access
          </div> */}
        </div>
        
        {/* Middle: Value Prop */}
        <div className="relative z-10 mt-auto mb-auto max-w-2xl flex flex-col justify-center h-full">
          <div className="mb-12">
            <h2 className="text-5xl lg:text-[4rem] font-semibold tracking-tight text-white leading-[1.05]">
              Engineered for <br />
              <span className="text-transparent bg-clip-text bg-gradient-to-r from-white via-primary-100 to-primary">
                maximum velocity.
              </span>
            </h2>
            <p className="mt-8 text-xl text-white/60 leading-relaxed max-w-lg font-light">
              Stop context switching. Connect to your team&apos;s unified architecture to access chat, living docs, and code reviews in a single frictionless environment.
            </p>
          </div>
          
          {/* Decorative Team Avatars */}
          {/* ... (commented out) ... */}
        </div>

        {/* Bottom: Info Alert */}
        {/* <div className="relative z-10 p-5 rounded-2xl border border-white/10 bg-white/5 backdrop-blur-xl flex items-start gap-4 max-w-lg shadow-2xl">
          <div className="p-2 bg-white/10 rounded-lg flex-shrink-0">
            <ShieldAlert className="w-5 h-5 text-blue-400" />
          </div>
          <div className="text-sm text-white/70 leading-relaxed">
            <strong className="text-white font-medium block mb-1">Enterprise SSO Active</strong>
            Secure, SSO-enabled access. If your company uses Enterprise SAML, you will be redirected automatically after entering your email.
          </div>
        </div> */}
      </div>

      {/* Right Side: Form (Minimal & Sleek) */}
      <div className="flex items-center justify-center p-8 sm:p-12 lg:p-20 relative bg-muted/20 lg:overflow-y-auto">
        <div className="w-full max-w-[360px] relative z-10">
          
          {/* Mobile Logo */}
          <div className="lg:hidden flex mb-10">
            <Link
              href="/"
              aria-label="C8 home"
              className="inline-flex items-center gap-2.5 rounded-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
            >
              <Image
                src="/logo.png"
                alt=""
                width={44}
                height={44}
                priority
                className="size-10 object-contain dark:hidden"
              />
              <Image
                src="/logo-white.png"
                alt=""
                width={44}
                height={44}
                priority
                className="hidden size-10 object-contain dark:block"
              />
              <span className="text-lg font-semibold tracking-tight text-primary dark:text-foreground">
                C8
              </span>
            </Link>
          </div>

          <div className="text-left mb-8 hidden lg:block">
            <h3 className="text-2xl font-medium tracking-tight text-primary dark:text-foreground">Sign in</h3>
            
          </div>

          {/* OAuth Buttons */}
          {/* <div className="space-y-3 mb-8">
            <button className="w-full flex items-center justify-center gap-3 py-2.5 px-4 rounded-md border border-border/60 bg-transparent hover:bg-muted/40 transition-colors text-sm font-medium text-foreground">
              <Github className="w-4 h-4 opacity-70" />
              Continue with GitHub
            </button>
            <button className="w-full flex items-center justify-center gap-3 py-2.5 px-4 rounded-md border border-border/60 bg-transparent hover:bg-muted/40 transition-colors text-sm font-medium text-foreground">
              <Hexagon className="w-4 h-4 opacity-70" />
              Continue with GitLab
            </button>
          </div>

          <div className="relative flex items-center py-2 mb-8">
            <div className="flex-grow border-t border-border/40"></div>
            <span className="flex-shrink-0 mx-4 text-[10px] text-muted-foreground uppercase tracking-widest font-medium">Or</span>
            <div className="flex-grow border-t border-border/40"></div>
          </div> */}

          <form className="space-y-4" onSubmit={handleSubmit}>
            <div className="space-y-2">
              <label className="text-xs font-medium text-forground" htmlFor="username">Username</label>
              <input 
                type="text" 
                id="username"
                placeholder="username" 
                className="w-full px-3 py-2 bg-transparent border border-border/60 rounded-md text-sm focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary transition-all placeholder:text-muted-foreground/40 text-foreground"
                required
                value={username}
                onChange={(e) => setUsername(e.target.value)}
              />
            </div>

            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <label className="text-xs font-medium text-forground" htmlFor="password">Password</label>
                <Link href="#" className="text-xs text-muted-foreground/80 hover:text-foreground transition-colors">
                  Forgot password?
                </Link>
              </div>
              <input 
                type="password" 
                id="password"
                placeholder="••••••••" 
                className="w-full px-3 py-2 bg-transparent border border-border/60 rounded-md text-sm focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary transition-all placeholder:text-muted-foreground/40 text-foreground"
                required
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />
            </div>

            <button type="submit" disabled={isPending} className="w-full mt-6 flex items-center justify-center bg-primary text-primary-foreground font-medium px-4 py-2.5 rounded-md hover:bg-primary/90 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50 disabled:cursor-not-allowed">
              {isPending ? <span className="inline-flex items-center gap-2">Signing in <Spinner className="size-4"/></span> : "Sign in"}
            </button>
          </form>

          <p className="mt-8 text-center text-xs text-muted-foreground">
            Don&apos;t have an account?{" "}
            <Link href="#" className="text-foreground font-medium hover:underline underline-offset-4 transition-all">
              Sign Up
            </Link>
          </p>

        </div>
      </div>
    </main>
  );
}
