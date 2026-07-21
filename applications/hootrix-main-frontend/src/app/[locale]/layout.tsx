import type { Metadata } from "next";
import { NextIntlClientProvider } from "next-intl";
import { hasLocale } from "next-intl";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { notFound } from "next/navigation";

import { AppTooltipProvider } from "@/components/app-tooltip-provider";
import { CookieConsent } from "@/components/marketing/cookie-consent";
import { DocumentLang } from "@/components/document-lang";
import { MessageProvider } from "@/components/message-provider";
import { QueryProvider } from "@/components/query-provider";
import { getMergedMessagesForLocale } from "@/i18n/messages";
import { type AppLocale, routing } from "@/i18n/routing";
import "../globals.css";

export function generateStaticParams() {
  return routing.locales.map((locale) => ({ locale }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string }>;
}): Promise<Metadata> {
  const { locale: localeParam } = await params;
  if (!hasLocale(routing.locales, localeParam)) {
    return {};
  }
  const locale = localeParam as AppLocale;
  const t = await getTranslations({ locale, namespace: "meta" });
  return {
    title: { template: "%s · Hootrix", default: t("title") },
    description: t("description"),
  };
}

export default async function LocaleLayout({
  children,
  params,
}: {
  children: React.ReactNode;
  params: Promise<{ locale: string }>;
}) {
  const { locale: localeParam } = await params;
  if (!hasLocale(routing.locales, localeParam)) {
    notFound();
  }
  const appLocale = localeParam as AppLocale;
  setRequestLocale(appLocale);
  /** 与 `src/i18n/request.ts` 同源合并，避免 `getMessages()` 与 Turbopack 缓存下偶发缺键 */
  const messages = getMergedMessagesForLocale(appLocale);

  return (
    <NextIntlClientProvider locale={appLocale} messages={messages}>
      <DocumentLang locale={appLocale} />
      <MessageProvider>
        <AppTooltipProvider>
          <QueryProvider>
            {children}
            <CookieConsent />
          </QueryProvider>
        </AppTooltipProvider>
      </MessageProvider>
    </NextIntlClientProvider>
  );
}
