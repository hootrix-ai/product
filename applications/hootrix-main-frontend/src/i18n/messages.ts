import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

import type { AbstractIntlMessages } from "next-intl";

import enBundled from "../../messages/en.json";
import zhCNBundled from "../../messages/zh-CN.json";
import legalEnBundled from "../../messages/legal-en.json";
import legalZhCNBundled from "../../messages/legal-zh-CN.json";
import { deepMergeMessages } from "./merge-messages";
import type { AppLocale } from "./routing";

const messagesDir = join(dirname(fileURLToPath(import.meta.url)), "../../messages");

/** 开发模式下从磁盘读取，避免 Turbopack 缓存 JSON import 导致新增文案缺键。 */
function loadJson<T extends Record<string, unknown>>(name: string, bundled: T): T {
  if (process.env.NODE_ENV !== "development") {
    return bundled;
  }
  try {
    return JSON.parse(readFileSync(join(messagesDir, name), "utf8")) as T;
  } catch {
    return bundled;
  }
}

function buildEnMessages(): AbstractIntlMessages {
  return deepMergeMessages(
    loadJson("en.json", enBundled as Record<string, unknown>),
    loadJson("legal-en.json", legalEnBundled as Record<string, unknown>),
  ) as AbstractIntlMessages;
}

/** 与 `getRequestConfig` 一致：英文为基底，zh-CN 覆盖合并。 */
export function getMergedMessagesForLocale(locale: AppLocale): AbstractIntlMessages {
  const enMessages = buildEnMessages();
  if (locale === "zh-CN") {
    return deepMergeMessages(
      enMessages as Record<string, unknown>,
      deepMergeMessages(
        loadJson("zh-CN.json", zhCNBundled as Record<string, unknown>),
        loadJson("legal-zh-CN.json", legalZhCNBundled as Record<string, unknown>),
      ),
    ) as AbstractIntlMessages;
  }
  return enMessages;
}
