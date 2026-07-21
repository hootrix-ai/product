import { Nunito } from "next/font/google";

import { HootrixLogoMark } from "@/components/brand/hootrix-logo-mark";
import { cn } from "@/lib/utils";

const hootrixBrand = Nunito({
  subsets: ["latin"],
  weight: ["800"],
  display: "swap",
});

type Props = {
  className?: string;
};

/** Hootrix 横版品牌：无文案 Logo + 圆润黑色字标。 */
export function HootrixLogoTitle({ className }: Props) {
  return (
    <span className={cn("inline-flex items-center gap-1.5", className)}>
      <HootrixLogoMark className="size-8 shrink-0 sm:size-8" />
      <span
        className={cn(
          hootrixBrand.className,
          "text-[1.2rem] leading-none text-foreground transition-colors duration-200 group-hover:text-[var(--brand)] dark:text-neutral-50 dark:group-hover:text-white sm:text-[1.35rem]",
        )}
      >
        Hootrix
      </span>
    </span>
  );
}
