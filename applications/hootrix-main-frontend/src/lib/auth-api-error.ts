/** 主站认证相关 API 错误文案（与 login / register / forgot 共用）。 */
export function authApiErrorMessage(
  data: Record<string, unknown>,
  fallback: string,
  t: (key: string) => string,
): string {
  const err = data.error as { message?: string; code?: string } | undefined;
  const code = err?.code?.trim().toLowerCase();
  if (code === "email_unavailable") {
    return t("errorEmailUnavailable");
  }
  if (code === "email_send_failed") {
    return t("errorEmailSendFailed");
  }
  if (code === "unavailable") {
    return t("errorVerificationUnavailable");
  }
  return err?.message ?? fallback;
}

export async function parseApiJson(res: Response): Promise<Record<string, unknown>> {
  const raw = await res.text();
  if (!raw.trim()) return {};
  try {
    return JSON.parse(raw) as Record<string, unknown>;
  } catch {
    return {};
  }
}
