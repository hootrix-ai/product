/** 定价页 Hero 静态光晕（无 GSAP，与首页氛围一致但更轻） */
export function PricingHeroGlow() {
  return (
    <div className="pointer-events-none absolute inset-0 overflow-hidden" aria-hidden>
      <div
        className="absolute left-1/2 top-[-20%] h-[420px] w-[min(100%,720px)] -translate-x-1/2 rounded-full opacity-70"
        style={{
          background:
            "radial-gradient(ellipse at center, rgba(111,76,255,0.12) 0%, rgba(79,134,247,0.06) 45%, transparent 72%)",
        }}
      />
      <div
        className="absolute bottom-0 right-[10%] h-[280px] w-[320px] rounded-full opacity-50"
        style={{
          background: "radial-gradient(circle, rgba(168,85,247,0.1) 0%, transparent 70%)",
        }}
      />
    </div>
  );
}
