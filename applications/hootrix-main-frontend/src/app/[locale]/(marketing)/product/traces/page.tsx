import { getTranslations } from "next-intl/server";

export default async function ProductTracesPage() {
  const t = await getTranslations("product");

  return (
    <div className="mx-auto max-w-3xl px-4 py-16">
      <h1 className="text-2xl font-semibold tracking-tight">{t("tracesTitle")}</h1>
      <p className="mt-4 text-muted-foreground">{t("tracesLead")}</p>
    </div>
  );
}
