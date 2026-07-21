import { getTranslations } from "next-intl/server";

import { DeviceConnectPanel } from "@/components/device-connect-panel";

export default async function ConnectPage() {
  const t = await getTranslations("connect");

  return (
    <div className="mx-auto flex min-h-[50vh] max-w-3xl flex-col justify-center px-4 py-16">
      <p className="mb-6 text-center text-sm text-muted-foreground">{t("pageLead")}</p>
      <DeviceConnectPanel />
    </div>
  );
}
