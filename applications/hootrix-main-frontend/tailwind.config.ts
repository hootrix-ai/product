import type { Config } from "tailwindcss";

const config: Config = {
  darkMode: "class",
  content: ["./src/**/*.{js,ts,jsx,tsx,mdx}"],
  theme: {
    extend: {
      colors: {
        background: "var(--background)",
        foreground: "var(--foreground)",
        primary: {
          DEFAULT: "var(--primary)",
          foreground: "var(--primary-foreground)",
        },
        muted: {
          DEFAULT: "var(--muted)",
          foreground: "var(--muted-foreground)",
        },
        card: {
          DEFAULT: "var(--card)",
          foreground: "var(--card-foreground)",
        },
        border: "var(--border)",
        ring: "var(--ring)",
        accent: {
          DEFAULT: "var(--accent)",
          foreground: "#fafafa",
          muted: "var(--accent-muted)",
        },
      },
      fontFamily: {
        sans: ["var(--font-sans)", "ui-sans-serif", "system-ui", "sans-serif"],
      },
      keyframes: {
        "marketing-in": {
          "0%": { opacity: "0", transform: "translateY(12px)" },
          "100%": { opacity: "1", transform: "translateY(0)" },
        },
        "marketing-fade": {
          "0%": { opacity: "0" },
          "100%": { opacity: "1" },
        },
        "sheet-from-right": {
          "0%": { transform: "translateX(100%)" },
          "100%": { transform: "translateX(0)" },
        },
        "backdrop-in": {
          "0%": { opacity: "0" },
          "100%": { opacity: "1" },
        },
        "scale-in": {
          "0%": { opacity: "0", transform: "scale(0.96)" },
          "100%": { opacity: "1", transform: "scale(1)" },
        },
        "cookie-in": {
          "0%": { opacity: "0", transform: "translateY(12px) scale(0.98)" },
          "100%": { opacity: "1", transform: "translateY(0) scale(1)" },
        },
        "hero-agent-float": {
          "0%, 100%": { transform: "translateY(0)" },
          "50%": { transform: "translateY(-3px)" },
        },
        "hero-agent-shimmer": {
          "0%": { opacity: "0.35", transform: "scaleX(0.92)" },
          "50%": { opacity: "1", transform: "scaleX(1)" },
          "100%": { opacity: "0.35", transform: "scaleX(0.92)" },
        },
        "hero-agent-card-glow": {
          "0%, 100%": { boxShadow: "0 0 0 1px rgba(16,185,129,0.18), 0 12px 40px -18px rgba(16,185,129,0.28)" },
          "50%": {
            boxShadow: "0 0 0 1px rgba(16,185,129,0.28), 0 18px 48px -12px rgba(16,185,129,0.42)",
          },
        },
        "hero-aurora-orbit": {
          "0%": { transform: "rotate(0deg)" },
          "100%": { transform: "rotate(360deg)" },
        },
        "hero-aurora-sheen": {
          "0%": { left: "-42%", opacity: "0" },
          "14%": { opacity: "0.9" },
          "50%": { left: "98%", opacity: "0.75" },
          "86%": { opacity: "0" },
          "100%": { left: "118%", opacity: "0" },
        },
        "code-content-in": {
          "0%": { opacity: "0", transform: "translateY(6px)" },
          "100%": { opacity: "1", transform: "translateY(0)" },
        },
      },
      animation: {
        "marketing-in": "marketing-in 0.65s cubic-bezier(0.22, 1, 0.36, 1) forwards",
        "marketing-fade": "marketing-fade 0.4s ease-out forwards",
        "sheet-from-right": "sheet-from-right 0.32s cubic-bezier(0.22, 1, 0.36, 1) forwards",
        "backdrop-in": "backdrop-in 0.2s ease-out forwards",
        "scale-in": "scale-in 0.22s cubic-bezier(0.22, 1, 0.36, 1) forwards",
        "cookie-in": "cookie-in 0.45s cubic-bezier(0.22, 1, 0.36, 1) forwards",
        "hero-agent-float": "hero-agent-float 3.2s ease-in-out infinite",
        "hero-agent-shimmer": "hero-agent-shimmer 2.8s ease-in-out infinite",
        "hero-agent-card-glow": "hero-agent-card-glow 2.4s ease-in-out infinite",
        "hero-aurora-orbit": "hero-aurora-orbit 22s linear infinite",
        "hero-aurora-sheen": "hero-aurora-sheen 7s ease-in-out infinite",
        "code-content-in": "code-content-in 0.22s cubic-bezier(0.22, 1, 0.36, 1) forwards",
      },
    },
  },
  plugins: [],
};

export default config;
