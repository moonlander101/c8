"use client";

import { Hero } from "@/components/landing/hero";
import Overview from "@/components/landing/overview";
import Image from "next/image";
import Link from "next/link";

export default function LandingPage() {
  return (
    <div>
      <nav className="fixed top-0 left-0 right-0 z-50 backdrop-blur-md bg-background/50 border-b border-white/5">
        <div className="max-w-7xl mx-auto px-6">
          <div className="flex items-center justify-between h-16">
            <Link
              href="/"
              aria-label="C8 home"
              className="inline-flex items-center gap-2.5 rounded-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
            >
              <Image
                src="/logo.png"
                alt=""
                width={40}
                height={40}
                priority
                className="size-9 object-contain dark:hidden"
              />
              <Image
                src="/logo-white.png"
                alt=""
                width={40}
                height={40}
                priority
                className="hidden size-9 object-contain dark:block"
              />
              <span className="text-xl font-bold tracking-tight text-primary dark:text-foreground">
                C8
              </span>
            </Link>
          </div>
        </div>
      </nav>

      <Hero />
      <div className="w-full bg-accent/20">
        <Overview />
      </div>
    </div>
  );
}
