import { Suspense } from "react";
import { getTranslations } from "next-intl/server";

import { ForgotPasswordResetForm } from "@/components/forgot-password-reset-form";
import { GuestAuthGate } from "@/components/guest-auth-gate";

export default async function ForgotPasswordPage() {
  const t = await getTranslations("auth");

  return (
    <GuestAuthGate>
      <div className="flex min-h-dvh items-center justify-center px-4 py-12">
        <div className="w-full max-w-[440px] rounded-2xl border border-black/[0.08] bg-white p-8 shadow-[0_8px_44px_-20px_rgba(0,0,0,0.14)] sm:p-10 dark:border-white/[0.08] dark:bg-card">
          <h1 className="text-center text-2xl font-semibold tracking-tight text-foreground">{t("resetTitle")}</h1>
          <Suspense
            fallback={
              <div className="mt-8 space-y-4 animate-pulse" aria-hidden>
                <div className="h-4 w-full rounded bg-muted" />
                <div className="h-12 rounded-lg bg-muted" />
                <div className="h-12 rounded-lg bg-muted" />
              </div>
            }
          >
            <div className="mt-8">
              <ForgotPasswordResetForm />
            </div>
          </Suspense>
        </div>
      </div>
    </GuestAuthGate>
  );
}
