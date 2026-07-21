import { getTranslations } from "next-intl/server";

import { BillingCreditsPanel } from "@/components/credits/billing-credits-panel";

export default async function BillingSettingsPage() {
  const t = await getTranslations("settings");

  return (
    <div className="max-w-4xl">
      <h1 className="text-2xl font-semibold tracking-tight text-foreground">{t("billingTitle")}</h1>
      <p className="mt-2 text-sm text-muted-foreground">{t("billingLead")}</p>
      <div className="mt-8">
        <BillingCreditsPanel />
      </div>
    </div>
  );
}
