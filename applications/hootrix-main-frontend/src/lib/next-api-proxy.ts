/** 是否由 Next.js rewrites 反代主站 API（默认仅 development；生产由 Nginx /api/ 分流）。 */
export function useNextApiRewrite(): boolean {
  if (process.env.HOOTRIX_USE_NEXT_API_REWRITE === "1") return true;
  if (process.env.HOOTRIX_USE_NEXT_API_REWRITE === "0") return false;
  return process.env.NODE_ENV === "development";
}
