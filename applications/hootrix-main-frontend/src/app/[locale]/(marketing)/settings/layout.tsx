import { SettingsAuthGate } from "@/components/settings-auth-gate";
import { SettingsSubnav } from "@/components/settings-subnav";

export default function SettingsLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="mx-auto max-w-6xl px-4 py-10">
      <SettingsAuthGate>
        <div className="flex flex-col gap-8 lg:flex-row lg:items-start lg:gap-10">
          <aside className="flex min-h-0 flex-col lg:sticky lg:top-24 lg:w-56 lg:shrink-0 lg:self-start">
            <SettingsSubnav />
          </aside>
          <div className="min-w-0 flex-1">{children}</div>
        </div>
      </SettingsAuthGate>
    </div>
  );
}
