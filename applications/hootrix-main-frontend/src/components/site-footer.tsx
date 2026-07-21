import { Github } from "lucide-react";
import { getLocale, getTranslations } from "next-intl/server";

import { HootrixLogoTitle } from "@/components/brand/hootrix-logo-title";
import { Link } from "@/i18n/navigation";
import { getPublicDocsUrl } from "@/lib/public-docs-url";
import { cn } from "@/lib/utils";

const FOOTER_SOCIALS = [
  {
    id: "github",
    href: "https://github.com/hootrix-ai",
    labelKey: "socialGithub" as const,
    Icon: Github,
  },
  {
    id: "twitter",
    href: "https://x.com/lucbine1",
    labelKey: "socialTwitter" as const,
    Icon: XIcon,
  },
] as const;

function XIcon({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      aria-hidden
      className={className}
      fill="currentColor"
    >
      <path d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z" />
    </svg>
  );
}

const navLinkClass =
  "text-sm font-semibold text-foreground transition-colors hover:text-[var(--brand)]";

const socialIconClass =
  "size-[1.125rem] text-muted-foreground transition-colors hover:text-foreground";

export async function SiteFooter() {
  const t = await getTranslations("footer");
  const locale = await getLocale();
  const docsUrl = getPublicDocsUrl(locale);
  const year = new Date().getFullYear();

  const navLinks = [
    { href: docsUrl, label: t("linkDocs"), external: true },
    { href: "/legal/terms" as const, label: t("terms") },
    { href: "/legal/privacy" as const, label: t("privacy") },
    { href: "/contact" as const, label: t("linkContact") },
  ];

  return (
    <footer className="border-t border-border bg-background">
      <div className="mx-auto max-w-6xl px-4 py-6 md:py-7">
        <div className="flex flex-col gap-6 xl:flex-row xl:items-center xl:justify-between xl:gap-10">
          <div className="flex min-w-0 flex-col gap-2 sm:flex-row sm:items-center sm:gap-3 xl:max-w-[min(100%,28rem)] xl:shrink-0">
            <Link href="/" className="group shrink-0" aria-label="Hootrix">
              <HootrixLogoTitle />
            </Link>
            <p className="text-sm leading-snug text-muted-foreground">{t("tagline")}</p>
          </div>

          <div className="flex flex-col gap-5 md:flex-row md:flex-wrap md:items-center md:gap-x-8 md:gap-y-3 xl:flex-nowrap xl:justify-end">
            <nav
              className="flex flex-wrap items-center gap-x-5 gap-y-2 sm:gap-x-6"
              aria-label={t("navAria")}
            >
              {navLinks.map((item) =>
                item.external ? (
                  <a
                    key={item.label}
                    href={item.href}
                    className={navLinkClass}
                    rel="noopener noreferrer"
                    target="_blank"
                  >
                    {item.label}
                  </a>
                ) : (
                  <Link key={item.label} href={item.href} className={navLinkClass}>
                    {item.label}
                  </Link>
                ),
              )}
            </nav>

            <div className="flex flex-wrap items-center gap-4 sm:gap-5 xl:shrink-0">
              <div className="flex items-center gap-3.5">
                {FOOTER_SOCIALS.map(({ id, href, labelKey, Icon }) => (
                  <a
                    key={id}
                    href={href}
                    className={cn(
                      "inline-flex rounded-md p-0.5 transition-opacity hover:opacity-80",
                      "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand)] focus-visible:ring-offset-2 focus-visible:ring-offset-background",
                    )}
                    target="_blank"
                    rel="noopener noreferrer"
                    aria-label={t(labelKey)}
                  >
                    <Icon className={socialIconClass} strokeWidth={2} aria-hidden />
                  </a>
                ))}
              </div>

              <p className="text-sm text-muted-foreground">
                © {year} Hootrix. {t("rights")}
              </p>
            </div>
          </div>
        </div>
      </div>
    </footer>
  );
}
