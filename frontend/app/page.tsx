"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/hooks/use-auth";
import LandingPage from "@/components/landing/landing-page";
import { Spinner } from "@/components/ui/spinner";

export default function Home() {
  const router = useRouter();
  const { isAuthenticated } = useAuth();
  const [isLoading, setIsLoading] = useState<boolean>(false);

  useEffect(() => {
    if (isAuthenticated) {
      router.push("/workspace");
      setIsLoading(false)
    } else {
      setIsLoading(true)
    }
  }, [isAuthenticated, router]);

  if (isAuthenticated) {
    return <Spinner/>;
  }

  return (
    isLoading ? <LandingPage/> : <Spinner/>
  );
}
