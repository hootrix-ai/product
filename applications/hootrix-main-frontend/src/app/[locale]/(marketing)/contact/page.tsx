import { getTranslations } from "next-intl/server";

import { Link } from "@/i18n/navigation";

export default async function ContactPage() {
  const t = await getTranslations("contact");

  return (
    <div className="mx-auto max-w-3xl px-4 py-16">
      <h1 className="text-3xl font-semibold tracking-tight">{t("title")}</h1>
      <p className="mt-4 text-muted-foreground leading-relaxed">{t("lead")}</p>

      <div className="mt-10 grid gap-6">
        <section className="rounded-xl border border-border bg-card p-6 shadow-sm">
          <h2 className="text-base font-semibold">{t("supportTitle")}</h2>
          <p className="mt-2 text-sm leading-relaxed text-muted-foreground">{t("supportBody")}</p>
          <a
            href={`mailto:${encodeURIComponent(t("supportEmail"))}`}
            className="mt-4 inline-flex text-sm font-medium text-foreground underline-offset-4 hover:underline"
          >
            {t("supportEmail")}
          </a>
        </section>

        <section className="rounded-xl border border-border bg-card p-6 shadow-sm">
          <h2 className="text-base font-semibold">{t("legalTitle")}</h2>
          <p className="mt-2 text-sm leading-relaxed text-muted-foreground">{t("legalBody")}</p>
          <div className="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2 text-sm font-medium">
            <Link href="/legal/terms" className="text-foreground underline-offset-4 hover:underline">
              {t("legalTermsLink")}
            </Link>
            <Link href="/legal/privacy" className="text-foreground underline-offset-4 hover:underline">
              {t("legalPrivacyLink")}
            </Link>
            <a
              href={`mailto:${encodeURIComponent(t("privacyEmail"))}`}
              className="text-foreground underline-offset-4 hover:underline"
            >
              {t("privacyEmail")}
            </a>
          </div>
        </section>
      </div>
    </div>
  );
}
