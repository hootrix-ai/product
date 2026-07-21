"use client";

import type { LucideIcon } from "lucide-react";
import { CreditCard, Gift, KeyRound, UserCircle } from "lucide-react";
import { useTranslations } from "next-intl";

import { SettingsLogoutButton } from "@/components/settings-logout-button";
import { Link, usePathname } from "@/i18n/navigation";
import { cn } from "@/lib/utils";

const navItemClass =
  "flex w-full items-center gap-2.5 rounded-lg px-3 py-1.5 text-left text-sm font-medium transition-colors duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40";

const navItemActive =
  "bg-black/[0.04] text-foreground dark:bg-white/[0.06]";

const navItemIdle =
  "text-muted-foreground hover:bg-black/[0.04] hover:text-foreground dark:hover:bg-white/[0.06]";

const sections: {
  titleKey: "navSectionAccount" | "navSectionBilling";
  links: {
    href: string;
    key: "navProfile" | "navApiKeys" | "navBilling" | "navReferral";
    icon: LucideIcon;
  }[];
}[] = [
  {
    titleKey: "navSectionAccount",
    links: [
      { href: "/settings/profile", key: "navProfile", icon: UserCircle },
      { href: "/settings/api-keys", key: "navApiKeys", icon: KeyRound },
    ],
  },
  {
    titleKey: "navSectionBilling",
    links: [
      { href: "/settings/billing", key: "navBilling", icon: CreditCard },
      { href: "/settings/referral", key: "navReferral", icon: Gift },
    ],
  },
];

export function SettingsSubnav() {
  const t = useTranslations("settings");
  const pathname = usePathname();

  function isActive(href: string) {
    return pathname === href || (pathname?.startsWith(href) ?? false);
  }

  return (
    <nav
      className="flex min-h-0 flex-1 flex-col gap-6 border-b border-border pb-6 lg:min-h-[calc(100dvh-11rem)] lg:border-b-0 lg:border-r lg:pb-8 lg:pr-8"
      aria-label={t("navAria")}
    >
      <div className="flex flex-col gap-6">
        {sections.map((section) => (
          <div key={section.titleKey}>
            <p className="mb-1.5 px-3 text-sm font-medium text-foreground">
              {t(section.titleKey)}
            </p>
            <ul className="flex flex-col gap-2">
              {section.links.map(({ href, key, icon: Icon }) => {
                const active = isActive(href);
                return (
                  <li key={href}>
                    <Link
                      href={href}
                      aria-current={active ? "page" : undefined}
                      className={cn(navItemClass, active ? navItemActive : navItemIdle)}
                    >
                      <Icon
                        className={cn(
                          "size-3.5 shrink-0",
                          active ? "text-foreground" : "text-muted-foreground",
                        )}
                        strokeWidth={1.75}
                        aria-hidden
                      />
                      <span className="min-w-0 flex-1">{t(key)}</span>
                    </Link>
                  </li>
                );
              })}
            </ul>
          </div>
        ))}
      </div>
      <div className="mt-auto border-t border-border pt-6">
        <SettingsLogoutButton />
      </div>
    </nav>
  );
}
