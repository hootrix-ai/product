"use client";

import { ChevronDown, Menu, X } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { Link, usePathname } from "@/i18n/navigation";
import { useCallback, useEffect, useState } from "react";
import { createPortal } from "react-dom";

import { HootrixLogoTitle } from "@/components/brand/hootrix-logo-title";
import { CreditBalanceBadge } from "@/components/credits/credit-balance-badge";
import { HeaderAuthActions } from "@/components/header-auth-actions";
import { MarketingCommunityQrPanel } from "@/components/marketing/marketing-community-qr-panel";
import { LocaleSwitcher } from "@/components/locale-switcher";
import { useClientAuthed } from "@/hooks/use-client-authed";
import { getPublicDocsUrl } from "@/lib/public-docs-url";
import { cn } from "@/lib/utils";

const homeAnchorClass = "group flex shrink-0 items-center";

const mobileLinkClass =
  "rounded-lg px-3 py-2 text-sm font-medium transition-colors duration-150 hover:bg-muted focus-visible:bg-muted focus-visible:outline-none";

const mainNavLinkClass =
  "rounded-md px-2 py-2 text-sm font-medium text-muted-foreground transition hover:text-foreground lg:px-3";

const MAIN_NAV_ITEMS = [{ href: "/" as const, labelKey: "product" as const }] as const;

export function SiteMarketingHeader() {
  const locale = useLocale();
  const docsUrl = getPublicDocsUrl(locale);
  const t = useTranslations("nav");
  const pathname = usePathname();
  const clientAuthed = useClientAuthed();
  const [scrolled, setScrolled] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);
  const [communityOpen, setCommunityOpen] = useState(false);
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  useEffect(() => {
    function onScroll() {
      setScrolled(window.scrollY > 6);
    }
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  useEffect(() => {
    if (mobileOpen) {
      const prev = document.body.style.overflow;
      document.body.style.overflow = "hidden";
      return () => {
        document.body.style.overflow = prev;
      };
    }
  }, [mobileOpen]);

  const closeAll = useCallback(() => {
    setCommunityOpen(false);
    setMobileOpen(false);
  }, []);

  useEffect(() => {
    closeAll();
  }, [pathname, closeAll]);

  const navLinkClass = mainNavLinkClass;

  const mobileNav =
    mounted
      ? createPortal(
          <>
            <div
              className={cn(
                "fixed inset-0 z-[100] bg-black/30 backdrop-blur-[2px] transition-opacity duration-300 md:hidden",
                mobileOpen ? "pointer-events-auto opacity-100" : "pointer-events-none opacity-0",
              )}
              aria-hidden={!mobileOpen}
              onClick={() => setMobileOpen(false)}
            />
            <div
              className={cn(
                "fixed inset-y-0 right-0 z-[110] flex w-full max-w-xs flex-col border-l border-border bg-background shadow-2xl transition-transform duration-300 ease-out md:hidden",
                mobileOpen ? "pointer-events-auto translate-x-0" : "pointer-events-none translate-x-full",
              )}
            >
              <div className="flex h-14 shrink-0 items-center justify-between border-b border-border px-4">
                <span className="text-sm font-semibold">{t("menuTitle")}</span>
                <button
                  type="button"
                  className="rounded-md p-2 text-muted-foreground hover:text-foreground"
                  aria-label={t("closeMenu")}
                  onClick={() => setMobileOpen(false)}
                >
                  <X className="size-5" />
                </button>
              </div>
              <nav className="flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto p-4 pb-24" aria-label="Mobile">
                {MAIN_NAV_ITEMS.map(({ href, labelKey }) => (
                  <Link key={href} href={href} className={mobileLinkClass} onClick={closeAll}>
                    {t(labelKey)}
                  </Link>
                ))}
                <a
                  href={docsUrl}
                  className={mobileLinkClass}
                  onClick={closeAll}
                  rel="noopener noreferrer"
                  target="_blank"
                >
                  {t("docs")}
                </a>
                <p className="mb-1 mt-3 text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                  {t("community")}
                </p>
                <MarketingCommunityQrPanel className="justify-center px-1 py-2" />
                <Link href="/contact" className={mobileLinkClass} onClick={closeAll}>
                  {t("contact")}
                </Link>
              </nav>
            </div>
          </>,
          document.body,
        )
      : null;

  return (
    <header
      className={cn(
        "sticky top-0 z-40 bg-background/90 backdrop-blur-md transition-shadow duration-300",
        mobileOpen && "z-[120]",
        scrolled && "border-b border-border shadow-[0_8px_30px_-18px_rgba(0,0,0,0.08)]",
      )}
    >
      <div className="mx-auto flex h-14 max-w-6xl items-center justify-between gap-3 px-4">
        <div className="flex min-w-0 flex-1 items-center gap-3">
          <Link href="/" className={homeAnchorClass} aria-label="Hootrix">
            <HootrixLogoTitle />
          </Link>
        </div>

        <nav className="hidden items-center gap-1 md:flex lg:gap-2" aria-label="Main">
          {MAIN_NAV_ITEMS.map(({ href, labelKey }) => (
            <Link key={href} href={href} className={navLinkClass}>
              {t(labelKey)}
            </Link>
          ))}

          <a href={docsUrl} className={navLinkClass} rel="noopener noreferrer" target="_blank">
            {t("docs")}
          </a>

          <div
            className="group relative"
            onMouseEnter={() => setCommunityOpen(true)}
            onMouseLeave={() => setCommunityOpen(false)}
          >
            <button
              type="button"
              className={cn("flex items-center gap-1", navLinkClass)}
              aria-expanded={communityOpen}
              onClick={() => setCommunityOpen((v) => !v)}
            >
              {t("community")}
              <ChevronDown
                className={cn(
                  "size-3.5 opacity-60 transition-transform duration-200 group-hover:rotate-180",
                  communityOpen && "rotate-180",
                )}
              />
            </button>
            <div
              className={cn(
                "absolute left-1/2 top-full z-50 -translate-x-1/2 pt-2 transition-[opacity,visibility,transform] duration-200",
                communityOpen
                  ? "pointer-events-auto visible translate-y-0 opacity-100"
                  : "pointer-events-none invisible -translate-y-1 opacity-0 group-hover:pointer-events-auto group-hover:visible group-hover:translate-y-0 group-hover:opacity-100",
              )}
            >
              <div className="rounded-xl border border-border bg-background p-5 shadow-[0_16px_48px_-12px_rgba(0,0,0,0.12)]">
                <MarketingCommunityQrPanel />
              </div>
            </div>
          </div>

          <Link href="/contact" className={navLinkClass}>
            {t("contact")}
          </Link>
        </nav>

        <div className="flex flex-1 items-center justify-end gap-2 sm:gap-3">
          {clientAuthed ? <CreditBalanceBadge /> : null}
          <HeaderAuthActions />
          {clientAuthed === false ? <LocaleSwitcher /> : null}
          <button
            type="button"
            className="inline-flex rounded-md p-2 text-foreground md:hidden"
            aria-expanded={mobileOpen}
            aria-label={mobileOpen ? t("closeMenu") : t("openMenu")}
            onClick={() => setMobileOpen((v) => !v)}
          >
            {mobileOpen ? <X className="size-5" /> : <Menu className="size-5" />}
          </button>
        </div>
      </div>

      {mobileNav}
    </header>
  );
}
