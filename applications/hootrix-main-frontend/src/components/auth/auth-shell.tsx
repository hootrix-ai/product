"use client";

import { useEffect, useState } from "react";

import { AuthPageCornerBrand } from "@/components/auth/auth-page-corner-brand";
import { AuthRedirectScreen } from "@/components/auth/auth-redirect-screen";
import { GuestAuthGate } from "@/components/guest-auth-gate";
import { subscribeAuthRedirectUi, type AuthRedirectUiState } from "@/lib/auth-redirect-ui";

export function AuthShell({ children }: { children: React.ReactNode }) {
  const [redirectUi, setRedirectUi] = useState<AuthRedirectUiState>({ active: false, destination: null });

  useEffect(() => subscribeAuthRedirectUi(setRedirectUi), []);

  if (redirectUi.active) {
    return <AuthRedirectScreen destination={redirectUi.destination} />;
  }

  return (
    <div className="relative min-h-dvh bg-gradient-to-b from-muted/40 to-background">
      <AuthPageCornerBrand />
      <GuestAuthGate>{children}</GuestAuthGate>
    </div>
  );
}
