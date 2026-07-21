import { NextIntlClientProvider } from "next-intl";
import { getLocale, getTranslations } from "next-intl/server";

import { AppTooltipProvider } from "@/components/app-tooltip-provider";
import { MessageProvider } from "@/components/message-provider";
import { NotFoundContent } from "@/components/not-found-content";
import { QueryProvider } from "@/components/query-provider";
import { getMergedMessagesForLocale } from "@/i18n/messages";
import { type AppLocale, routing } from "@/i18n/routing";

/**
 * 根级 404：无效 `[locale]` 段（如把路径首段误当作 locale）时由 layout 调用 notFound() 落入此处。
 * @see https://next-intl.dev/docs/environments/error-files
 */
export default async function GlobalNotFound() {
  const requested = await getLocale();
  const locale: AppLocale = routing.locales.includes(requested as AppLocale)
    ? (requested as AppLocale)
    : routing.defaultLocale;
  const messages = getMergedMessagesForLocale(locale);
  const t = await getTranslations({ locale, namespace: "notFound" });

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      <MessageProvider>
        <AppTooltipProvider>
          <QueryProvider>
            <NotFoundContent title={t("title")} description={t("description")} backHome={t("backHome")} />
          </QueryProvider>
        </AppTooltipProvider>
      </MessageProvider>
    </NextIntlClientProvider>
  );
}
