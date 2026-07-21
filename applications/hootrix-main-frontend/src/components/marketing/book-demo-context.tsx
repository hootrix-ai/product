"use client";

import { useTranslations } from "next-intl";
import { createContext, useCallback, useContext, useMemo, useState } from "react";

import { MarketingModal } from "@/components/marketing/marketing-modal";
import { Link } from "@/i18n/navigation";
import { siteBtnOutline, siteBtnSolid } from "@/lib/site-button-styles";

type BookDemoContextValue = {
  openBookDemo: () => void;
  externalDemoUrl: string | null;
};

const BookDemoContext = createContext<BookDemoContextValue | null>(null);

export function useBookDemo(): BookDemoContextValue {
  const ctx = useContext(BookDemoContext);
  if (!ctx) {
    throw new Error("useBookDemo must be used within BookDemoProvider");
  }
  return ctx;
}

function BookDemoModalContent({ onClose }: { onClose: () => void }) {
  const t = useTranslations("bookDemo");
  const salesEmail = process.env.NEXT_PUBLIC_SALES_EMAIL?.trim();

  return (
    <>
      <p className="text-sm leading-relaxed text-muted-foreground">{t("lead")}</p>
      <ul className="mt-4 list-inside list-disc space-y-1.5 text-sm text-muted-foreground">
        <li>{t("bullet1")}</li>
        <li>{t("bullet2")}</li>
        <li>{t("bullet3")}</li>
      </ul>
      <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:justify-end">
        {salesEmail ? (
          <a
            href={`mailto:${encodeURIComponent(salesEmail)}?subject=${encodeURIComponent(t("mailSubject"))}`}
            className={siteBtnSolid("min-h-[44px] flex-1 px-4 py-2 font-medium")}
          >
            {t("ctaMail")}
          </a>
        ) : null}
        <Link
          href="/pricing"
          onClick={onClose}
          className={siteBtnOutline("min-h-[44px] flex-1 px-4 py-2 font-medium")}
        >
          {t("ctaPricing")}
        </Link>
      </div>
    </>
  );
}

export function BookDemoProvider({ children }: { children: React.ReactNode }) {
  const t = useTranslations("bookDemo");
  const [open, setOpen] = useState(false);
  const external = useMemo(() => process.env.NEXT_PUBLIC_BOOK_DEMO_URL?.trim() ?? "", []);

  const openBookDemo = useCallback(() => {
    if (external) {
      window.open(external, "_blank", "noopener,noreferrer");
      return;
    }
    setOpen(true);
  }, [external]);

  const value = useMemo<BookDemoContextValue>(
    () => ({
      openBookDemo,
      externalDemoUrl: external || null,
    }),
    [external, openBookDemo],
  );

  return (
    <BookDemoContext.Provider value={value}>
      {children}
      <MarketingModal
        open={open}
        onClose={() => setOpen(false)}
        title={t("title")}
        labelledBy="book-demo-title"
        closeAriaLabel={t("close")}
        backdropAriaLabel={t("backdropDismiss")}
      >
        <BookDemoModalContent onClose={() => setOpen(false)} />
      </MarketingModal>
    </BookDemoContext.Provider>
  );
}
