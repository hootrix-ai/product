"use client";

import type { LucideIcon } from "lucide-react";
import {
  Check,
  ChevronDown,
  ChevronRight,
  Copy,
  CreditCard,
  KeyRound,
  LayoutDashboard,
  LogOut,
  UserCircle,
} from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useCallback, useEffect, useMemo, useRef, useState, useTransition } from "react";
import { Link, usePathname, useRouter } from "@/i18n/navigation";

import { useClientAuthed } from "@/hooks/use-client-authed";
import { apiFetch } from "@/lib/api";
import { APP_VERSION } from "@/lib/app-version";
import { getAccessToken } from "@/lib/auth-session";
import { logoutMainSiteSession } from "@/lib/main-site-logout";
import { persistLocaleCookie } from "@/lib/locale-cookie";
import { cn } from "@/lib/utils";
import type { AppLocale } from "@/i18n/routing";
import { routing } from "@/i18n/routing";
import { getTraceAppUrlForLocale } from "@/lib/trace-app-url";

type MeUser = {
  email: string;
  display_name: string;
};

type MePayload = { user: MeUser };

const localeNames: Record<AppLocale, { name: string; flag: string }> = {
  en: { name: "English", flag: "🇺🇸" },
  "zh-CN": { name: "简体中文", flag: "🇨🇳" },
};

function initialsFrom(displayName: string, email: string): string {
  const d = displayName.trim();
  const localPart = email.split("@")[0] ?? "";
  const base = d || localPart || "?";
  const asciiLike = /^[\u0020-\u007e]+$/.test(base);
  const parts = base.split(/\s+/).filter(Boolean);
  if (asciiLike && parts.length >= 2) {
    const a = parts[0]?.[0];
    const b = parts[1]?.[0];
    if (a && b) return `${a}${b}`.toUpperCase();
  }
  const slice =
    asciiLike ? base.slice(0, Math.min(base.length, 2)).toUpperCase() : base.slice(0, 2).trimEnd() || "?";
  return slice;
}

const menuPanelClass =
  "rounded-xl border border-black/[0.08] bg-background shadow-[0_16px_48px_-12px_rgba(0,0,0,0.18)] dark:border-white/[0.08]";

const menuItemClass =
  "flex w-full items-center gap-3 rounded-lg px-3 py-2 text-left text-sm font-medium text-foreground transition-colors duration-150 hover:bg-black/[0.04] focus-visible:bg-black/[0.04] focus-visible:outline-none dark:hover:bg-white/[0.06] dark:focus-visible:bg-white/[0.06]";

const flyoutTriggerActive =
  "bg-sky-100/90 dark:bg-sky-950/40 hover:bg-sky-100/90 dark:hover:bg-sky-950/40";
const flyoutTriggerIdle =
  "hover:bg-sky-50/80 dark:hover:bg-white/[0.06]";

function MenuRowLink({
  href,
  icon: Icon,
  children,
  onNavigate,
  target,
  rel,
}: {
  href: string;
  icon: LucideIcon;
  children: React.ReactNode;
  onNavigate?: () => void;
  target?: React.HTMLAttributeAnchorTarget;
  rel?: string;
}) {
  const inner = (
    <>
      <Icon className="size-4 shrink-0 text-muted-foreground" strokeWidth={1.75} aria-hidden />
      <span className="min-w-0 flex-1">{children}</span>
    </>
  );
  const className = cn(menuItemClass);
  if (/^https?:\/\//i.test(href)) {
    const safeRel = target === "_blank" ? (rel ?? "noopener noreferrer") : rel;
    return (
      <a href={href} onClick={onNavigate} className={className} rel={safeRel} target={target}>
        {inner}
      </a>
    );
  }
  return (
    <Link href={href} onClick={onNavigate} className={className} rel={rel} target={target}>
      {inner}
    </Link>
  );
}

