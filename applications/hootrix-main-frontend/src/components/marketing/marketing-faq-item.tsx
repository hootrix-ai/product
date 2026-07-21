import { ChevronDown } from "lucide-react";

export function MarketingFaqItem({ q, a }: { q: string; a: string }) {
  return (
    <details className="group rounded-2xl border border-border bg-card px-4 py-3.5 shadow-sm transition-[border-color,box-shadow] duration-200 open:border-[var(--brand-border)] open:bg-background open:shadow-[0_4px_24px_rgba(111,76,255,0.06)] md:px-5 md:py-4">
      <summary className="cursor-pointer list-none font-semibold text-foreground outline-none [&::-webkit-details-marker]:hidden">
        <span className="flex items-center justify-between gap-3">
          <span className="text-left text-sm md:text-[0.9375rem]">{q}</span>
          <ChevronDown
            className="size-4 shrink-0 text-muted-foreground transition-transform duration-200 group-open:rotate-180 group-open:text-[var(--brand)]"
            strokeWidth={2.25}
            aria-hidden
          />
        </span>
      </summary>
      <p className="mt-3 text-sm leading-relaxed text-muted-foreground">{a}</p>
    </details>
  );
}
