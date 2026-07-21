import { getTranslations } from "next-intl/server";

import { NotFoundContent } from "@/components/not-found-content";

export async function NotFoundPage() {
  const t = await getTranslations("notFound");

  return <NotFoundContent title={t("title")} description={t("description")} backHome={t("backHome")} />;
}
