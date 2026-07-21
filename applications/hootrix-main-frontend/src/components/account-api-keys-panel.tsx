"use client";

import * as Tooltip from "@radix-ui/react-tooltip";
import { Copy, Pencil, Trash2 } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useRouter } from "@/i18n/navigation";
import { useCallback, useEffect, useState } from "react";

import { useMessage } from "@/components/message-provider";
import { MarketingModal } from "@/components/marketing/marketing-modal";
import { apiFetch } from "@/lib/api";
import { getAccessToken } from "@/lib/auth-session";
import { readApiErrorMessage } from "@/lib/read-api-error";
import { siteBtnSolid, siteBtnSolidSm } from "@/lib/site-button-styles";
import { cn } from "@/lib/utils";
import type { AppLocale } from "@/i18n/routing";

type ApiKeyRow = { id: string; name: string; prefix: string; created_at: string; last_used_at?: string | null };

const MAX_API_KEYS = 10;

function formatKeyPreview(prefix: string): string {
  const trimmed = prefix.trim();
  if (trimmed.length <= 14) return trimmed;
  return `${trimmed.slice(0, 7)}...${trimmed.slice(-7)}`;
}

function formatTableDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "—";
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
}

function ApiKeyActionIconButton({
  tooltip,
  onClick,
  icon: Icon,
  variant,
}: {
  tooltip: string;
  onClick: () => void;
  icon: typeof Pencil;
  variant: "edit" | "delete";
}) {
  return (
    <Tooltip.Root>
      <Tooltip.Trigger asChild>
        <button
          type="button"
          aria-label={tooltip}
          onClick={onClick}
          className={cn(
            "rounded-md p-2 text-muted-foreground outline-none transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background",
            variant === "delete" && "hover:bg-red-500/10 hover:text-red-600 dark:hover:text-red-400",
          )}
        >
          <Icon className="h-4 w-4" strokeWidth={1.75} aria-hidden />
        </button>
      </Tooltip.Trigger>
      <Tooltip.Portal>
        <Tooltip.Content
          side="top"
          sideOffset={6}
          collisionPadding={12}
          className="z-[400] max-w-xs select-none rounded-full bg-zinc-900 px-2.5 py-1 text-center text-[11px] font-medium leading-tight text-white shadow-lg"
        >
          {tooltip}
        </Tooltip.Content>
      </Tooltip.Portal>
    </Tooltip.Root>
  );
}

