"use client";

import { ArrowLeft, Eye, EyeOff } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Link, useRouter } from "@/i18n/navigation";
import { useCallback, useEffect, useRef, useState } from "react";

import { AuthOtpInput } from "@/components/auth-otp-input";
import { apiFetch } from "@/lib/api";
import { readApiErrorMessage } from "@/lib/read-api-error";
import type { AppLocale } from "@/i18n/routing";
import { siteBtnOutline, siteBtnSubmit } from "@/lib/site-button-styles";
import { cn } from "@/lib/utils";

const fieldClass =
  "mt-1.5 w-full rounded-lg border border-black/[0.12] bg-white px-3 py-2.5 text-sm text-foreground shadow-sm outline-none ring-0 transition placeholder:text-muted-foreground/70 focus:border-indigo-400 focus:ring-2 focus:ring-indigo-400/25";

function isValidEmail(value: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim());
}

function validatePassword(pw: string): string | null {
  const p = pw.trim();
  if (p.length < 8 || p.length > 64) {
    return "length";
  }
  if (!/[a-zA-Z]/.test(p) || !/[0-9]/.test(p)) {
    return "complexity";
  }
  return null;
}

type Step = "email" | "reset";

export function ForgotPasswordResetForm() {
  const t = useTranslations("auth");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const searchParams = useSearchParams();
  const initialEmail = searchParams?.get("email")?.trim() ?? "";

  const [step, setStep] = useState<Step>(() => (initialEmail && isValidEmail(initialEmail) ? "reset" : "email"));
  const [email, setEmail] = useState(initialEmail);
  const [otp, setOtp] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [showConfirm, setShowConfirm] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [sendingCode, setSendingCode] = useState(false);
  const autoSentRef = useRef(false);

  const sendCode = useCallback(async (): Promise<boolean> => {
    if (!isValidEmail(email)) return false;
    setError(null);
    setSendingCode(true);
    try {
      const res = await apiFetch("/api/v1/auth/forgot-password/send-code", {
        locale,
        method: "POST",
        body: JSON.stringify({ email: email.trim() }),
      });
      const data = (await res.json()) as Record<string, unknown>;
      if (!res.ok) {
        setError(readApiErrorMessage(data) ?? t("errorGeneric"));
        return false;
      }
      return true;
    } catch {
      setError(t("errorGeneric"));
      return false;
    } finally {
      setSendingCode(false);
    }
  }, [email, locale, t]);

  useEffect(() => {
    if (step !== "reset" || !isValidEmail(email) || autoSentRef.current) return;
    autoSentRef.current = true;
    void sendCode();
  }, [step, email, sendCode]);

  async function onEmailSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!isValidEmail(email)) {
      setError(t("emailInvalid"));
      return;
    }
    setError(null);
    setLoading(true);
    const ok = await sendCode();
    setLoading(false);
    if (ok) {
      setOtp("");
      setStep("reset");
      router.replace(`/forgot-password?email=${encodeURIComponent(email.trim())}`);
    }
  }

  async function onResetSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);

    if (otp.length !== 6) {
      setError(t("errorGeneric"));
      return;
    }
    const pwErr = validatePassword(password);
    if (pwErr === "length") {
      setError(t("resetPasswordLength"));
      return;
    }
    if (pwErr === "complexity") {
      setError(t("resetPasswordComplexity"));
      return;
    }
    if (password !== confirmPassword) {
      setError(t("resetPasswordMismatch"));
      return;
    }

    setLoading(true);
    try {
      const res = await apiFetch("/api/v1/auth/forgot-password/confirm", {
        locale,
        method: "POST",
        body: JSON.stringify({
          email: email.trim(),
          code: otp,
          new_password: password,
          confirm_password: confirmPassword,
        }),
      });
      const raw = await res.text();
      let data: unknown = null;
      try {
        data = raw ? JSON.parse(raw) : null;
      } catch {
        data = null;
      }
      if (!res.ok) {
        setError(readApiErrorMessage(data) ?? t("errorGeneric"));
        return;
      }
      router.replace("/login?password_reset=1");
    } catch {
      setError(t("errorGeneric"));
    } finally {
      setLoading(false);
    }
  }

  if (step === "email") {
    return (
      <form className="flex flex-col gap-4" onSubmit={onEmailSubmit} noValidate>
        <p className="text-sm text-muted-foreground">{t("forgotLead")}</p>
        <div>
          <label className="text-sm font-medium text-foreground" htmlFor="fp-email">
            {t("email")}
          </label>
          <input
            id="fp-email"
            type="email"
            autoComplete="email"
            autoFocus
            placeholder={t("emailPlaceholder")}
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            className={fieldClass}
          />
        </div>
        {error ? <p className="text-sm text-red-600">{error}</p> : null}
        <button type="submit" disabled={loading || !email.trim()} className={siteBtnSubmit()}>
          {loading ? t("sendingCode") : t("forgotSubmit")}
        </button>
        <Link
          href="/login"
          className="inline-flex items-center gap-1.5 self-start text-sm font-medium text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="size-4" aria-hidden />
          {t("back")}
        </Link>
      </form>
    );
  }

  const canSubmit =
    otp.length === 6 &&
    !validatePassword(password) &&
    password === confirmPassword &&
    !loading;

  return (
    <form className="flex flex-col gap-5" onSubmit={onResetSubmit} noValidate>
      <p className="text-sm text-muted-foreground">{t("resetCodeLead", { email: email.trim() })}</p>

      <AuthOtpInput value={otp} onChange={setOtp} disabled={loading} autoFocus />

      <div>
        <label className="text-sm font-medium text-foreground" htmlFor="fp-new-pw">
          {t("newPasswordLabel")}
        </label>
        <div className="relative mt-1.5">
          <input
            id="fp-new-pw"
            type={showPassword ? "text" : "password"}
            autoComplete="new-password"
            placeholder={t("newPasswordPlaceholder")}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            className={`${fieldClass} pr-11`}
          />
          <button
            type="button"
            className="absolute right-2 top-1/2 -translate-y-1/2 rounded-md p-1.5 text-muted-foreground hover:bg-black/[0.04] hover:text-foreground"
            onClick={() => setShowPassword((v) => !v)}
            aria-label={showPassword ? t("hidePassword") : t("showPassword")}
          >
            {showPassword ? <EyeOff className="size-4" aria-hidden /> : <Eye className="size-4" aria-hidden />}
          </button>
        </div>
      </div>

      <div>
        <label className="text-sm font-medium text-foreground" htmlFor="fp-confirm-pw">
          {t("confirmPasswordLabel")}
        </label>
        <div className="relative mt-1.5">
          <input
            id="fp-confirm-pw"
            type={showConfirm ? "text" : "password"}
            autoComplete="new-password"
            placeholder={t("confirmPasswordPlaceholder")}
            value={confirmPassword}
            onChange={(e) => setConfirmPassword(e.target.value)}
            className={`${fieldClass} pr-11`}
          />
          <button
            type="button"
            className="absolute right-2 top-1/2 -translate-y-1/2 rounded-md p-1.5 text-muted-foreground hover:bg-black/[0.04] hover:text-foreground"
            onClick={() => setShowConfirm((v) => !v)}
            aria-label={showConfirm ? t("hidePassword") : t("showPassword")}
          >
            {showConfirm ? <EyeOff className="size-4" aria-hidden /> : <Eye className="size-4" aria-hidden />}
          </button>
        </div>
      </div>

      <div className="text-xs text-muted-foreground">
        <p>{t("resetPasswordRulesTitle")}</p>
        <ul className="mt-1 list-inside list-disc space-y-0.5">
          <li>{t("resetPasswordRuleLength")}</li>
          <li>{t("resetPasswordRuleComplexity")}</li>
        </ul>
      </div>

      {error ? <p className="text-sm text-red-600">{error}</p> : null}

      <button type="submit" disabled={!canSubmit} className={cn(siteBtnSubmit(), !canSubmit && "opacity-60")}>
        {loading ? "…" : t("resetSubmit")}
      </button>

      <button
        type="button"
        disabled={sendingCode}
        onClick={() => void sendCode()}
        className={siteBtnOutline()}
      >
        {sendingCode ? t("sendingCode") : t("resendCode")}
      </button>

      <Link
        href="/login"
        className="inline-flex items-center gap-1.5 self-start text-sm font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-4" aria-hidden />
        {t("back")}
      </Link>
    </form>
  );
}
