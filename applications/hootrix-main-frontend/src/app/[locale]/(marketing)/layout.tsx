import { getLocale } from "next-intl/server";

import { BookDemoProvider } from "@/components/marketing/book-demo-context";
import { SiteAnnouncementBanner } from "@/components/marketing/site-announcement-pills";
import { SiteFooter } from "@/components/site-footer";
import { SiteHeader } from "@/components/site-header";
import { fetchSiteAnnouncements } from "@/lib/fetch-site-announcements";

export default async function MarketingShellLayout({ children }: { children: React.ReactNode }) {
  const announcements = await fetchSiteAnnouncements(await getLocale());

  return (
    <BookDemoProvider>
      <div className="flex min-h-dvh min-w-0 flex-col overflow-x-clip">
        <SiteAnnouncementBanner items={announcements} />
        <SiteHeader />
        <main className="flex-1">{children}</main>
        <SiteFooter />
      </div>
    </BookDemoProvider>
  );
}
