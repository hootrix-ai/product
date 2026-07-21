import { Home } from "lucide-react";

import { BookDemoProvider } from "@/components/marketing/book-demo-context";
import notFoundIllustration from "@/public/404.svg";
import { SiteFooter } from "@/components/site-footer";
import { SiteHeader } from "@/components/site-header";
import { Link } from "@/i18n/navigation";
import { siteBtnSolid } from "@/lib/site-button-styles";
import { cn } from "@/lib/utils";

export type NotFoundContentProps = {
  title: string;
  description: string;
  backHome: string;
};

const notFoundIllustrationSrc =
  typeof notFoundIllustration === "string" ? notFoundIllustration : notFoundIllustration.src;

export function NotFoundContent({ title, description, backHome }: NotFoundContentProps) {
  return (
    <BookDemoProvider>
      <div className="flex min-h-dvh flex-col">
        <SiteHeader />
        <main className="flex flex-1 flex-col items-center justify-center px-4 py-12 sm:py-16">
          <div className="flex w-full max-w-xl flex-col items-center text-center">
            {/* eslint-disable-next-line @next/next/no-img-element -- SVG 在 src/public，须走 bundler 而非 /public URL */}
            <img
              src={notFoundIllustrationSrc}
              alt=""
              width={750}
              height={500}
              className="h-auto w-full max-w-md"
              decoding="async"
            />
            <h1 className="mt-8 text-2xl font-semibold tracking-tight text-foreground sm:text-3xl">{title}</h1>
            <p className="mt-3 max-w-md text-sm text-muted-foreground sm:text-base">{description}</p>
            <Link href="/" className={cn(siteBtnSolid("mt-8 gap-2"))}>
              <Home className="size-4 shrink-0" aria-hidden />
              {backHome}
            </Link>
          </div>
        </main>
        <SiteFooter />
      </div>
    </BookDemoProvider>
  );
}
