import type { Metadata, Viewport } from "next";
import { Geist } from "next/font/google";

import { routing } from "@/i18n/routing";
import { getMainSitePublicUrl } from "@/lib/site-url";
import { cn } from "@/lib/utils";
import logoMark from "@/public/hootrix-log.png";

const geist = Geist({ subsets: ["latin"], variable: "--font-sans" });

const siteUrl = getMainSitePublicUrl();

const faviconUrl = typeof logoMark === "string" ? logoMark : logoMark.src;

export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
};

export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  icons: {
    icon: [{ url: faviconUrl, type: "image/png", sizes: "512x512" }],
    shortcut: [{ url: faviconUrl, type: "image/png" }],
  },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang={routing.defaultLocale} suppressHydrationWarning className={cn("font-sans", geist.variable)}>
      <body>{children}</body>
    </html>
  );
}
