import { getLocale } from "next-intl/server";
import { redirect } from "next/navigation";

import { getPublicDocsUrl } from "@/lib/public-docs-url";

/** 兼容旧书签 `/[locale]/docs`：跳转到 Mint 文档站（由 NEXT_PUBLIC_DOCS_URL 或默认 doc 子域决定）。 */
export default async function DocsRedirectPage() {
  const locale = await getLocale();
  redirect(getPublicDocsUrl(locale));
}
