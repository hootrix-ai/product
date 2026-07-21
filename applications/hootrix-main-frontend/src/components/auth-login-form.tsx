"use client";

import { ArrowLeft, ArrowRight, Eye, EyeOff, Lock } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Link, usePathname, useRouter } from "@/i18n/navigation";
import { useEffect, useState } from "react";

import { AuthOtpInput } from "@/components/auth-otp-input";
import { LoginOAuthStack } from "@/components/login-oauth-stack";
import { apiFetch } from "@/lib/api";
import { authApiErrorMessage, parseApiJson } from "@/lib/auth-api-error";
import { finishLoginAfterAuth, prepareAuthPageSession } from "@/lib/auth-redirect";
import { clearLastUsedOAuthProvider } from "@/lib/last-oauth-provider";
import { exchangeOAuthCompletionCode } from "@/lib/oauth-complete-flow";
import { readOAuthCompleteCode } from "@/lib/oauth-login-params";
import type { AppLocale } from "@/i18n/routing";
import { siteBtnOutline, siteBtnSubmit } from "@/lib/site-button-styles";
import { cn } from "@/lib/utils";

type LoginStep = "email" | "password" | "otp";

function oauthErrorMessage(t: (key: string) => string, code: string): string {
  const c = code.trim().toLowerCase();
  switch (c) {
    case "unknown_provider":
      return t("oauthError_unknown_provider");
    case "access_denied":
      return t("oauthError_access_denied");
    case "oauth_disabled":
      return t("oauthError_oauth_disabled");
    case "invalid_callback":
      return t("oauthError_invalid_callback");
    case "state_invalid":
      return t("oauthError_state_invalid");
    case "github_exchange_failed":
      return t("oauthError_github_exchange_failed");
    case "oauth_exchange_failed":
      return t("oauthError_exchange_failed");
    case "google_network_unreachable":
      return t("oauthError_google_network_unreachable");
    case "google_email_unverified":
      return t("oauthError_google_email_unverified");
    case "google_invalid_grant":
      return t("oauthError_google_invalid_grant");
    case "google_invalid_client":
      return t("oauthError_google_invalid_client");
    case "internal":
      return t("oauthError_internal");
    case "invalid_parameter":
      return t("oauthError_invalid_parameter");
    case "email_already_registered":
      return t("oauthError_email_already_registered");
    case "invalid_token":
      return t("oauthError_invalid_token");
    default:
      return t("oauthError_generic");
  }
}

function isValidEmail(value: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim());
}

const fieldClass =
  "mt-1.5 w-full rounded-lg border border-black/[0.12] bg-white px-3 py-2.5 text-sm text-foreground shadow-sm outline-none ring-0 transition placeholder:text-muted-foreground/70 focus:border-indigo-400 focus:ring-2 focus:ring-indigo-400/25";

const fieldErrorClass =
  "mt-1.5 w-full rounded-lg border border-red-500 bg-white px-3 py-2.5 text-sm text-foreground shadow-sm outline-none ring-0 transition placeholder:text-muted-foreground/70 focus:border-red-500 focus:ring-2 focus:ring-red-500/20";

