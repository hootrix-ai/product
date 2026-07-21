import { getTranslations } from "next-intl/server";

import { ReferralPanel } from "@/components/credits/referral-panel";

export default async function ReferralSettingsPage() {
  const t = await getTranslations("settings");

  return (
    <div className="max-w-2xl">
      <h1 className="text-2xl font-semibold tracking-tight">{t("referralTitle")}</h1>
      <p className="mt-2 text-sm text-muted-foreground">{t("referralLead")}</p>
      <div className="mt-8">
        <ReferralPanel />
      </div>
    </div>
  );
}
