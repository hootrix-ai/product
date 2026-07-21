#!/usr/bin/env node
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { mkdtempSync, mkdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import {
  applyMintlifyHtmlPatches,
  applyMintlifyStaticExportPatches,
} from "./patch-mintlify-export.mjs";

test("applyMintlifyStaticExportPatches disables CLI user probe", () => {
  const input =
    'so={ENV:"cli",BASE_PATH:""},a=async()=>{try{n(!0);let e=await fetch(`${tC.NEXT_PUBLIC.BASE_PATH}/_mintlify/api/user`),t=await e.json()';
  const out = applyMintlifyStaticExportPatches(input);
  assert.match(out, /ENV:"production"/);
  assert.doesNotMatch(out, /fetch\(`\$\{tC\.NEXT_PUBLIC\.BASE_PATH\}\/_mintlify\/api\/user`\)/);
  assert.match(out, /json:async\(\)=>\(\{user:null\}\)/);
});

test("applyMintlifyStaticExportPatches disables HotReloader socket.io connect", () => {
  const input =
    'console.warn("Connected to Socket.io"),(a=s()).on("reload",()=>{t.refresh()})';
  const out = applyMintlifyStaticExportPatches(input);
  assert.match(out, /skip socket\.io static export/);
  assert.doesNotMatch(out, /\(a=s\(\)\)/);
});

test("applyMintlifyHtmlPatches blocks Cmd/Ctrl+K search shortcut", () => {
  const input = "<html><head><title>x</title></head><body></body></html>";
  const out = applyMintlifyHtmlPatches(input);
  assert.match(out, /hootrix-block-search-k/);
  assert.match(out, /preventDefault/);
});

function httpGet(url) {
  return fetch(url).then(async (res) => ({
    status: res.status,
    body: await res.text(),
  }));
}

const EN_DOCS_HOME = "/overview";
const ZH_DOCS_HOME = "/zh/overview";

test("main-docs-server redirects docs home paths to overview pages", async (t) => {
  const siteDir = mkdtempSync(join(tmpdir(), "main-docs-test-"));
  writeFileSync(join(siteDir, "index.html"), "<html><body>welcome</body></html>");
  writeFileSync(join(siteDir, "overview.html"), "<html><body>english overview</body></html>");
  mkdirSync(join(siteDir, "zh"));
  writeFileSync(join(siteDir, "zh", "overview.html"), "<html><body>chinese overview</body></html>");

  const port = 19825 + Math.floor(Math.random() * 1000);
  const serverPath = join(import.meta.dirname, "main-docs-server.mjs");
  const child = spawn(process.execPath, [serverPath], {
    env: {
      ...process.env,
      PORT: String(port),
      DOCS_SITE_ROOT: siteDir,
      SOCKET_IO_POLL_MS: "30",
    },
    stdio: ["ignore", "pipe", "pipe"],
  });

  t.after(() => {
    child.kill("SIGTERM");
  });

  await waitForServer(`http://127.0.0.1:${port}/healthz`);

  const rootRedirect = await fetch(`http://127.0.0.1:${port}/`, { redirect: "manual" });
  assert.equal(rootRedirect.status, 301);
  assert.equal(rootRedirect.headers.get("location"), EN_DOCS_HOME);

  const zhRedirect = await fetch(`http://127.0.0.1:${port}/zh/`, { redirect: "manual" });
  assert.equal(zhRedirect.status, 301);
  assert.equal(zhRedirect.headers.get("location"), ZH_DOCS_HOME);

  const enHome = await httpGet(`http://127.0.0.1:${port}${EN_DOCS_HOME}`);
  assert.equal(enHome.status, 200);
  assert.match(enHome.body, /english overview/);

  const zhHome = await httpGet(`http://127.0.0.1:${port}${ZH_DOCS_HOME}`);
  assert.equal(zhHome.status, 200);
  assert.match(zhHome.body, /chinese overview/);

  const zhMissing = await httpGet(`http://127.0.0.1:${port}/zh/does-not-exist`);
  assert.equal(zhMissing.status, 404);
  assert.doesNotMatch(zhMissing.body, /welcome/);
});

test("main-docs-server serves static files and socket.io stub", async (t) => {
  const siteDir = mkdtempSync(join(tmpdir(), "main-docs-test-"));
  writeFileSync(join(siteDir, "index.html"), "<html><body>docs</body></html>");

  const port = 19825 + Math.floor(Math.random() * 1000);
  const serverPath = join(import.meta.dirname, "main-docs-server.mjs");
  const child = spawn(process.execPath, [serverPath], {
    env: {
      ...process.env,
      PORT: String(port),
      DOCS_SITE_ROOT: siteDir,
      SOCKET_IO_POLL_MS: "30",
    },
    stdio: ["ignore", "pipe", "pipe"],
  });

  t.after(() => {
    child.kill("SIGTERM");
  });

  await waitForServer(`http://127.0.0.1:${port}/healthz`);

  const health = await httpGet(`http://127.0.0.1:${port}/healthz`);
  assert.equal(health.status, 200);

  const page = await httpGet(`http://127.0.0.1:${port}/`);
  assert.equal(page.status, 200);
  assert.match(page.body, /docs/);

  const mintlify = await httpGet(`http://127.0.0.1:${port}/_mintlify/api/user`);
  assert.equal(mintlify.status, 404);

  const handshake = await httpGet(
    `http://127.0.0.1:${port}/socket.io/?EIO=4&transport=polling&t=1`,
  );
  assert.equal(handshake.status, 200);
  assert.match(handshake.body, /^0\{"sid":"static"/);

  const poll = await httpGet(
    `http://127.0.0.1:${port}/socket.io/?EIO=4&transport=polling&t=2&sid=static`,
  );
  assert.equal(poll.status, 200);
  assert.equal(poll.body, "6");
});

async function waitForServer(url, attempts = 40) {
  for (let i = 0; i < attempts; i += 1) {
    try {
      const res = await fetch(url);
      if (res.ok) return;
    } catch {
      // retry
    }
    await new Promise((r) => setTimeout(r, 50));
  }
  throw new Error(`server did not start: ${url}`);
}
