import type { AppLocale } from "@/i18n/routing";

import { apiFetch } from "@/lib/api";

export type CreditBalance = {
  available: number;
  deficit: boolean;
  used_this_month?: number;
  next_reset_at?: string;
};

export type CreditTier = "green" | "yellow" | "red";

export type CreditPreflightResult = {
  tier: CreditTier;
  allowed: boolean;
  deficit: boolean;
  available_credits: number;
  required_credits: number;
  soft_threshold: number;
  meter_slug?: string;
  preflight_required?: boolean;
};

export async function fetchCreditBalance(
  locale: AppLocale,
  accessToken: string,
): Promise<CreditBalance | null> {
  const res = await apiFetch("/api/v1/users/me/credits/balance", { locale, accessToken });
  if (!res.ok) return null;
  return (await res.json()) as CreditBalance;
}

export async function fetchCreditPreflight(
  locale: AppLocale,
  accessToken: string,
  params: {
    meterSlug?: string;
    quantity?: number;
    amount?: number;
    model?: string;
    profileId?: string;
    inputTokensEst?: number;
    outputTokensEst?: number;
  },
): Promise<CreditPreflightResult | null> {
  const q = new URLSearchParams();
  if (params.meterSlug) q.set("meter_slug", params.meterSlug);
  if (params.quantity != null && params.quantity > 0) q.set("quantity", String(params.quantity));
  if (params.amount != null && params.amount > 0) q.set("amount", String(params.amount));
  if (params.model) q.set("model", params.model);
  if (params.profileId) q.set("profile_id", params.profileId);
  if (params.inputTokensEst != null && params.inputTokensEst > 0) {
    q.set("input_tokens_est", String(params.inputTokensEst));
  }
  if (params.outputTokensEst != null && params.outputTokensEst > 0) {
    q.set("output_tokens_est", String(params.outputTokensEst));
  }
  const res = await apiFetch(`/api/v1/users/me/credits/preflight?${q}`, { locale, accessToken });
  if (res.status === 402) {
    return (await res.json()) as CreditPreflightResult;
  }
  if (!res.ok) return null;
  return (await res.json()) as CreditPreflightResult;
}

export type LedgerConsumptionDetail = {
  meter_slug?: string;
  quantity?: number;
  model?: string;
  profile_id?: string;
  input_tokens?: number;
  output_tokens?: number;
  job_id?: string;
  conversation_id?: string;
  trace_id?: string;
  workspace?: string;
  attachment_id?: string;
  file_size?: number;
};

export function formatLedgerConsumptionDetail(
  detail: LedgerConsumptionDetail | null | undefined,
  locale: AppLocale,
): string {
  if (!detail?.meter_slug) return "—";
  const nf = new Intl.NumberFormat(locale === "zh-CN" ? "zh-CN" : "en-US");

  if (detail.meter_slug === "ai_agent.tokens") {
    const model = detail.model?.trim() || detail.profile_id?.trim() || "Sage";
    const parts: string[] = [model];
    if (detail.input_tokens && detail.input_tokens > 0) {
      parts.push(locale === "zh-CN" ? `输入 ${nf.format(detail.input_tokens)}` : `${nf.format(detail.input_tokens)} in`);
    }
    if (detail.output_tokens && detail.output_tokens > 0) {
      parts.push(locale === "zh-CN" ? `输出 ${nf.format(detail.output_tokens)}` : `${nf.format(detail.output_tokens)} out`);
    }
    return parts.join(locale === "zh-CN" ? " · " : " · ");
  }

  if (detail.meter_slug === "storage.attachment_gb") {
    const bytes = detail.file_size ?? detail.quantity ?? 0;
    const mb = bytes / (1024 * 1024);
    const sizeLabel =
      mb >= 1024
        ? `${nf.format(mb / 1024)} GB`
        : mb >= 1
          ? `${nf.format(mb)} MB`
          : `${nf.format(bytes / 1024)} KB`;
    const parts = [locale === "zh-CN" ? `附件 ${sizeLabel}` : `Attachment ${sizeLabel}`];
    if (detail.attachment_id) {
      const id = detail.attachment_id.length > 12 ? `${detail.attachment_id.slice(0, 12)}…` : detail.attachment_id;
      parts.push(id);
    }
    return parts.join(locale === "zh-CN" ? " · " : " · ");
  }

  if (detail.meter_slug === "storage.spans_per_100" || detail.meter_slug === "storage.traces_per_1k") {
    const spans = detail.quantity ?? 0;
    if (detail.trace_id) {
      const traceLabel = detail.trace_id.length > 12 ? `${detail.trace_id.slice(0, 12)}…` : detail.trace_id;
      const parts = [locale === "zh-CN" ? `Trace ${traceLabel}` : `Trace ${traceLabel}`];
      if (spans > 0) {
        parts.push(locale === "zh-CN" ? `${nf.format(spans)} spans` : `${nf.format(spans)} spans`);
      }
      if (detail.workspace?.trim()) {
        parts.push(detail.workspace.trim());
      }
      return parts.join(locale === "zh-CN" ? " · " : " · ");
    }
    if (spans <= 0) return locale === "zh-CN" ? "轨迹写入" : "Trace ingest";
    return locale === "zh-CN"
      ? `${nf.format(spans)} spans 写入`
      : `${nf.format(spans)} spans ingested`;
  }

  if (detail.quantity && detail.quantity > 0) {
    return `${detail.meter_slug} × ${nf.format(detail.quantity)}`;
  }
  return detail.meter_slug;
}

export function ledgerTypeLabel(type: string, locale: AppLocale): string {
  const map: Record<string, { en: string; zh: string }> = {
    consumption: { en: "Usage", zh: "消费" },
    sign_up: { en: "Sign-up bonus", zh: "注册赠送" },
    purchase: { en: "Purchase", zh: "购买" },
    referral_reward: { en: "Referral reward", zh: "推荐奖励" },
    invited_bonus: { en: "Invite bonus", zh: "受邀奖励" },
    admin_grant: { en: "Admin grant", zh: "管理员赠送" },
  };
  const entry = map[type];
  if (!entry) return type.replace(/_/g, " ");
  return locale === "zh-CN" ? entry.zh : entry.en;
}

export function formatMeterRuleLine(
  rule: { slug: string; display_name_en: string; display_name_zh: string; unit_size: number; credits_per_unit: number; unit: string },
  locale: AppLocale,
): string {
  const name = locale === "zh-CN" ? rule.display_name_zh : rule.display_name_en;
  if (rule.slug === "ai_agent.tokens") {
    return locale === "zh-CN"
      ? `${name} — 按模型 input/output token 单价计费`
      : `${name} — billed by per-model input/output token rates`;
  }
  if (rule.slug === "storage.spans_per_100") {
    return locale === "zh-CN"
      ? `${name} — 每 span 0.01 积分`
      : `${name} — 0.01 credit per span`;
  }
  if (rule.slug === "storage.attachment_gb") {
    return locale === "zh-CN"
      ? `${name} — 按实际上传量，七牛标准存储单价 × 5 换算为积分`
      : `${name} — billed by uploaded bytes at 5× Qiniu standard storage rate`;
  }
  if (rule.credits_per_unit <= 0) return name;
  return locale === "zh-CN"
    ? `${name} — 每 ${rule.unit_size} ${rule.unit} ${rule.credits_per_unit} credit`
    : `${name} — ${rule.credits_per_unit} credit / ${rule.unit_size} ${rule.unit}`;
}
