import { Suspense } from "react";
import { getTranslations } from "next-intl/server";
import { redirect } from "next/navigation";

import { GuestAuthGate } from "@/components/guest-auth-gate";
import { ResetPasswordForm } from "@/components/reset-password-form";
import { Link } from "@/i18n/navigation";

type Props = {
  searchParams: Promise<{ token?: string }>;
};

export default async function ResetPasswordPage({ searchParams }: Props) {
  const t = await getTranslations("auth");
  const sp = await searchParams;
  const token = sp.token?.trim();

  if (!token) {
    redirect("/forgot-password");
  }

  return (
    <GuestAuthGate>
      <div className="flex min-h-dvh items-center justify-center px-4 py-12">
        <div className="w-full max-w-[440px] rounded-2xl border border-black/[0.08] bg-white p-8 shadow-[0_8px_44px_-20px_rgba(0,0,0,0.14)] sm:p-10 dark:border-white/[0.08] dark:bg-card">
          <h1 className="text-center text-2xl font-semibold tracking-tight text-foreground">{t("resetTitle")}</h1>
          <p className="mt-2 text-center text-sm text-muted-foreground">{t("resetLead")}</p>
          <Suspense fallback={<p className="mt-8 text-sm text-muted-foreground">…</p>}>
            <div className="mt-8">
              <ResetPasswordForm />
            </div>
          </Suspense>
          <p className="mt-8 text-center text-sm text-muted-foreground">
            <Link href="/login" className="font-medium text-indigo-600 hover:text-indigo-500">
              {t("backToLogin")}
            </Link>
          </p>
        </div>
      </div>
    </GuestAuthGate>
  );
}
