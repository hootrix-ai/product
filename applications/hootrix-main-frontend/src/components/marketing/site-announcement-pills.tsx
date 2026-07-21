"use client";

import { useTranslations } from "next-intl";

import { Link } from "@/i18n/navigation";
import type { SiteAnnouncementPublic } from "@/lib/fetch-site-announcements";
import { cn } from "@/lib/utils";

const bannerClass =
  "block w-full bg-gradient-to-r from-[var(--brand-gradient-end)] via-[var(--brand-gradient-mid)] to-[var(--brand-gradient-start)] px-4 py-1.5 text-center text-xs font-semibold text-white transition-opacity hover:opacity-95 sm:py-2 sm:text-sm";

const bannerLinkClass = cn(bannerClass, "group");

const messageClass = "group-hover:underline group-hover:underline-offset-2";

function scrollToHash(hash: string) {
  const id = hash.startsWith("#") ? hash.slice(1) : hash;
  if (!id) return;
  const el = document.getElementById(id);
  if (el) {
    el.scrollIntoView({ behavior: "smooth", block: "start" });
    return;
  }
  window.location.hash = `#${id}`;
}

function AnnouncementBanner({ item }: { item: SiteAnnouncementPublic }) {
  const t = useTranslations("announcement");
  const target = item.target_url?.trim() ?? "";
  const hasLink = target.length > 0;
  const message = (
    <span className={cn("inline-block max-w-full truncate align-middle", hasLink && messageClass)}>
      {item.message}
    </span>
  );

  if (!hasLink) {
    return (
      <div className={bannerClass} role="status">
        {message}
      </div>
    );
  }

  if (item.is_external) {
    return (
      <a
        href={target}
        target="_blank"
        rel="noopener noreferrer"
        className={bannerLinkClass}
        aria-label={t("navigateAria")}
      >
        {message}
      </a>
    );
  }

  if (target.startsWith("#")) {
    return (
      <a
        href={target}
        className={bannerLinkClass}
        aria-label={t("navigateAria")}
        onClick={(e) => {
          e.preventDefault();
          scrollToHash(target);
        }}
      >
        {message}
      </a>
    );
  }

  return (
    <Link href={target} className={bannerLinkClass} aria-label={t("navigateAria")}>
      {message}
    </Link>
  );
}

type Props = {
  items: SiteAnnouncementPublic[];
  className?: string;
};

/** 全宽顶部通告条，置于站点导航之上。 */
export function SiteAnnouncementBanner({ items, className }: Props) {
  const item = items[0];
  if (!item) return null;
  return (
    <div className={cn("w-full", className)}>
      <AnnouncementBanner item={item} />
    </div>
  );
}

/** @deprecated 使用 `SiteAnnouncementBanner` */
export const SiteAnnouncementPills = SiteAnnouncementBanner;
