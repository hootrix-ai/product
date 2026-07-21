import assert from "node:assert/strict";
import { describe, it } from "node:test";

describe("buildOAuthStartUrl", () => {
  it("prefixes /api when public base is site root (hootrix.com)", async () => {
    const prevBackend = process.env.NEXT_PUBLIC_MAIN_BACKEND_ORIGIN;
    const prevApi = process.env.NEXT_PUBLIC_MAIN_API_URL;
    delete process.env.NEXT_PUBLIC_MAIN_API_URL;
    process.env.NEXT_PUBLIC_MAIN_BACKEND_ORIGIN = "https://hootrix.com";
    try {
      const mod = await import("./api-base.ts");
      assert.equal(
        mod.buildOAuthStartUrl("github", "zh-CN"),
        "https://hootrix.com/api/v1/auth/oauth/github/start?locale=zh-CN",
      );
    } finally {
      if (prevBackend === undefined) delete process.env.NEXT_PUBLIC_MAIN_BACKEND_ORIGIN;
      else process.env.NEXT_PUBLIC_MAIN_BACKEND_ORIGIN = prevBackend;
      if (prevApi === undefined) delete process.env.NEXT_PUBLIC_MAIN_API_URL;
      else process.env.NEXT_PUBLIC_MAIN_API_URL = prevApi;
    }
  });

  it("keeps /api in path when NEXT_PUBLIC_MAIN_API_URL already ends with /api", async () => {
    const prevBackend = process.env.NEXT_PUBLIC_MAIN_BACKEND_ORIGIN;
    const prevApi = process.env.NEXT_PUBLIC_MAIN_API_URL;
    process.env.NEXT_PUBLIC_MAIN_API_URL = "https://hootrix.com/api";
    delete process.env.NEXT_PUBLIC_MAIN_BACKEND_ORIGIN;
    try {
      const mod = await import("./api-base.ts");
      assert.equal(
        mod.buildOAuthStartUrl("github", "en"),
        "https://hootrix.com/api/v1/auth/oauth/github/start?locale=en",
      );
    } finally {
      if (prevBackend === undefined) delete process.env.NEXT_PUBLIC_MAIN_BACKEND_ORIGIN;
      else process.env.NEXT_PUBLIC_MAIN_BACKEND_ORIGIN = prevBackend;
      if (prevApi === undefined) delete process.env.NEXT_PUBLIC_MAIN_API_URL;
      else process.env.NEXT_PUBLIC_MAIN_API_URL = prevApi;
    }
  });
});

describe("isDirectMainBackendOrigin", () => {
  it("detects local Go :9821", async () => {
    const mod = await import("./api-base.ts");
    assert.equal(mod.isDirectMainBackendOrigin("http://127.0.0.1:9821"), true);
    assert.equal(mod.isDirectMainBackendOrigin("https://hootrix.com"), false);
  });
});

describe("resolveApiUrl", () => {
  it("avoids double /api when NEXT_PUBLIC_MAIN_API_URL ends with /api", async () => {
    const prevBackend = process.env.MAIN_BACKEND_ORIGIN;
    const prevApi = process.env.NEXT_PUBLIC_MAIN_API_URL;
    process.env.NEXT_PUBLIC_MAIN_API_URL = "https://hootrix.ai/api";
    process.env.MAIN_BACKEND_ORIGIN = "https://hootrix.ai";
    try {
      const mod = await import("./api-base.ts");
      assert.equal(
        mod.resolveApiUrl("/api/v1/public/site-announcements"),
        "https://hootrix.ai/api/v1/public/site-announcements",
      );
    } finally {
      if (prevBackend === undefined) delete process.env.MAIN_BACKEND_ORIGIN;
      else process.env.MAIN_BACKEND_ORIGIN = prevBackend;
      if (prevApi === undefined) delete process.env.NEXT_PUBLIC_MAIN_API_URL;
      else process.env.NEXT_PUBLIC_MAIN_API_URL = prevApi;
    }
  });

  it("uses local Go origin on SSR when MAIN_BACKEND_ORIGIN is :9821", async () => {
    const prevBackend = process.env.MAIN_BACKEND_ORIGIN;
    const prevApi = process.env.NEXT_PUBLIC_MAIN_API_URL;
    process.env.NEXT_PUBLIC_MAIN_API_URL = "https://hootrix.ai/api";
    process.env.MAIN_BACKEND_ORIGIN = "http://127.0.0.1:9821";
    try {
      const mod = await import("./api-base.ts");
      assert.equal(
        mod.resolveApiUrl("/api/v1/public/site-announcements"),
        "http://127.0.0.1:9821/api/v1/public/site-announcements",
      );
    } finally {
      if (prevBackend === undefined) delete process.env.MAIN_BACKEND_ORIGIN;
      else process.env.MAIN_BACKEND_ORIGIN = prevBackend;
      if (prevApi === undefined) delete process.env.NEXT_PUBLIC_MAIN_API_URL;
      else process.env.NEXT_PUBLIC_MAIN_API_URL = prevApi;
    }
  });

  it("prefixes /api when public base is site root", async () => {
    const prevBackend = process.env.MAIN_BACKEND_ORIGIN;
    const prevApi = process.env.NEXT_PUBLIC_MAIN_API_URL;
    delete process.env.NEXT_PUBLIC_MAIN_API_URL;
    process.env.MAIN_BACKEND_ORIGIN = "https://hootrix.com";
    try {
      const mod = await import("./api-base.ts");
      assert.equal(
        mod.resolveApiUrl("/api/v1/public/site-announcements"),
        "https://hootrix.com/api/v1/public/site-announcements",
      );
    } finally {
      if (prevBackend === undefined) delete process.env.MAIN_BACKEND_ORIGIN;
      else process.env.MAIN_BACKEND_ORIGIN = prevBackend;
      if (prevApi === undefined) delete process.env.NEXT_PUBLIC_MAIN_API_URL;
      else process.env.NEXT_PUBLIC_MAIN_API_URL = prevApi;
    }
  });
});
