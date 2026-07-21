"use client";

import { ArrowLeft, ArrowRight, Check, Eye, EyeOff } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { Link, useRouter } from "@/i18n/navigation";
import { useEffect, useState } from "react";

import { AuthOtpInput } from "@/components/auth-otp-input";
import { LoginOAuthStack } from "@/components/login-oauth-stack";
import { apiFetch } from "@/lib/api";
import {
  checkPasswordRules,
  isValidEmail,
  isValidUsername,
  passwordRulesMet,
} from "@/lib/auth-password-policy";
import { authApiErrorMessage, parseApiJson } from "@/lib/auth-api-error";
import { finishLoginAfterAuth, prepareAuthPageSession } from "@/lib/auth-redirect";
import type { AppLocale } from "@/i18n/routing";
import { siteBtnOutline, siteBtnSubmit } from "@/lib/site-button-styles";
import { cn } from "@/lib/utils";

type RegisterStep = "profile" | "password" | "verify";

const fieldClass =
  "mt-1.5 w-full rounded-lg border border-black/[0.12] bg-white px-3 py-2.5 text-sm text-foreground shadow-sm outline-none ring-0 transition placeholder:text-muted-foreground/70 focus:border-indigo-400 focus:ring-2 focus:ring-indigo-400/25";

const fieldErrorClass =
  "mt-1.5 w-full rounded-lg border border-red-500 bg-white px-3 py-2.5 text-sm text-foreground shadow-sm outline-none ring-0 transition focus:border-red-500 focus:ring-2 focus:ring-red-500/20";

function RuleItem({ ok, label }: { ok: boolean; label: string }) {
  return (
    <li className={cn("flex items-center gap-2", ok ? "text-emerald-700" : "text-muted-foreground")}>
      <Check className={cn("size-3.5 shrink-0", ok ? "opacity-100" : "opacity-30")} aria-hidden />
      <span>{label}</span>
    </li>
  );
}

