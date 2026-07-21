import { getTranslations } from "next-intl/server";

import { AccountApiKeysPanel } from "@/components/account-api-keys-panel";

export default async function ApiKeysSettingsPage() {
  const t = await getTranslations("settings");

  return (
    <div className="max-w-5xl">
      <h1 className="text-2xl font-semibold tracking-tight text-zinc-950">{t("apiKeysTitle")}</h1>
      <p className="mt-3 whitespace-pre-line text-sm leading-relaxed text-zinc-950">{t("apiKeysLead")}</p>
      <div className="mt-8">
        <AccountApiKeysPanel />
      </div>
    </div>
  );
}
