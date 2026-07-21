"use client";

import { useEffect } from "react";

import type { AppLocale } from "@/i18n/routing";

/** 根 layout 的 `lang` 仅为默认值；此处按当前 locale 同步 `<html lang>`。 */
export function DocumentLang({ locale }: { locale: AppLocale }) {
  useEffect(() => {
    document.documentElement.lang = locale;
  }, [locale]);
  return null;
}
