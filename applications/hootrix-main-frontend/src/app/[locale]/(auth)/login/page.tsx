import { Suspense } from "react";

import { AuthLoginForm } from "@/components/auth-login-form";

export default function LoginPage() {
  return (
    <div className="flex min-h-dvh items-center justify-center px-4 py-12">
      <div className="w-full max-w-[440px] rounded-2xl border border-black/[0.08] bg-white p-8 shadow-[0_8px_44px_-20px_rgba(0,0,0,0.14)] sm:p-10 dark:border-white/[0.08] dark:bg-card">
        <Suspense
          fallback={
            <div className="space-y-4 animate-pulse" aria-hidden>
              <div className="mx-auto h-8 w-32 rounded bg-muted" />
              <div className="h-12 rounded-lg bg-muted" />
              <div className="h-12 rounded-lg bg-muted" />
              <div className="h-12 rounded-lg bg-muted" />
            </div>
          }
        >
          <AuthLoginForm />
        </Suspense>
      </div>
    </div>
  );
}
