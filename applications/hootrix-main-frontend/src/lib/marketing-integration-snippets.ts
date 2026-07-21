import type { AppLocale } from "@/i18n/routing";
import type { HeroAgentId } from "@/lib/marketing-agents";
import { getMainSitePublicUrl } from "@/lib/site-url";

export type IntegrationMethodId = "clawhub" | "npm" | "sh";

export type IntegrationMethodDef = {
  id: IntegrationMethodId;
  labelKey: "devMethodClawhub" | "devMethodNpm" | "devMethodSh";
};

type AgentSnippetBundle = {
  methods: IntegrationMethodDef[];
  defaultMethod: IntegrationMethodId;
  snippets: Partial<Record<IntegrationMethodId, Record<AppLocale, string>>>;
};

/** 代码示例放在 TS 中，避免 next-intl ICU 将 `{` `}` 解析为插值。 */
const AGENT_SNIPPETS: Record<HeroAgentId, AgentSnippetBundle> = {
  openclaw: {
    methods: [
      { id: "clawhub", labelKey: "devMethodClawhub" },
      { id: "npm", labelKey: "devMethodNpm" },
      { id: "sh", labelKey: "devMethodSh" },
    ],
    defaultMethod: "clawhub",
    snippets: {
      clawhub: {
        en: `openclaw plugins install clawhub:@hootrix/openclaw-hootrix-trace
openclaw opik configure
# point apiUrl at your Collector, then restart Gateway`,
        "zh-CN": `openclaw plugins install clawhub:@hootrix/openclaw-hootrix-trace
openclaw opik configure
# 将 apiUrl 指向你的 Collector，重启 Gateway`,
      },
      npm: {
        en: `openclaw plugins install @hootrix/openclaw-hootrix-trace
openclaw opik configure
# point apiUrl at your Collector, then restart Gateway`,
        "zh-CN": `openclaw plugins install @hootrix/openclaw-hootrix-trace
openclaw opik configure
# 将 apiUrl 指向你的 Collector，重启 Gateway`,
      },
      sh: {
        en: `curl -fsSL __SITE_URL__/install-hootrix-trace.sh | bash

# or local dev stack (repo root)
./scripts/start-local-stack.sh
openclaw plugins install clawhub:@hootrix/openclaw-hootrix-trace
openclaw opik configure`,
        "zh-CN": `curl -fsSL __SITE_URL__/install-hootrix-trace.sh | bash

# 或本地开发栈（仓库根目录）
./scripts/start-local-stack.sh
openclaw plugins install clawhub:@hootrix/openclaw-hootrix-trace
openclaw opik configure`,
      },
    },
  },
  hermes: {
    methods: [
      { id: "clawhub", labelKey: "devMethodClawhub" },
      { id: "npm", labelKey: "devMethodNpm" },
      { id: "sh", labelKey: "devMethodSh" },
    ],
    defaultMethod: "clawhub",
    snippets: {
      clawhub: {
        en: `hermes plugins install hootrix-ai/hermes-hootrix-trace
hermes hootrix configure
# sign in in browser, then restart Gateway`,
        "zh-CN": `hermes plugins install hootrix-ai/hermes-hootrix-trace
hermes hootrix configure
# 浏览器完成登录后重启 Gateway`,
      },
      npm: {
        en: `hermes plugins install @hootrix/hermes-hootrix-trace
hermes hootrix configure
# sign in in browser, then restart Gateway`,
        "zh-CN": `hermes plugins install @hootrix/hermes-hootrix-trace
hermes hootrix configure
# 浏览器完成登录后重启 Gateway`,
      },
      sh: {
        en: `curl -fsSL __SITE_URL__/install-hermes-trace.sh | bash
hermes hootrix configure`,
        "zh-CN": `curl -fsSL __SITE_URL__/install-hermes-trace.sh | bash
hermes hootrix configure`,
      },
    },
  },
};

function resolveSnippet(
  bundle: AgentSnippetBundle,
  methodId: IntegrationMethodId,
  locale: AppLocale,
): string {
  const byMethod = bundle.snippets[methodId] ?? bundle.snippets[bundle.defaultMethod];
  if (!byMethod) return "";
  const raw = (byMethod[locale] ?? byMethod.en).trim();
  return raw.replaceAll("__SITE_URL__", getMainSitePublicUrl());
}

export function getAgentIntegrationMethods(agentId: HeroAgentId): IntegrationMethodDef[] {
  return AGENT_SNIPPETS[agentId].methods;
}

export function getDefaultIntegrationMethod(agentId: HeroAgentId): IntegrationMethodId {
  return AGENT_SNIPPETS[agentId].defaultMethod;
}

export function getMarketingIntegrationCode(
  agentId: HeroAgentId,
  locale: AppLocale,
  methodId?: IntegrationMethodId,
): string {
  const bundle = AGENT_SNIPPETS[agentId];
  const method = methodId ?? bundle.defaultMethod;
  return resolveSnippet(bundle, method, locale);
}