export function HeaderAuthActions() {
  const tNav = useTranslations("nav");
  const tSettings = useTranslations("settings");
  const locale = useLocale() as AppLocale;
  const pathname = usePathname();
  const router = useRouter();
  const [pendingLocale, startLocaleTransition] = useTransition();
  const authed = useClientAuthed();
  const traceAppUrl = useMemo(() => getTraceAppUrlForLocale(locale), [locale]);
  const [menuOpen, setMenuOpen] = useState(false);
  const [languageFlyoutOpen, setLanguageFlyoutOpen] = useState(false);
  const [me, setMe] = useState<MePayload | null>(null);
  const [meError, setMeError] = useState(false);
  const [meLoading, setMeLoading] = useState(false);
  const [versionCopied, setVersionCopied] = useState(false);
  const wrapRef = useRef<HTMLDivElement>(null);
  const closeFlyoutTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const clearFlyoutCloseTimer = useCallback(() => {
    if (closeFlyoutTimerRef.current) {
      clearTimeout(closeFlyoutTimerRef.current);
      closeFlyoutTimerRef.current = null;
    }
  }, []);

  const scheduleLanguageFlyoutClose = useCallback(() => {
    clearFlyoutCloseTimer();
    closeFlyoutTimerRef.current = setTimeout(() => setLanguageFlyoutOpen(false), 140);
  }, [clearFlyoutCloseTimer]);

  const openLanguageFlyout = useCallback(() => {
    clearFlyoutCloseTimer();
    setLanguageFlyoutOpen(true);
  }, [clearFlyoutCloseTimer]);

  useEffect(() => () => clearFlyoutCloseTimer(), [clearFlyoutCloseTimer]);

  useEffect(() => {
    if (!menuOpen) setLanguageFlyoutOpen(false);
  }, [menuOpen]);

  async function logout() {
    await logoutMainSiteSession(locale);
    router.replace("/");
  }

  const closeMenu = useCallback(() => setMenuOpen(false), []);

  function switchLocale(next: AppLocale) {
    if (next === locale || pendingLocale) return;
    persistLocaleCookie(next);
    startLocaleTransition(() => {
      router.replace(pathname, { locale: next });
    });
  }

  async function copyVersion() {
    try {
      await navigator.clipboard.writeText(APP_VERSION);
      setVersionCopied(true);
      window.setTimeout(() => setVersionCopied(false), 1600);
    } catch {
      /* ignore */
    }
  }

  useEffect(() => {
    if (authed !== true) {
      setMe(null);
      setMeError(false);
      setMeLoading(false);
      return;
    }

    const token = getAccessToken();
    if (!token) {
      setMe(null);
      setMeError(false);
      setMeLoading(false);
      return;
    }

    const ac = new AbortController();
    let disposed = false;
    setMeLoading(true);
    setMeError(false);

    void (async () => {
      try {
        const res = await apiFetch("/api/v1/users/me", { locale, accessToken: token, signal: ac.signal });
        const data = (await res.json()) as Record<string, unknown>;
        if (disposed || ac.signal.aborted) return;
        if (!res.ok) {
          setMe(null);
          setMeError(true);
          return;
        }
        setMe(data as MePayload);
        setMeError(false);
      } catch (e) {
        if ((e as Error).name === "AbortError") return;
        if (disposed) return;
        setMe(null);
        setMeError(true);
      } finally {
        if (!disposed && !ac.signal.aborted) setMeLoading(false);
      }
    })();

    return () => {
      disposed = true;
      ac.abort();
    };
  }, [authed, locale]);

  useEffect(() => {
    if (!menuOpen) return;
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === "Escape") setMenuOpen(false);
    }
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [menuOpen]);

  useEffect(() => {
    if (!menuOpen) return;
    function onPointerDown(e: MouseEvent) {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) {
        setMenuOpen(false);
      }
    }
    document.addEventListener("mousedown", onPointerDown);
    return () => document.removeEventListener("mousedown", onPointerDown);
  }, [menuOpen]);

  if (authed === null) {
    return (
      <div className="flex h-8 items-center" aria-busy="true">
        <span className="inline-block h-8 w-[4.75rem] animate-pulse rounded-lg bg-muted/45" />
      </div>
    );
  }

  if (authed === false) {
    return (
      <div className="flex items-center gap-2 sm:gap-3">
        <Link href="/login" className="hidden text-sm text-muted-foreground hover:text-foreground md:inline">
          {tNav("login")}
        </Link>
      </div>
    );
  }

  const displayNameShown = me?.user.display_name?.trim() ?? "";
  const emailShown = me?.user.email?.trim() ?? "";
  const titleLine =
    displayNameShown ||
    emailShown.split("@")[0] ||
    (!meLoading && !meError ? tNav("userMenuFallbackName") : "");
  const initials = initialsFrom(me?.user.display_name ?? "", me?.user.email ?? "");
  const profilePending = !me && !meError;

  const avatarClass =
    "grid shrink-0 place-items-center rounded-full bg-gradient-to-br from-violet-500 to-indigo-600 text-white shadow-sm";

  return (
    <div ref={wrapRef} className="relative">
      <button
        type="button"
        className="flex items-center gap-1.5 rounded-lg py-1 pl-1 pr-1.5 text-muted-foreground transition hover:bg-black/[0.04] hover:text-foreground dark:hover:bg-white/[0.06]"
        aria-expanded={menuOpen}
        aria-haspopup="true"
        aria-label={tNav("userMenuAria")}
        onClick={() => setMenuOpen((v) => !v)}
      >
        <span className={cn(avatarClass, "size-8 text-xs font-semibold")}>
          {meLoading || profilePending ? (
            <span className="size-3 animate-pulse rounded-sm bg-white/40" aria-hidden />
          ) : (
            initials
          )}
        </span>
        <ChevronDown
          className={cn("size-3.5 shrink-0 opacity-60 transition-transform duration-200", menuOpen && "rotate-180")}
          aria-hidden
        />
      </button>

      <div
        role="menu"
        aria-hidden={!menuOpen}
        className={cn(
          "absolute right-0 top-full z-[60] mt-2 min-w-[min(100vw-2rem,17.5rem)] overflow-visible py-2 transition-[opacity,visibility,transform] duration-200",
          menuPanelClass,
          menuOpen
            ? "pointer-events-auto visible translate-y-0 opacity-100"
            : "pointer-events-none invisible -translate-y-1 opacity-0",
        )}
      >
        <div className="px-2 pb-1">
          <div className="flex gap-3 rounded-lg px-2 py-2.5">
            <div className={cn(avatarClass, "size-11 text-sm font-semibold")}>
              {meLoading && !me ? (
                <span className="size-4 animate-pulse rounded-md bg-white/35" aria-hidden />
              ) : (
                initials
              )}
            </div>
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-semibold leading-tight text-foreground">
                {meLoading && !titleLine ? (
                  <span className="inline-block h-[1.125rem] w-[7.5rem] animate-pulse rounded bg-muted/60" aria-hidden />
                ) : meError ? (
                  tNav("userMenuProfileError")
                ) : (
                  titleLine || tNav("userMenuFallbackName")
                )}
              </p>
              <p className="mt-0.5 truncate text-xs text-muted-foreground">
                {meLoading && !emailShown ? (
                  <span className="inline-block mt-1 h-3 w-[10rem] max-w-full animate-pulse rounded bg-muted/50" aria-hidden />
                ) : (
                  emailShown || (meError ? "" : tNav("userMenuNoEmail"))
                )}
              </p>
            </div>
          </div>
        </div>

        <div className="mx-2 h-px bg-black/[0.06] dark:bg-white/[0.08]" />

        <div role="presentation" className="px-2 py-1">
          <MenuRowLink href={traceAppUrl} icon={LayoutDashboard} onNavigate={closeMenu}>
            {tNav("userMenuConsole")}
          </MenuRowLink>
          <MenuRowLink href="/settings/profile" icon={UserCircle} onNavigate={closeMenu}>
            {tSettings("navProfile")}
          </MenuRowLink>
          <MenuRowLink href="/settings/api-keys" icon={KeyRound} onNavigate={closeMenu}>
            {tSettings("navApiKeys")}
          </MenuRowLink>
          <MenuRowLink href="/settings/billing" icon={CreditCard} onNavigate={closeMenu}>
            {tSettings("navBilling")}
          </MenuRowLink>
        </div>

        <div className="mx-2 h-px bg-black/[0.06] dark:bg-white/[0.08]" />

        <div role="presentation" className="relative px-2 py-1">
          <div
            className="relative"
            onMouseEnter={openLanguageFlyout}
            onMouseLeave={scheduleLanguageFlyoutClose}
          >
            <div
              role="menuitem"
              className={cn(
                "flex w-full cursor-default items-center gap-3 rounded-lg px-3 py-2 text-left text-sm font-medium text-foreground transition-colors duration-150",
                languageFlyoutOpen ? flyoutTriggerActive : flyoutTriggerIdle,
              )}
            >
              <span className="text-base leading-none" aria-hidden>
                {localeNames[locale].flag}
              </span>
              <span className="min-w-0 flex-1">{tNav("userMenuLanguage")}</span>
              <ChevronRight className="size-4 shrink-0 text-muted-foreground opacity-70" aria-hidden />
            </div>
            {languageFlyoutOpen ? (
              <div
                className="absolute right-full top-0 z-[70] mr-0.5 flex min-h-full flex-col justify-start pr-1.5"
                onMouseEnter={openLanguageFlyout}
                onMouseLeave={scheduleLanguageFlyoutClose}
              >
                <div className={cn("min-w-[11.5rem] py-1.5", menuPanelClass)} role="menu">
                  {routing.locales.map((l) => {
                    const info = localeNames[l];
                    const selected = l === locale;
                    return (
                      <button
                        key={l}
                        type="button"
                        disabled={pendingLocale}
                        className={cn(
                          "flex w-full items-center gap-2 rounded-lg px-3 py-2 text-left text-sm font-medium text-foreground transition-colors duration-150 hover:bg-black/[0.04] focus-visible:bg-black/[0.04] focus-visible:outline-none disabled:opacity-50 dark:hover:bg-white/[0.06]",
                          selected && "bg-sky-50/90 dark:bg-sky-950/30",
                        )}
                        onClick={() => switchLocale(l)}
                      >
                        <span className="flex w-4 shrink-0 justify-center" aria-hidden>
                          {selected ? <Check className="size-4 text-foreground" strokeWidth={2} /> : null}
                        </span>
                        <span className="text-base leading-none" aria-hidden>
                          {info.flag}
                        </span>
                        <span className="min-w-0 flex-1">{info.name}</span>
                      </button>
                    );
                  })}
                </div>
              </div>
            ) : null}
          </div>
        </div>

        <div className="mx-2 h-px bg-black/[0.06] dark:bg-white/[0.08]" />

        <div className="px-2 pb-0.5 pt-0.5">
          <button
            type="button"
            role="menuitem"
            onClick={() => {
              closeMenu();
              void logout();
            }}
            className={cn(menuItemClass)}
          >
            <LogOut className="size-4 shrink-0 text-muted-foreground" strokeWidth={1.75} aria-hidden />
            <span>{tNav("logout")}</span>
          </button>
        </div>

        <div className="mx-2 h-px bg-black/[0.06] dark:bg-white/[0.08]" />

        <div className="flex items-center justify-between gap-2 px-4 pb-1 pt-1.5 text-[11px] text-muted-foreground">
          <span>{tNav("userMenuVersion", { version: APP_VERSION })}</span>
          <button
            type="button"
            className="rounded-md p-1 text-muted-foreground transition hover:bg-black/[0.06] hover:text-foreground dark:hover:bg-white/[0.08]"
            aria-label={tNav("userMenuCopyVersionAria")}
            title={versionCopied ? tNav("userMenuVersionCopied") : tNav("userMenuCopyVersionAria")}
            onClick={() => void copyVersion()}
          >
            {versionCopied ? <Check className="size-3.5" aria-hidden /> : <Copy className="size-3.5" aria-hidden />}
          </button>
        </div>
      </div>
    </div>
  );
}
