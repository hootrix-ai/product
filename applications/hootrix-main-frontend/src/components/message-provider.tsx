"use client";

import { Check, X } from "lucide-react";
import { useTranslations } from "next-intl";
import { createContext, useCallback, useContext, useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";

type Toast = { id: number; text: string; kind?: "success" | "error" };

export type MessageApi = {
  success: (text: string) => void;
  error: (text: string) => void;
};

const MessageContext = createContext<MessageApi | null>(null);

export function useMessage(): MessageApi {
  const ctx = useContext(MessageContext);
  if (!ctx) {
    throw new Error("useMessage must be used within MessageProvider");
  }
  return ctx;
}

export function MessageProvider({ children }: { children: React.ReactNode }) {
  const t = useTranslations("common");
  const [toasts, setToasts] = useState<Toast[]>([]);
  const [mounted, setMounted] = useState(false);
  const idRef = useRef(0);
  const timers = useRef<Map<number, ReturnType<typeof setTimeout>>>(new Map());

  useEffect(() => {
    setMounted(true);
  }, []);

  const dismiss = useCallback((id: number) => {
    const tid = timers.current.get(id);
    if (tid) clearTimeout(tid);
    timers.current.delete(id);
    setToasts((prev) => prev.filter((x) => x.id !== id));
  }, []);

  const success = useCallback(
    (text: string) => {
      const id = ++idRef.current;
      setToasts((prev) => [...prev, { id, text, kind: "success" as const }]);
      const tid = setTimeout(() => dismiss(id), 4000);
      timers.current.set(id, tid);
    },
    [dismiss],
  );

  const error = useCallback(
    (text: string) => {
      const id = ++idRef.current;
      setToasts((prev) => [...prev, { id, text, kind: "error" as const }]);
      const tid = setTimeout(() => dismiss(id), 5000);
      timers.current.set(id, tid);
    },
    [dismiss],
  );

  useEffect(
    () => () => {
      timers.current.forEach((tid) => clearTimeout(tid));
    },
    [],
  );

  return (
    <MessageContext.Provider value={{ success, error }}>
      {children}
      {mounted
        ? createPortal(
            <div
              className="pointer-events-none fixed left-1/2 top-4 z-[320] flex w-max max-w-[min(100vw-1.5rem,20rem)] -translate-x-1/2 flex-col items-center gap-2 sm:top-6"
              aria-live="polite"
            >
              {toasts.map((toast) => (
                <div
                  key={toast.id}
                  className={`pointer-events-auto flex w-full max-w-[min(100vw-1.5rem,20rem)] items-center gap-2.5 rounded-full border py-2 pl-2.5 pr-1.5 shadow-[0_8px_30px_rgba(0,0,0,0.12)] ${
                    toast.kind === "error"
                      ? "border-red-200/80 bg-white"
                      : "border-zinc-200/80 bg-white"
                  }`}
                  role="status"
                >
                  <span
                    className={`flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-white shadow-inner ${
                      toast.kind === "error" ? "bg-red-500" : "bg-emerald-500"
                    }`}
                  >
                    {toast.kind === "error" ? (
                      <X className="h-3.5 w-3.5 stroke-[2.5]" aria-hidden />
                    ) : (
                      <Check className="h-3.5 w-3.5 stroke-[2.5]" aria-hidden />
                    )}
                  </span>
                  <p className="min-w-0 flex-1 text-sm font-medium text-zinc-900">{toast.text}</p>
                  <button
                    type="button"
                    onClick={() => dismiss(toast.id)}
                    className="shrink-0 rounded-full p-1.5 text-zinc-400 transition hover:bg-zinc-100 hover:text-zinc-700"
                    aria-label={t("messageDismissAria")}
                  >
                    <X className="h-4 w-4" strokeWidth={2} />
                  </button>
                </div>
              ))}
            </div>,
            document.body,
          )
        : null}
    </MessageContext.Provider>
  );
}
