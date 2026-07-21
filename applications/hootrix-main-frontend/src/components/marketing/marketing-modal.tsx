"use client";

import { useEffect, useRef } from "react";
import { createPortal } from "react-dom";

type Props = {
  open: boolean;
  onClose: () => void;
  title: string;
  children: React.ReactNode;
  labelledBy?: string;
  closeAriaLabel: string;
  backdropAriaLabel: string;
};

export function MarketingModal({ open, onClose, title, children, labelledBy, closeAriaLabel, backdropAriaLabel }: Props) {
  const panelRef = useRef<HTMLDivElement>(null);
  const headingId = labelledBy ?? "marketing-modal-heading";
  /** 避免把 `onClose` 放进 effect 依赖：父组件若传入未 memo 的函数，每次输入重渲染都会重跑 effect 并抢走输入框焦点。 */
  const onCloseRef = useRef(onClose);
  onCloseRef.current = onClose;

  useEffect(() => {
    if (!open) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") onCloseRef.current();
    };
    document.addEventListener("keydown", onKeyDown);
    const prev = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    queueMicrotask(() => {
      const root = panelRef.current;
      if (!root) return;
      const preferForm =
        root.querySelector<HTMLElement>(
          "input:not([type='hidden']):not([disabled]), textarea:not([disabled]), select:not([disabled])",
        ) ??
        root.querySelector<HTMLElement>(
          'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])',
        );
      preferForm?.focus();
    });
    return () => {
      document.removeEventListener("keydown", onKeyDown);
      document.body.style.overflow = prev;
    };
  }, [open]);

  if (!open || typeof document === "undefined") return null;

  return createPortal(
    <div className="fixed inset-0 z-[200] flex items-end justify-center p-4 pb-8 sm:items-center sm:p-6" role="presentation">
      <button
        type="button"
        className="absolute inset-0 bg-black/40 backdrop-blur-[2px] animate-backdrop-in"
        aria-label={backdropAriaLabel}
        onClick={onClose}
      />
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={headingId}
        className="relative z-[201] w-full max-w-md animate-scale-in rounded-2xl border border-black/[0.08] bg-white p-6 shadow-[0_24px_80px_-24px_rgba(0,0,0,0.25)]"
      >
        <div className="flex items-start justify-between gap-4">
          <h2 id={headingId} className="text-lg font-semibold tracking-tight text-zinc-950">
            {title}
          </h2>
          <button
            type="button"
            onClick={onClose}
            className="rounded-md p-1 text-zinc-500 transition hover:bg-black/[0.04] hover:text-zinc-900"
            aria-label={closeAriaLabel}
          >
            ×
          </button>
        </div>
        <div className="mt-4">{children}</div>
      </div>
    </div>,
    document.body,
  );
}
