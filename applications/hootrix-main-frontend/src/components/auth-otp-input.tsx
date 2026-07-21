"use client";

import { useCallback, useEffect, useRef } from "react";

import { cn } from "@/lib/utils";

type AuthOtpInputProps = {
  value: string;
  onChange: (value: string) => void;
  disabled?: boolean;
  autoFocus?: boolean;
  className?: string;
};

const LENGTH = 6;

export function AuthOtpInput({ value, onChange, disabled, autoFocus, className }: AuthOtpInputProps) {
  const refs = useRef<Array<HTMLInputElement | null>>([]);
  const digits = value.padEnd(LENGTH, " ").slice(0, LENGTH).split("");

  const setDigitAt = useCallback(
    (index: number, char: string) => {
      const next = digits.map((d, i) => (i === index ? char : d === " " ? "" : d));
      onChange(next.join("").replace(/\s/g, "").slice(0, LENGTH));
    },
    [digits, onChange],
  );

  useEffect(() => {
    if (autoFocus) {
      refs.current[0]?.focus();
    }
  }, [autoFocus]);

  function focusAt(index: number) {
    const el = refs.current[Math.max(0, Math.min(LENGTH - 1, index))];
    el?.focus();
    el?.select();
  }

  function handleChange(index: number, raw: string) {
    const cleaned = raw.replace(/\D/g, "");
    if (!cleaned) {
      setDigitAt(index, "");
      return;
    }
    if (cleaned.length === 1) {
      setDigitAt(index, cleaned);
      if (index < LENGTH - 1) focusAt(index + 1);
      return;
    }
    const merged = (value.slice(0, index) + cleaned).replace(/\D/g, "").slice(0, LENGTH);
    onChange(merged);
    focusAt(Math.min(merged.length, LENGTH - 1));
  }

  function handleKeyDown(index: number, e: React.KeyboardEvent<HTMLInputElement>) {
    if (e.key === "Backspace") {
      if (digits[index] && digits[index] !== " ") {
        setDigitAt(index, "");
        return;
      }
      if (index > 0) {
        e.preventDefault();
        setDigitAt(index - 1, "");
        focusAt(index - 1);
      }
      return;
    }
    if (e.key === "ArrowLeft" && index > 0) {
      e.preventDefault();
      focusAt(index - 1);
      return;
    }
    if (e.key === "ArrowRight" && index < LENGTH - 1) {
      e.preventDefault();
      focusAt(index + 1);
    }
  }

  function handlePaste(e: React.ClipboardEvent) {
    e.preventDefault();
    const pasted = e.clipboardData.getData("text").replace(/\D/g, "").slice(0, LENGTH);
    if (pasted) onChange(pasted);
    focusAt(Math.min(pasted.length, LENGTH - 1));
  }

  return (
    <div className={cn("flex justify-center gap-2 sm:gap-2.5", className)} onPaste={handlePaste}>
      {Array.from({ length: LENGTH }, (_, index) => (
        <input
          key={index}
          ref={(el) => {
            refs.current[index] = el;
          }}
          type="text"
          inputMode="numeric"
          autoComplete={index === 0 ? "one-time-code" : "off"}
          maxLength={LENGTH}
          disabled={disabled}
          aria-label={`Digit ${index + 1}`}
          value={digits[index] === " " ? "" : digits[index]}
          onChange={(e) => handleChange(index, e.target.value)}
          onKeyDown={(e) => handleKeyDown(index, e)}
          onFocus={(e) => e.target.select()}
          className="size-11 rounded-lg border border-black/[0.12] bg-muted/30 text-center text-lg font-semibold tabular-nums text-foreground shadow-sm outline-none transition focus:border-indigo-400 focus:bg-white focus:ring-2 focus:ring-indigo-400/25 disabled:opacity-50 sm:size-12"
        />
      ))}
    </div>
  );
}
