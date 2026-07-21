import { getLocale } from "next-intl/server";
import { redirect } from "next/navigation";

/** 设计 IA：`/[locale]/settings` 总览或重定向至 profile。 */
export default async function SettingsIndexPage() {
  const locale = await getLocale();
  redirect(`/${locale}/settings/profile`);
}