export function AccountApiKeysPanel() {
  const t = useTranslations("settings");
  const message = useMessage();
  const locale = useLocale() as AppLocale;
  const router = useRouter();
  const [keys, setKeys] = useState<ApiKeyRow[]>([]);
  const [secretOnce, setSecretOnce] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [createModalOpen, setCreateModalOpen] = useState(false);
  const [createModalName, setCreateModalName] = useState("");
  const [editTarget, setEditTarget] = useState<ApiKeyRow | null>(null);
  const [editModalName, setEditModalName] = useState("");
  const [updating, setUpdating] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<ApiKeyRow | null>(null);
  const [deleting, setDeleting] = useState(false);

  const redirectLogin = useCallback(() => {
    router.replace("/login");
  }, [router]);

  const loadKeys = useCallback(
    async (token: string) => {
      const res = await apiFetch("/api/v1/users/me/api-keys", {
        locale,
        accessToken: token,
      });
      const data = (await res.json()) as { api_keys?: ApiKeyRow[] } | Record<string, unknown>;
      if (res.status === 401) {
        redirectLogin();
        return;
      }
      if (!res.ok) {
        setError(readApiErrorMessage(data) ?? t("errorGeneric"));
        return;
      }
      setKeys((data as { api_keys: ApiKeyRow[] }).api_keys ?? []);
      setError(null);
    },
    [locale, redirectLogin, t],
  );

  const bootstrap = useCallback(async () => {
    const token = getAccessToken();
    if (!token) {
      redirectLogin();
      return;
    }
    setLoading(true);
    setError(null);
    try {
      await loadKeys(token);
    } catch {
      setError(t("errorGeneric"));
    } finally {
      setLoading(false);
    }
  }, [loadKeys, redirectLogin, t]);

  useEffect(() => {
    void bootstrap();
  }, [bootstrap]);

  function openCreateModal() {
    if (keys.length >= MAX_API_KEYS) return;
    setCreateModalName("");
    setCreateModalOpen(true);
    setError(null);
  }

  function closeCreateModal() {
    if (creating) return;
    setCreateModalOpen(false);
  }

  async function submitCreateModal(e: React.FormEvent) {
    e.preventDefault();
    if (keys.length >= MAX_API_KEYS) {
      setError(t("apiKeysLimitHint"));
      return;
    }
    const token = getAccessToken();
    if (!token) {
      redirectLogin();
      return;
    }
    setCreating(true);
    setError(null);
    try {
      const res = await apiFetch("/api/v1/users/me/api-keys", {
        locale,
        accessToken: token,
        method: "POST",
        body: JSON.stringify({ name: createModalName.trim() || t("defaultKeyName") }),
      });
      const data = (await res.json()) as { api_key?: { secret?: string } } | Record<string, unknown>;
      if (res.status === 401) {
        redirectLogin();
        return;
      }
      if (!res.ok) {
        setError(readApiErrorMessage(data) ?? t("errorGeneric"));
        return;
      }
      const secret = (data as { api_key: { secret: string } }).api_key?.secret;
      setCreateModalOpen(false);
      setCreateModalName("");
      if (secret) setSecretOnce(secret);
      await loadKeys(token);
    } catch {
      setError(t("errorGeneric"));
    } finally {
      setCreating(false);
    }
  }

  function closeSecretModal() {
    setSecretOnce(null);
  }

  async function copySecretToClipboard() {
    if (!secretOnce) return;
    try {
      await navigator.clipboard.writeText(secretOnce);
      message.success(t("copySecretSuccess"));
    } catch {
      // 浏览器拒绝剪贴板权限时不弹成功提示
    }
  }

  function closeDeleteModal() {
    if (deleting) return;
    setDeleteTarget(null);
  }

  async function confirmDelete() {
    if (!deleteTarget) return;
    const token = getAccessToken();
    if (!token) {
      redirectLogin();
      return;
    }
    setDeleting(true);
    setError(null);
    try {
      const res = await apiFetch(`/api/v1/users/me/api-keys/${deleteTarget.id}`, {
        locale,
        accessToken: token,
        method: "DELETE",
      });
      if (res.status === 401) {
        redirectLogin();
        return;
      }
      if (!res.ok) {
        const data = (await res.json().catch(() => null)) as Record<string, unknown> | null;
        setError(readApiErrorMessage(data) ?? t("errorGeneric"));
        return;
      }
      message.success(t("apiKeyDeleteSuccess"));
      setDeleteTarget(null);
      await loadKeys(token);
    } catch {
      setError(t("errorGeneric"));
    } finally {
      setDeleting(false);
    }
  }

  function openEditModal(key: ApiKeyRow) {
    setEditTarget(key);
    setEditModalName(key.name);
    setError(null);
  }

  function closeEditModal() {
    if (updating) return;
    setEditTarget(null);
    setEditModalName("");
  }

  async function submitEditModal(e: React.FormEvent) {
    e.preventDefault();
    if (!editTarget) return;
    const token = getAccessToken();
    if (!token) {
      redirectLogin();
      return;
    }
    setUpdating(true);
    setError(null);
    try {
      const res = await apiFetch(`/api/v1/users/me/api-keys/${editTarget.id}`, {
        locale,
        accessToken: token,
        method: "PATCH",
        body: JSON.stringify({ name: editModalName.trim() }),
      });
      if (res.status === 401) {
        redirectLogin();
        return;
      }
      if (!res.ok) {
        const data = (await res.json().catch(() => null)) as Record<string, unknown> | null;
        setError(readApiErrorMessage(data) ?? t("errorGeneric"));
        return;
      }
      setEditTarget(null);
      setEditModalName("");
      await loadKeys(token);
    } catch {
      setError(t("errorGeneric"));
    } finally {
      setUpdating(false);
    }
  }

  if (loading) {
    return <p className="text-sm text-muted-foreground">{t("loading")}</p>;
  }

  const atKeyLimit = keys.length >= MAX_API_KEYS;

  return (
    <div className="w-full space-y-6">
      <MarketingModal
        open={createModalOpen}
        onClose={closeCreateModal}
        title={t("createKeyModalTitle")}
        labelledBy="api-key-create-modal-title"
        closeAriaLabel={t("createKeyModalCloseAria")}
        backdropAriaLabel={t("createKeyModalBackdropAria")}
      >
        <form onSubmit={(e) => void submitCreateModal(e)} className="space-y-5">
          <input
            value={createModalName}
            onChange={(e) => setCreateModalName(e.target.value)}
            placeholder={t("createKeyModalPlaceholder")}
            autoFocus
            disabled={creating}
            className="w-full rounded-xl border border-zinc-200 bg-white px-3 py-3 text-sm text-zinc-900 shadow-sm outline-none ring-0 transition placeholder:text-zinc-400 focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 disabled:opacity-50"
          />
          <div className="flex justify-end gap-2 pt-1">
            <button
              type="button"
              onClick={closeCreateModal}
              disabled={creating}
              className="rounded-full border border-zinc-200 bg-white px-4 py-2 text-sm font-medium text-zinc-900 shadow-sm transition hover:bg-zinc-50 disabled:opacity-50"
            >
              {t("cancel")}
            </button>
            <button
              type="submit"
              disabled={creating}
              className={siteBtnSolidSm()}
            >
              {creating ? "…" : t("createKey")}
            </button>
          </div>
        </form>
      </MarketingModal>

      <MarketingModal
        open={secretOnce !== null}
        onClose={closeSecretModal}
        title={t("secretOnceModalTitle")}
        labelledBy="api-key-secret-modal-title"
        closeAriaLabel={t("secretOnceModalCloseAria")}
        backdropAriaLabel={t("secretOnceModalBackdropAria")}
      >
        {secretOnce ? (
          <div className="space-y-4 text-sm leading-relaxed text-zinc-600">
            <p>{t("secretOnceModalBody")}</p>
            <div className="flex items-center gap-2 rounded-xl bg-zinc-100 px-3 py-2.5">
              <code className="min-w-0 flex-1 break-all font-mono text-xs text-zinc-900">{secretOnce}</code>
              <button
                type="button"
                onClick={() => void copySecretToClipboard()}
                className="shrink-0 rounded-lg p-2 text-zinc-600 transition hover:bg-zinc-200/80 hover:text-zinc-900"
                aria-label={t("copySecret")}
              >
                <Copy className="h-4 w-4" strokeWidth={2} />
              </button>
            </div>
            <div className="flex justify-end pt-2">
              <button
                type="button"
                onClick={closeSecretModal}
                className="rounded-full bg-zinc-900 px-5 py-2 text-sm font-medium text-white transition hover:bg-zinc-800"
              >
                {t("secretOnceModalConfirm")}
              </button>
            </div>
          </div>
        ) : null}
      </MarketingModal>

      <MarketingModal
        open={editTarget !== null}
        onClose={closeEditModal}
        title={t("editKeyModalTitle")}
        labelledBy="api-key-edit-modal-title"
        closeAriaLabel={t("editKeyModalCloseAria")}
        backdropAriaLabel={t("editKeyModalBackdropAria")}
      >
        {editTarget ? (
          <form onSubmit={(e) => void submitEditModal(e)} className="space-y-5">
            <input
              value={editModalName}
              onChange={(e) => setEditModalName(e.target.value)}
              autoFocus
              disabled={updating}
              className="w-full rounded-xl border border-zinc-200 bg-white px-3 py-3 text-sm text-zinc-900 shadow-sm outline-none transition focus:border-blue-500 focus:ring-2 focus:ring-blue-500/20 disabled:opacity-50"
            />
            <div className="flex justify-end gap-2 pt-1">
              <button
                type="button"
                onClick={closeEditModal}
                disabled={updating}
                className="rounded-full border border-zinc-200 bg-white px-4 py-2 text-sm font-medium text-zinc-900 shadow-sm transition hover:bg-zinc-50 disabled:opacity-50"
              >
                {t("cancel")}
              </button>
              <button
                type="submit"
                disabled={updating || !editModalName.trim()}
                className={siteBtnSolidSm()}
              >
                {updating ? "…" : t("editKeyModalSave")}
              </button>
            </div>
          </form>
        ) : null}
      </MarketingModal>

      <MarketingModal
        open={deleteTarget !== null}
        onClose={closeDeleteModal}
        title={t("deleteKeyModalTitle")}
        labelledBy="api-key-delete-modal-title"
        closeAriaLabel={t("deleteKeyModalCloseAria")}
        backdropAriaLabel={t("deleteKeyModalBackdropAria")}
      >
        {deleteTarget ? (
          <div className="space-y-4 text-sm leading-relaxed text-zinc-600">
            <p>{t("deleteKeyModalBody")}</p>
            <div className="rounded-xl bg-zinc-100 px-3 py-2.5 font-mono text-sm text-zinc-900">{formatKeyPreview(deleteTarget.prefix)}</div>
            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={closeDeleteModal}
                disabled={deleting}
                className="rounded-full border border-zinc-200 bg-white px-4 py-2 text-sm font-medium text-zinc-900 shadow-sm transition hover:bg-zinc-50 disabled:opacity-50"
              >
                {t("cancel")}
              </button>
              <button
                type="button"
                onClick={() => void confirmDelete()}
                disabled={deleting}
                className="rounded-full bg-red-600 px-4 py-2 text-sm font-medium text-white transition hover:bg-red-700 disabled:opacity-50"
              >
                {deleting ? "…" : t("deleteKeyModalConfirm")}
              </button>
            </div>
          </div>
        ) : null}
      </MarketingModal>

      <button
        type="button"
        onClick={openCreateModal}
        disabled={atKeyLimit}
        title={atKeyLimit ? t("apiKeysLimitHint") : undefined}
        className={siteBtnSolid()}
      >
        {t("createKeyCta")}
      </button>

      {atKeyLimit ? <p className="text-sm text-muted-foreground">{t("apiKeysLimitHint")}</p> : null}

      {error ? <p className="text-sm text-red-600 dark:text-red-400">{error}</p> : null}

      <div className="overflow-x-auto rounded-lg border border-border bg-background">
        <table className="w-full min-w-[640px] border-collapse text-left text-sm">
          <thead>
            <tr className="border-b border-border bg-muted/60">
              <th className="px-4 py-3 font-medium text-foreground">{t("apiKeysColName")}</th>
              <th className="px-4 py-3 font-medium text-foreground">{t("apiKeysColKey")}</th>
              <th className="px-4 py-3 font-medium text-foreground">{t("apiKeysColCreated")}</th>
              <th className="px-4 py-3 font-medium text-foreground">{t("apiKeysColLastUsed")}</th>
              <th className="w-[1%] whitespace-nowrap px-4 py-3 text-right font-medium text-foreground">{t("apiKeysColActions")}</th>
            </tr>
          </thead>
          <tbody>
            {keys.length === 0 ? (
              <tr>
                <td colSpan={5} className="px-4 py-10 text-center text-sm text-muted-foreground">
                  {t("keyListEmpty")}
                </td>
              </tr>
            ) : (
              keys.map((k) => (
                <tr
                  key={k.id}
                  className="border-b border-border transition-colors last:border-b-0 hover:bg-muted/40"
                >
                  <td className="px-4 py-3 align-middle font-medium text-foreground">{k.name}</td>
                  <td className="px-4 py-3 align-middle font-mono text-xs text-muted-foreground">{formatKeyPreview(k.prefix)}</td>
                  <td className="px-4 py-3 align-middle tabular-nums text-muted-foreground">{formatTableDate(k.created_at)}</td>
                  <td className="px-4 py-3 align-middle tabular-nums text-muted-foreground">
                    {k.last_used_at ? formatTableDate(k.last_used_at) : "—"}
                  </td>
                  <td className="relative overflow-visible px-4 py-4 align-middle text-right">
                    <div className="inline-flex flex-nowrap items-center justify-end gap-0.5">
                      <ApiKeyActionIconButton
                        variant="edit"
                        tooltip={t("apiKeysEditTooltip")}
                        icon={Pencil}
                        onClick={() => openEditModal(k)}
                      />
                      <ApiKeyActionIconButton
                        variant="delete"
                        tooltip={t("apiKeysDeleteTooltip")}
                        icon={Trash2}
                        onClick={() => setDeleteTarget(k)}
                      />
                    </div>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
