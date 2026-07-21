"use client";

import { OnboardingHeroIllustration } from "@/components/marketing/onboarding-hero-illustration";

export function MarketingHeroRightColumn() {
  return (
    <div className="relative flex h-full flex-col">
      <div className="relative mx-auto flex w-full max-w-xl flex-1 items-center lg:max-w-none">
        <OnboardingHeroIllustration />
      </div>
    </div>
  );
}
