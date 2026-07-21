import { cn } from "@/lib/utils";

import logoMark from "@/public/hootrix-log.png";

type Props = {
  className?: string;
};

/** Hootrix logo mark — owl mascot PNG. */
export function HootrixLogoMark({ className }: Props) {
  const src = typeof logoMark === "string" ? logoMark : logoMark.src;
  return (
    <img
      src={src}
      alt="Hootrix logo"
      className={cn("size-6 shrink-0", className)}
    />
  );
}
