import { cn } from "@/lib/utils";

/** 深色实心按钮悬停：与 `bg-foreground` 拉开明度差 */
const darkFillHover = "hover:bg-zinc-700 dark:hover:bg-zinc-200";

/** 全站按钮共用：颜色过渡 + 聚焦环（无位移/缩放微动） */
const base = [
  "inline-flex items-center justify-center",
  "transition-colors duration-150 ease-out",
  "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background",
  "disabled:pointer-events-none disabled:opacity-50",
].join(" ");

/** 品牌渐变主 CTA（首页 Hero、快速接入等） */
export function siteBtnBrandGradient(className?: string) {
  return cn(
    base,
    "gap-2 rounded-full px-6 py-2.5 text-sm font-semibold text-white shadow-[0_8px_24px_-8px_rgba(111,76,255,0.55)]",
    "bg-gradient-to-r from-[var(--brand-gradient-start)] via-[var(--brand-gradient-mid)] to-[var(--brand-gradient-end)]",
    "hover:opacity-95",
    className,
  );
}

/** 白底描边次 CTA（查看文档、试用演示等） */
export function siteBtnBrandOutline(className?: string) {
  return cn(
    base,
    "gap-2 rounded-full border border-border bg-white px-6 py-2.5 text-sm font-semibold text-foreground shadow-sm",
    "hover:border-foreground/15 hover:bg-muted",
    className,
  );
}

/** 主 CTA：深色实心 */
export function siteBtnSolid(className?: string) {
  return cn(
    base,
    "min-h-[44px] rounded-md bg-foreground px-6 py-2.5 text-sm font-semibold text-background shadow-sm",
    darkFillHover,
    className,
  );
}

/** 次要 CTA：描边 */
export function siteBtnOutline(className?: string) {
  return cn(
    base,
    "min-h-[44px] rounded-md border border-border bg-background px-6 py-2.5 text-sm font-semibold text-foreground shadow-sm",
    "hover:border-foreground/20 hover:bg-muted",
    className,
  );
}

/** 强调 CTA：品牌 accent（如 Pro 套餐） */
export function siteBtnAccent(className?: string) {
  return cn(
    base,
    "min-h-[44px] rounded-md bg-accent px-4 py-2.5 text-sm font-semibold text-accent-foreground shadow-sm",
    "hover:bg-accent/90",
    className,
  );
}

/** 深色渐变区块上的实心按钮 */
export function siteBtnOnDarkSolid(className?: string) {
  return cn(
    base,
    "min-h-[44px] rounded-md bg-background px-6 py-2.5 text-sm font-semibold text-foreground shadow-sm",
    "hover:bg-zinc-100",
    className,
  );
}

/** 深色渐变区块上的描边按钮 */
export function siteBtnOnDarkOutline(className?: string) {
  return cn(
    base,
    "min-h-[44px] rounded-md border border-white/40 bg-transparent px-6 py-2.5 text-sm font-medium text-white",
    "hover:border-white/55 hover:bg-white/12",
    className,
  );
}

/** 表单提交：全宽 */
export function siteBtnSubmit(className?: string) {
  return cn(
    base,
    "w-full rounded-lg bg-foreground px-4 py-2.5 text-sm font-semibold text-background shadow-sm",
    darkFillHover,
    className,
  );
}

/** 紧凑实心（Cookie 横幅等） */
export function siteBtnCompact(className?: string) {
  return cn(
    base,
    "rounded-md bg-foreground px-4 py-2 text-sm font-medium text-background shadow-sm",
    darkFillHover,
    className,
  );
}

/** OAuth / 次级全宽行按钮 */
export function siteBtnSecondary(className?: string) {
  return cn(
    base,
    "relative w-full gap-3 rounded-lg border border-border bg-background px-4 py-3 text-left text-sm font-medium text-foreground shadow-sm",
    "hover:border-foreground/15 hover:bg-muted",
    className,
  );
}

/** 小尺寸实心（设置页等） */
export function siteBtnSolidSm(className?: string) {
  return cn(
    base,
    "rounded-full bg-foreground px-4 py-2 text-sm font-medium text-background shadow-sm",
    darkFillHover,
    className,
  );
}

/** 紧凑描边（注册页 OAuth 等） */
export function siteBtnChip(className?: string) {
  return cn(
    base,
    "min-w-[7rem] rounded-lg border border-border bg-background px-3 py-2 text-center text-sm font-medium text-foreground shadow-sm",
    "hover:border-foreground/15 hover:bg-muted",
    className,
  );
}
