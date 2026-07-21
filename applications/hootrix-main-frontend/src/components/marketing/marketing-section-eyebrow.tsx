import { cn } from "@/lib/utils";

/** 营销区块渐变卡片（定价、首页 CTA 等共用） */
export const MARKETING_GRADIENT_CARD =
  "rounded-[1.75rem] border border-[var(--brand-border)] bg-gradient-to-br from-[var(--section-muted)] via-background to-background shadow-[0_8px_40px_rgba(111,76,255,0.06)]";

/** 深色品牌渐变 CTA 卡片 */
export const MARKETING_DARK_CTA_CARD =
  "rounded-[1.75rem] border border-white/[0.08] bg-gradient-to-br from-[#1a1035] via-[#2a1860] to-[#1e2d6e] shadow-[0_20px_60px_-20px_rgba(111,76,255,0.45)]";

export function MarketingSectionEyebrow({
  children,
  className,
}: {
  children: React.ReactNode;
  className?: string;
}) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border border-[var(--brand-border)] bg-[var(--brand-muted)] px-3.5 py-1 text-sm font-medium text-[var(--brand)]",
        className,
      )}
    >
      {children}
    </span>
  );
}

export function MarketingSectionHeader({
  eyebrow,
  title,
  lead,
  centered = true,
  className,
  titleClassName,
  titleId,
}: {
  eyebrow?: React.ReactNode;
  title: React.ReactNode;
  lead?: string;
  centered?: boolean;
  className?: string;
  titleClassName?: string;
  titleId?: string;
}) {
  return (
    <div className={cn(centered ? "mx-auto max-w-3xl text-center" : "max-w-3xl", className)}>
      {eyebrow ? (
        typeof eyebrow === "string" ? (
          <MarketingSectionEyebrow>{eyebrow}</MarketingSectionEyebrow>
        ) : (
          <div className="flex justify-center">{eyebrow}</div>
        )
      ) : null}
      <h2
        id={titleId}
        className={cn(
          "text-balance text-2xl font-semibold tracking-tight text-foreground md:text-3xl lg:text-4xl",
          eyebrow && "mt-5",
          titleClassName,
        )}
      >
        {title}
      </h2>
      {lead ? (
        <p className="mt-3 text-pretty text-sm leading-relaxed text-muted-foreground md:mt-4 md:text-base">
          {lead}
        </p>
      ) : null}
    </div>
  );
}

type MarketingSectionProps = {
  id?: string;
  children: React.ReactNode;
  className?: string;
  innerClassName?: string;
  variant?: "default" | "alt" | "muted";
  bordered?: boolean;
  "aria-labelledby"?: string;
};

/** 营销页统一区块容器：栅格、间距、交替背景 */
export function MarketingSection({
  id,
  children,
  className,
  innerClassName,
  variant = "default",
  bordered = true,
  "aria-labelledby": ariaLabelledby,
}: MarketingSectionProps) {
  return (
    <section
      id={id}
      aria-labelledby={ariaLabelledby}
      className={cn(
        "scroll-mt-24 md:scroll-mt-28",
        bordered && "border-border",
        variant === "alt" && "bg-section-alt",
        variant === "muted" && "bg-section-muted",
        className,
      )}
    >
      <div className={cn("mx-auto w-full max-w-6xl px-4 py-16 md:py-24", innerClassName)}>
        {children}
      </div>
    </section>
  );
}
