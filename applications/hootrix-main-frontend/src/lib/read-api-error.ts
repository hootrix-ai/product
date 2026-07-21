/** 解析主站 `/api/v1` 统一错误体 `error.message`（§9.1）。 */
export function readApiErrorMessage(body: unknown): string | null {
  if (!body || typeof body !== "object") return null;
  const err = (body as { error?: { message?: string } }).error;
  return typeof err?.message === "string" ? err.message : null;
}