export function AuthRegisterForm() {
  const t = useTranslations("auth");
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const searchParams = useSearchParams();
  const referralCode = searchParams?.get("ref")?.trim() ?? "";

  useEffect(() => {
    prepareAuthPageSession(searchParams?.get("return_to"));
  }, [searchParams]);

  const [step, setStep] = useState<RegisterStep>("profile");
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [termsAccepted, setTermsAccepted] = useState(false);
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [otp, setOtp] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [showConfirm, setShowConfirm] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [checking, setChecking] = useState(false);
  const [loading, setLoading] = useState(false);
  const [sendingCode, setSendingCode] = useState(false);

  const passwordRules = checkPasswordRules(password);
  const confirmMismatch = confirmPassword.length > 0 && password !== confirmPassword;
  const canContinueProfile =
    isValidUsername(username) && isValidEmail(email) && termsAccepted && !checking;
  const canSubmitPassword =
    passwordRulesMet(password) && password === confirmPassword && !loading;
  const canVerify = otp.length === 6 && !loading;

  function redirectToLoginPassword() {
    router.push(`/login?email=${encodeURIComponent(email.trim())}&step=password&from=register`);
  }

  async function onContinueProfile(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    if (!isValidUsername(username)) {
      setError(t("registerUsernameInvalid"));
      return;
    }
    if (!isValidEmail(email)) {
      setError(t("emailInvalid"));
      return;
    }
    if (!termsAccepted) {
      setError(t("registerTermsRequired"));
      return;
    }
    setChecking(true);
    try {
      const res = await apiFetch("/api/v1/auth/register/check", {
        locale,
        method: "POST",
        body: JSON.stringify({
          email: email.trim(),
          display_name: username.trim(),
        }),
      });
      const data = await parseApiJson(res);
      if (!res.ok) {
        const err = data.error as { code?: string } | undefined;
        if (err?.code === "email_already_registered") {
          redirectToLoginPassword();
          return;
        }
        setError(authApiErrorMessage(data, t("errorGeneric"), t));
        return;
      }
      if (data.status === "email_exists") {
        redirectToLoginPassword();
        return;
      }
      setStep("password");
    } catch {
      setError(t("errorNetwork"));
    } finally {
      setChecking(false);
    }
  }

  async function onSubmitPassword(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    if (!passwordRulesMet(password)) {
      setError(t("resetPasswordComplexity"));
      return;
    }
    if (password !== confirmPassword) {
      setError(t("resetPasswordMismatch"));
      return;
    }
    setLoading(true);
    try {
      const res = await apiFetch("/api/v1/auth/register", {
        locale,
        method: "POST",
        body: JSON.stringify({
          email: email.trim(),
          password,
          confirm_password: confirmPassword,
          display_name: username.trim(),
          terms_accepted: true,
          referral_code: referralCode,
        }),
      });
      const data = await parseApiJson(res);
      if (!res.ok) {
        const err = data.error as { code?: string } | undefined;
        if (err?.code === "email_already_registered") {
          redirectToLoginPassword();
          return;
        }
        setError(authApiErrorMessage(data, t("errorGeneric"), t));
        return;
      }
      setOtp("");
      setStep("verify");
    } catch {
      setError(t("errorNetwork"));
    } finally {
      setLoading(false);
    }
  }

  async function resendCode() {
    setError(null);
    setSendingCode(true);
    try {
      const res = await apiFetch("/api/v1/auth/register/resend-code", {
        locale,
        method: "POST",
        body: JSON.stringify({ email: email.trim() }),
      });
      const data = await parseApiJson(res);
      if (!res.ok) {
        setError(authApiErrorMessage(data, t("errorGeneric"), t));
        return;
      }
    } catch {
      setError(t("errorNetwork"));
    } finally {
      setSendingCode(false);
    }
  }

  async function onVerifyRegister(e: React.FormEvent) {
    e.preventDefault();
    if (otp.length !== 6) return;
    setError(null);
    setLoading(true);
    try {
      const res = await apiFetch("/api/v1/auth/register/verify", {
        locale,
        method: "POST",
        body: JSON.stringify({ email: email.trim(), code: otp }),
      });
      const data = await parseApiJson(res);
      if (!res.ok) {
        const err = data.error as { code?: string } | undefined;
        if (err?.code === "email_already_registered") {
          redirectToLoginPassword();
          return;
        }
        setError(authApiErrorMessage(data, t("errorGeneric"), t));
        return;
      }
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

  if (step === "profile") {
    return (
      <div className="flex flex-col gap-6">
        <div className="text-center">
          <h1 className="text-2xl font-semibold tracking-tight text-foreground">{t("registerHeadline")}</h1>
          <p className="mt-2 text-sm text-muted-foreground">
            {t("registerHasAccount")}{" "}
            <Link href="/login" className="font-medium text-indigo-600 hover:text-indigo-500">
              {t("registerLoginLink")}
            </Link>
          </p>
        </div>

        <form className="flex flex-col gap-4" onSubmit={onContinueProfile} noValidate>
          <div>
            <label className="text-sm font-medium text-foreground" htmlFor="reg-username">
              {t("username")}
            </label>
            <input
              id="reg-username"
              name="username"
              type="text"
              autoComplete="username"
              autoFocus
              placeholder={t("usernamePlaceholder")}
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              className={fieldClass}
            />
          </div>
          <div>
            <label className="text-sm font-medium text-foreground" htmlFor="reg-email">
              {t("email")}
            </label>
            <input
              id="reg-email"
              name="email"
              type="email"
              autoComplete="email"
              placeholder={t("emailPlaceholder")}
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className={fieldClass}
            />
          </div>

          <label className="flex cursor-pointer items-start gap-2.5 text-sm text-muted-foreground">
            <input
              type="checkbox"
              className="mt-0.5 size-4 shrink-0 rounded border-border accent-foreground"
              checked={termsAccepted}
              onChange={(e) => setTermsAccepted(e.target.checked)}
            />
            <span>
              {t("registerTermsPrefix")}{" "}
              <Link href="/legal/terms" className="font-medium text-indigo-600 hover:text-indigo-500" target="_blank">
                {t("registerTermsLink")}
              </Link>{" "}
              {t("registerTermsAnd")}{" "}
              <Link href="/legal/privacy" className="font-medium text-indigo-600 hover:text-indigo-500" target="_blank">
                {t("registerPrivacyLink")}
              </Link>
            </span>
          </label>

          {error ? <p className="text-sm text-red-600">{error}</p> : null}

          <button
            type="submit"
            disabled={!canContinueProfile}
            className={cn(siteBtnSubmit("gap-2"), !canContinueProfile && "opacity-50")}
          >
            {checking ? t("checkingEmail") : t("continue")}
            {!checking ? <ArrowRight className="size-4 shrink-0 opacity-80" aria-hidden /> : null}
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
      </div>
    );
  }

  if (step === "verify") {
    return (
      <div className="flex flex-col gap-6">
        <h1 className="text-center text-2xl font-semibold tracking-tight text-foreground">
          {t("registerVerifyTitle")}
        </h1>

        <form className="flex flex-col gap-5" onSubmit={onVerifyRegister} noValidate>
          <p className="text-center text-sm text-muted-foreground">
            {t("registerVerifyLead", { email: email.trim() })}
          </p>

          <AuthOtpInput value={otp} onChange={setOtp} disabled={loading} autoFocus />

          {error ? <p className="text-center text-sm text-red-600">{error}</p> : null}

          <button type="submit" disabled={!canVerify} className={cn(siteBtnSubmit(), !canVerify && "opacity-50")}>
            {loading ? "…" : t("registerCreateAccount")}
          </button>

          <button
            type="button"
            disabled={sendingCode}
            onClick={() => void resendCode()}
            className={siteBtnOutline()}
          >
            {sendingCode ? t("sendingCode") : t("resendCode")}
          </button>

          <button
            type="button"
            onClick={() => {
              setStep("profile");
              setOtp("");
              setError(null);
            }}
            className="inline-flex items-center gap-1.5 self-start text-sm font-medium text-muted-foreground hover:text-foreground"
          >
            <ArrowLeft className="size-4" aria-hidden />
            {t("backToSignUp")}
          </button>
        </form>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-center text-2xl font-semibold tracking-tight text-foreground">{t("registerHeadline")}</h1>

      <form className="flex flex-col gap-4" onSubmit={onSubmitPassword} noValidate>
        <div>
          <label className="text-sm font-medium text-foreground" htmlFor="reg-email-readonly">
            {t("email")}
          </label>
          <input
            id="reg-email-readonly"
            type="email"
            readOnly
            value={email}
            className={cn(fieldClass, "bg-muted/40 text-muted-foreground")}
          />
        </div>

        <div>
          <label className="text-sm font-medium text-foreground" htmlFor="reg-password">
            {t("password")}
          </label>
          <div className="relative mt-1.5">
            <input
              id="reg-password"
              name="password"
              type={showPassword ? "text" : "password"}
              autoComplete="new-password"
              autoFocus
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
          <label className="text-sm font-medium text-foreground" htmlFor="reg-confirm-password">
            {t("confirmPasswordLabel")}
          </label>
          <div className="relative mt-1.5">
            <input
              id="reg-confirm-password"
              name="confirm_password"
              type={showConfirm ? "text" : "password"}
              autoComplete="new-password"
              placeholder={t("confirmPasswordPlaceholder")}
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              className={cn(confirmMismatch ? fieldErrorClass : fieldClass, "pr-11")}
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
          {confirmMismatch ? (
            <p className="mt-1.5 text-sm text-red-600">{t("resetPasswordMismatch")}</p>
          ) : null}
        </div>

        <div className="text-xs">
          <p className="text-muted-foreground">{t("resetPasswordRulesTitle")}</p>
          <ul className="mt-1.5 space-y-1">
            <RuleItem ok={passwordRules.lengthOk} label={t("resetPasswordRuleLength")} />
            <RuleItem ok={passwordRules.complexityOk} label={t("resetPasswordRuleComplexity")} />
          </ul>
        </div>

        {error ? <p className="text-sm text-red-600">{error}</p> : null}

        <button type="submit" disabled={!canSubmitPassword} className={cn(siteBtnSubmit(), !canSubmitPassword && "opacity-50")}>
          {loading ? "…" : t("continue")}
        </button>

        <button
          type="button"
          onClick={() => {
            setStep("profile");
            setError(null);
            setPassword("");
            setConfirmPassword("");
          }}
          className="inline-flex items-center gap-1.5 self-start text-sm font-medium text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="size-4" aria-hidden />
          {t("registerOtherOptions")}
        </button>
      </form>
    </div>
  );
}
