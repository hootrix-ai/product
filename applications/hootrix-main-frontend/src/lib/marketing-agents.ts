import hermesIcon from "@/public/hermes-agent.png";
import openclawSvg from "@/public/openclaw.svg";

export const CODE_ONBOARDING_SECTION_ID = "code-onboarding";

/** Hermes Agent 品牌图标底 — rgb(227, 235, 255) */
export const HERMES_ICON_BG_CLASS = "bg-[rgb(227,235,255)]";

export type HeroAgentId = "openclaw" | "hermes";

export type HeroAgentNameKey = "heroAgentsOpenclaw" | "heroAgentsHermes";

export type HeroAgentDescKey = "heroAgentsOpenclawDesc" | "heroAgentsHermesDesc";

export const MARKETING_AGENTS: {
  id: HeroAgentId;
  icon: string | { src: string };
  nameKey: HeroAgentNameKey;
  descKey: HeroAgentDescKey;
  mainSiteUrl: string;
  supported: boolean;
  iconImageClass?: string;
  iconContainerClass?: string;
}[] = [
  {
    id: "openclaw",
    icon: openclawSvg,
    nameKey: "heroAgentsOpenclaw",
    descKey: "heroAgentsOpenclawDesc",
    mainSiteUrl: "https://openclaw.ai/",
    supported: true,
  },
  {
    id: "hermes",
    icon: hermesIcon,
    nameKey: "heroAgentsHermes",
    descKey: "heroAgentsHermesDesc",
    mainSiteUrl: "https://hermes-agent.nousresearch.com/",
    supported: true,
    iconImageClass: "rounded-full object-cover",
    iconContainerClass: HERMES_ICON_BG_CLASS,
  },
];

export const DEFAULT_SUPPORTED_AGENT_ID: HeroAgentId =
  MARKETING_AGENTS.find((a) => a.supported)?.id ?? "openclaw";

export function isSupportedAgentId(id: HeroAgentId): boolean {
  return MARKETING_AGENTS.some((a) => a.id === id && a.supported);
}
