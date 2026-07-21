import { getTranslations } from "next-intl/server";

import { UserInformationPanel } from "@/components/user-information-panel";

export default async function ProfileSettingsPage() {
  const t = await getTranslations("settings");

  return (
    <div className="max-w-2xl">
      <h1 className="text-2xl font-semibold tracking-tight text-foreground">{t("userInfoTitle")}</h1>
      <div className="mt-8">
        <UserInformationPanel />
      </div>
    </div>
  );
}
