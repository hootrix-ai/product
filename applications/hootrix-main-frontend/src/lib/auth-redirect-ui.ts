/** 登录页「正在跳转」UI 与 auth-redirect 导航协调（非 React，供 Gate / Shell 订阅）。 */

type RedirectListener = (state: AuthRedirectUiState) => void;

export type AuthRedirectUiState = {
  active: boolean;
  /** 即将前往的地址，用于副文案（可选）。 */
  destination: string | null;
};

let state: AuthRedirectUiState = { active: false, destination: null };
const listeners = new Set<RedirectListener>();

function emit() {
  const snapshot = { ...state };
  for (const listener of listeners) {
    listener(snapshot);
  }
}

export function getAuthRedirectUiState(): AuthRedirectUiState {
  return { ...state };
}

export function setAuthRedirectInProgress(active: boolean, destination?: string | null): void {
  state = {
    active,
    destination: active ? (destination?.trim() || null) : null,
  };
  emit();
}

export function clearAuthRedirectInProgress(): void {
  setAuthRedirectInProgress(false);
}

export function subscribeAuthRedirectUi(listener: RedirectListener): () => void {
  listener({ ...state });
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/** 留出至少一帧绘制「正在跳转」再发起导航。 */
export function schedulePostLoginNavigation(navigate: () => void): void {
  if (typeof window === "undefined") {
    navigate();
    return;
  }
  requestAnimationFrame(() => {
    requestAnimationFrame(() => {
      navigate();
    });
  });
}