export function AuthLoginForm() {
  const t = useTranslations("auth");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const emailVerifiedBanner = searchParams?.get("email_verified") === "1";
  const passwordResetBanner = searchParams?.get("password_reset") === "1";
  const fromRegister = searchParams?.get("from") === "register";

  const initialEmail = searchParams?.get("email")?.trim() ?? "";
  const initialStep: LoginStep =
    initialEmail && isValidEmail(initialEmail) && searchParams?.get("step") === "password"
      ? "password"
      : "email";

  useEffect(() => {
    prepareAuthPageSession(searchParams?.get("return_to"));
  }, [searchParams]);

  const [oauthBanner] = useState<string | null>(() => {
    const raw = searchParams?.get("oauth_error");
    return raw && raw.trim() ? raw.trim() : null;
  });

  const [step, setStep] = useState<LoginStep>(initialStep);
  const [email, setEmail] = useState(initialEmail);
  const [password, setPassword] = useState("");
  const [otp, setOtp] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [emailTouched, setEmailTouched] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [checkingEmail, setCheckingEmail] = useState(false);
  const [loading, setLoading] = useState(false);
  const [sendingCode, setSendingCode] = useState(false);
  const [oauthCompleting, setOauthCompleting] = useState(false);

  const emailInvalid = emailTouched && email.trim() !== "" && !isValidEmail(email);

  useEffect(() => {
    const sl = searchParams?.get("set_locale");
    if (!sl) return;
    const p = new URLSearchParams(searchParams.toString());
    p.delete("set_locale");
    const q = p.toString();
    router.replace(q ? `${pathname}?${q}` : pathname);
  }, [searchParams, router, pathname]);

  useEffect(() => {
    if (!oauthBanner) return;
    router.replace("/login");
  }, [oauthBanner, router]);

  useEffect(() => {
    const code = readOAuthCompleteCode();
    if (!code) return;
    setOauthCompleting(true);
    setError(null);
    void exchangeOAuthCompletionCode(code, locale)
      .then((result) => {
        if (result.ok) {
          finishLoginAfterAuth(
            { accessToken: result.accessToken, refreshToken: result.refreshToken },
            router,
          );
          return;
        }
        setError(oauthErrorMessage(t, result.errorCode) || result.message || t("oauthCompleteFailed"));
        router.replace("/login");
      })
      .finally(() => {
        setOauthCompleting(false);
      });
  }, [locale, router, t]);

  async function onContinueEmail(e: React.FormEvent) {
    e.preventDefault();
    setEmailTouched(true);
    setError(null);
    if (!isValidEmail(email)) return;

    setCheckingEmail(true);
    try {
      const res = await apiFetch("/api/v1/auth/login/check-email", {
        locale,
        method: "POST",
        body: JSON.stringify({ email: email.trim() }),
      });
      const data = (await res.json()) as Record<string, unknown>;
      if (!res.ok) {
        setError(authApiErrorMessage(data, t("errorGeneric"), t));
        return;
      }
      setStep("password");
    } catch {
      setError(t("errorGeneric"));
    } finally {
      setCheckingEmail(false);
    }
  }

  async function onPasswordLogin(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      const res = await apiFetch("/api/v1/auth/login", {
        locale,
        method: "POST",
        body: JSON.stringify({ email: email.trim(), password }),
      });
      const data = (await res.json()) as Record<string, unknown>;
      if (!res.ok) {
        setError(authApiErrorMessage(data, t("errorGeneric"), t));
        return;
      }
      clearLastUsedOAuthProvider();
      finishLoginAfterAuth(
        {
          accessToken: data.access_token as string,
          refreshToken: data.refresh_token as string,
        },
        router,
        { urlReturnTo: searchParams?.get("return_to") },
      );
    } catch {
      setError(t("errorGeneric"));
    } finally {
      setLoading(false);
    }
  }

  async function sendLoginCode(): Promise<boolean> {
    setError(null);
    setSendingCode(true);
    try {
      const res = await apiFetch("/api/v1/auth/login/send-code", {
        locale,
        method: "POST",
        body: JSON.stringify({ email: email.trim() }),
      });
      const data = (await res.json()) as Record<string, unknown>;
      if (!res.ok) {
        setError(authApiErrorMessage(data, t("errorGeneric"), t));
        return false;
      }
      return true;
    } catch {
      setError(t("errorGeneric"));
      return false;
    } finally {
      setSendingCode(false);
    }
  }

  async function onSwitchToOtp() {
    const ok = await sendLoginCode();
    if (ok) {
      setOtp("");
      setStep("otp");
    }
  }

  async function onResendCode() {
    await sendLoginCode();
  }

  async function onVerifyOtp(e: React.FormEvent) {
    e.preventDefault();
    if (otp.length !== 6) return;
    setError(null);
    setLoading(true);
    try {
      const res = await apiFetch("/api/v1/auth/login/verify-code", {
        locale,
        method: "POST",
        body: JSON.stringify({ email: email.trim(), code: otp }),
      });
      const data = (await res.json()) as Record<string, unknown>;
      if (!res.ok) {
        setError(authApiErrorMessage(data, t("errorGeneric"), t));
        return;
      }
      clearLastUsedOAuthProvider();
      finishLoginAfterAuth(
        {
          accessToken: data.access_token as string,
          refreshToken: data.refresh_token as string,
        },
        router,
        { urlReturnTo: searchParams?.get("return_to") },
      );
    } catch {
      setError(t("errorGeneric"));
    } finally {
      setLoading(false);
    }
  }

  function goBackToEmail() {
    setStep("email");
    setPassword("");
    setOtp("");
    setError(null);
  }

  function goBackToPassword() {
    setStep("password");
    setOtp("");
    setError(null);
  }

  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-center text-2xl font-semibold tracking-tight text-foreground">
        {step === "otp" ? t("otpTitle") : t("loginTitle")}
      </h1>

      {oauthBanner ? (
        <p className="rounded-lg border border-amber-500/35 bg-amber-500/[0.12] px-3 py-2.5 text-sm text-amber-950">
          {oauthErrorMessage(t, oauthBanner)}
        </p>
      ) : null}
      {oauthCompleting ? (
        <p className="text-center text-sm text-muted-foreground">{t("oauthCompleting")}</p>
      ) : null}
      {emailVerifiedBanner ? (
        <p className="rounded-lg border border-emerald-500/35 bg-emerald-500/[0.12] px-3 py-2.5 text-sm text-emerald-950">
          {t("emailVerifiedBanner")}
        </p>
      ) : null}
      {passwordResetBanner ? (
        <p className="rounded-lg border border-emerald-500/35 bg-emerald-500/[0.12] px-3 py-2.5 text-sm text-emerald-950">
          {t("passwordResetBanner")}
        </p>
      ) : null}
      {fromRegister && step === "password" ? (
        <p className="rounded-lg border border-indigo-500/30 bg-indigo-500/[0.08] px-3 py-2.5 text-sm text-indigo-950">
          {t("loginExistingEmailBanner")}
        </p>
      ) : null}

      {step === "email" ? (
        <>
          <form className="flex flex-col gap-4" onSubmit={onContinueEmail} noValidate>
            <div>
              <label className="text-sm font-medium text-foreground" htmlFor="email">
                {t("email")}
              </label>
              <input
                id="email"
                name="email"
                type="email"
                autoComplete="email"
                autoFocus
                placeholder={t("emailPlaceholder")}
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                onBlur={() => setEmailTouched(true)}
                className={emailInvalid ? fieldErrorClass : fieldClass}
              />
              {emailInvalid ? (
                <p className="mt-1.5 text-sm text-red-600">{t("emailInvalid")}</p>
              ) : null}
            </div>
            {error ? <p className="text-sm text-red-600">{error}</p> : null}
            <button
              type="submit"
              disabled={checkingEmail || !email.trim()}
              className={cn(siteBtnSubmit("gap-2"), checkingEmail && "opacity-80")}
            >
              {checkingEmail ? t("checkingEmail") : t("continue")}
              {!checkingEmail ? <ArrowRight className="size-4 shrink-0 opacity-80" aria-hidden /> : null}
            </button>
          </form>

          <div className="relative py-1">
            <div className="absolute inset-0 flex items-center" aria-hidden>
              <div className="w-full border-t border-black/[0.08]" />
            </div>
            <div className="relative flex justify-center text-xs">
              <span className="bg-white px-3 font-medium text-muted-foreground dark:bg-card">{t("oauthLoginLead")}</span>
            </div>
          </div>

          <LoginOAuthStack />
        </>
      ) : null}

      {step === "password" ? (
        <form className="flex flex-col gap-4" onSubmit={onPasswordLogin}>
          <p className="text-sm text-muted-foreground">
            {t("passwordForEmail", { email: email.trim() })}
          </p>
          <div>
            <div className="flex items-center justify-between gap-2">
              <label className="text-sm font-medium text-foreground" htmlFor="password">
                {t("password")}
              </label>
              <Link
                href={
                  email.trim()
                    ? `/forgot-password?email=${encodeURIComponent(email.trim())}`
                    : "/forgot-password"
                }
                className="shrink-0 text-sm font-medium text-indigo-600 hover:text-indigo-500"
              >
                {t("forgotLink")}
              </Link>
            </div>
            <div className="relative mt-1.5">
              <input
                id="password"
                name="password"
                type={showPassword ? "text" : "password"}
                autoComplete="current-password"
                autoFocus
                required
                placeholder={t("passwordPlaceholderLogin")}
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
          {error ? <p className="text-sm text-red-600">{error}</p> : null}
          <button type="submit" disabled={loading || !password} className={siteBtnSubmit("gap-2")}>
            <Lock className="size-4 shrink-0 opacity-80" aria-hidden />
            {loading ? "…" : t("submitLogin")}
          </button>
          <button
            type="button"
            disabled={sendingCode}
            onClick={() => void onSwitchToOtp()}
            className={siteBtnOutline()}
          >
            {sendingCode ? t("sendingCode") : t("loginWithEmailCode")}
          </button>
          <button
            type="button"
            onClick={goBackToEmail}
            className="inline-flex items-center gap-1.5 self-start text-sm font-medium text-muted-foreground hover:text-foreground"
          >
            <ArrowLeft className="size-4" aria-hidden />
            {t("back")}
          </button>
        </form>
      ) : null}

      {step === "otp" ? (
        <form className="flex flex-col gap-5" onSubmit={onVerifyOtp}>
          <p className="text-center text-sm text-muted-foreground">
            {t("otpLead", { email: email.trim() })}
          </p>
          <AuthOtpInput value={otp} onChange={setOtp} disabled={loading} autoFocus />
          {error ? <p className="text-center text-sm text-red-600">{error}</p> : null}
          <button
            type="submit"
            disabled={loading || otp.length !== 6}
            className={siteBtnSubmit()}
          >
            {loading ? "…" : t("verifyCode")}
          </button>
          <button
            type="button"
            disabled={sendingCode}
            onClick={() => void onResendCode()}
            className={siteBtnOutline()}
          >
            {sendingCode ? t("sendingCode") : t("resendCode")}
          </button>
          <button
            type="button"
            onClick={goBackToPassword}
            className="inline-flex items-center gap-1.5 self-center text-sm font-medium text-muted-foreground hover:text-foreground"
          >
            <ArrowLeft className="size-4" aria-hidden />
            {t("backToLogin")}
          </button>
        </form>
      ) : null}

      <p className="text-center text-sm text-muted-foreground">
        {t("signUpPrompt")}{" "}
        <Link href="/register" className="font-medium text-indigo-600 hover:text-indigo-500">
          {t("signUpLink")}
        </Link>
      </p>
    </div>
  );
}
