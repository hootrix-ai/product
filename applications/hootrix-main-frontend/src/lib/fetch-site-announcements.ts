import type { AppLocale } from "@/i18n/routing";

import { resolveApiUrl } from "@/lib/api-base";

export type SiteAnnouncementPublic = {
  id: number;
  tag_type: string;
  tag_text: string;
  tag_image_url: string;
  message: string;
  target_url: string;
  is_external: boolean;
};

/** 服务端拉取主站通告（无鉴权）；失败时返回空数组不打断页面。 */
export async function fetchSiteAnnouncements(locale: AppLocale): Promise<SiteAnnouncementPublic[]> {
  const url = resolveApiUrl("/api/v1/public/site-announcements");
  try {
    const res = await fetch(url, {
      headers: { "Accept-Language": locale === "zh-CN" ? "zh-CN" : "en" },
      next: { revalidate: 30 },
    });
    if (!res.ok) return [];
    const data = (await res.json()) as { announcements?: SiteAnnouncementPublic[] };
    return Array.isArray(data.announcements) ? data.announcements : [];
  } catch {
    return [];
  }
}
