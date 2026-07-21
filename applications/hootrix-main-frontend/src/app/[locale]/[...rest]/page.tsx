import { notFound } from "next/navigation";

/** 捕获 `[locale]` 下所有未定义路由，触发 `[locale]/not-found`（next-intl 要求）。 */
export default function CatchAllPage() {
  notFound();
}
