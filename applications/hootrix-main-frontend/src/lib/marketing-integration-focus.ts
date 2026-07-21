import {
  CODE_ONBOARDING_SECTION_ID,
  type HeroAgentId,
  isSupportedAgentId,
} from "@/lib/marketing-agents";

export type { HeroAgentId } from "@/lib/marketing-agents";
export { CODE_ONBOARDING_SECTION_ID };

export const INTEGRATION_FOCUS_EVENT = "hootrix:focus-integration";

export function focusCodeIntegrationFromHero(agentId: HeroAgentId, supported: boolean): void {
  if (!supported || !isSupportedAgentId(agentId)) return;

  document.getElementById(CODE_ONBOARDING_SECTION_ID)?.scrollIntoView({
    behavior: "smooth",
    block: "start",
  });

  window.dispatchEvent(
    new CustomEvent<{ id: HeroAgentId }>(INTEGRATION_FOCUS_EVENT, {
      detail: { id: agentId },
    }),
  );
}

export function isIntegrationFocusEvent(event: Event): event is CustomEvent<{ id: HeroAgentId }> {
  return event.type === INTEGRATION_FOCUS_EVENT;
}
