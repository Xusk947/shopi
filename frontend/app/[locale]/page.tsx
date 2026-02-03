"use client"

import { useTranslations } from 'next-intl';
import Image from "next/image";
import { useEffect } from "react";
import { useRouter, useParams } from "next/navigation";
import { authClient } from "@/lib/auth-client";
import { AuthForm } from "@/components/auth-form";
import { Loader2 } from "lucide-react";

export default function Home() {
  const t = useTranslations('HomePage');
  const { data: session, isPending } = authClient.useSession();
  const router = useRouter();
  const params = useParams();
  const locale = params.locale as string;

  useEffect(() => {
    if (!isPending && session) {
      router.push(`/${locale}/dashboard`);
    }
  }, [session, isPending, router, locale]);

  if (isPending || session) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-zinc-50 dark:bg-black">
        <Loader2 className="h-8 w-8 animate-spin text-zinc-400" />
      </div>
    );
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-zinc-50 font-sans dark:bg-black p-4">
      <div className="w-full max-w-[400px] space-y-8 animate-in fade-in duration-1000 slide-in-from-bottom-4">
        <div className="flex flex-col items-center gap-6 text-center">
          <Image
            className="dark:invert"
            src="/next.svg"
            alt="Next.js logo"
            width={120}
            height={24}
            priority
          />
          <div className="space-y-2">
            <h1 className="text-3xl font-bold tracking-tight text-black dark:text-zinc-50">
              {t('title')}
            </h1>
            <p className="text-zinc-600 dark:text-zinc-400">
              {t('description')}
            </p>
          </div>
        </div>

        <div className="bg-white dark:bg-zinc-900 p-8 rounded-2xl shadow-xl shadow-zinc-200/50 dark:shadow-none border border-zinc-200 dark:border-zinc-800">
          <AuthForm locale={locale} />
        </div>

        <p className="text-center text-xs text-zinc-500">
          By continuing, you agree to our Terms of Service and Privacy Policy.
        </p>
      </div>
    </div>
  );
}
