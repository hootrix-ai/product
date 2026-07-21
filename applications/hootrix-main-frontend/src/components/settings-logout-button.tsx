"use client";

import { LogOut } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useRouter } from "@/i18n/navigation";
import { useState } from "react";

import { logoutMainSiteSession } from "@/lib/main-site-logout";
import { cn } from "@/lib/utils";
import type { AppLocale } from "@/i18n/routing";

export function SettingsLogoutButton({ className }: { className?: string }) {
  const t = useTranslations("settings");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const [busy, setBusy] = useState(false);

  async function onLogout() {
    setBusy(true);
    try {
      await logoutMainSiteSession(locale);
      router.replace("/");
    } finally {
      setBusy(false);
    }
  }

  return (
    <button
      type="button"
      disabled={busy}
      onClick={() => void onLogout()}
      className={cn(
        "flex w-full items-center gap-3 rounded-lg px-3 py-2 text-left text-sm font-medium text-muted-foreground transition-colors duration-150 hover:bg-black/[0.04] hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 disabled:opacity-50 dark:hover:bg-white/[0.06]",
        className,
      )}
    >
      <LogOut className="size-4 shrink-0" strokeWidth={1.75} aria-hidden />
      <span>{busy ? "…" : t("settingsLogout")}</span>
    </button>
  );
}
