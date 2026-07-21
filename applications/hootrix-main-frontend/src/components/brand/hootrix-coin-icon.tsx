import { cn } from "@/lib/utils";

import coinImg from "@/public/hootrix-coin.png";

type Props = {
  className?: string;
  alt?: string;
};

/** Hootrix credit / points coin mark. */
export function HootrixCoinIcon({ className, alt = "" }: Props) {
  const src = typeof coinImg === "string" ? coinImg : coinImg.src;
  return (
    <img
      src={src}
      alt={alt}
      className={cn("shrink-0 object-contain", className)}
      aria-hidden={alt === "" ? true : undefined}
      decoding="async"
    />
  );
}
