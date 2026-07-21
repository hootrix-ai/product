#!/usr/bin/env node
/**
 * main-docs 运行时：Mint export 静态站点 + socket.io stub（禁用 HotReloader 后的兜底）。
 */
import { createReadStream, existsSync, statSync } from "node:fs";
import { createServer } from "node:http";
import { join, resolve } from "node:path";

const PORT = Number(process.env.PORT || 9825);
const SITE_ROOT = process.env.DOCS_SITE_ROOT || "/site";
const SOCKET_IO_RE = /^\/socket\.io\//;
const MINTLIFY_RE = /^\/_mintlify\//;
const SOCKET_IO_POLL_MS = Number(process.env.SOCKET_IO_POLL_MS || 25000);

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".js": "application/javascript; charset=utf-8",
  ".json": "application/json; charset=utf-8",
  ".png": "image/png",
  ".jpg": "image/jpeg",
  ".jpeg": "image/jpeg",
  ".gif": "image/gif",
  ".svg": "image/svg+xml",
  ".ico": "image/x-icon",
  ".woff": "font/woff",
  ".woff2": "font/woff2",
  ".webp": "image/webp",
  ".txt": "text/plain; charset=utf-8",
  ".xml": "application/xml",
};

function decodePath(rawPath) {
  try {
    return decodeURIComponent(rawPath.split("?")[0] || "/");
  } catch {
    return null;
  }
}

function resolveStatic(urlPath) {
  const filePath = resolve(SITE_ROOT, `.${urlPath}`);
  if (!filePath.startsWith(resolve(SITE_ROOT))) return null;

  const candidates = [filePath, join(filePath, "index.html"), `${filePath}.html`];
  for (const candidate of candidates) {
    if (existsSync(candidate) && statSync(candidate).isFile()) return candidate;
  }
  return null;
}

/** Mint 文档入口为概览页；旧欢迎页路径需重定向，且 `/zh/*` 不可回退到英文首页。 */
const EN_DOCS_HOME = "/overview";
const ZH_DOCS_HOME = "/zh/overview";

function isZhDocsPath(pathname) {
  return pathname === "/zh" || pathname.startsWith("/zh/");
}

function redirect(res, location) {
  res.writeHead(301, { Location: location });
  res.end();
}

function socketIoQuery(rawUrl) {
  try {
    return new URL(rawUrl || "/", "http://127.0.0.1").searchParams;
  } catch {
    return new URLSearchParams();
  }
}

function waitMs(ms, signal) {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(resolve, ms);
    if (!signal) return;
    if (signal.aborted) {
      clearTimeout(timer);
      reject(new Error("aborted"));
      return;
    }
    signal.addEventListener(
      "abort",
      () => {
        clearTimeout(timer);
        reject(new Error("aborted"));
      },
      { once: true },
    );
  });
}

async function readBody(req) {
  const chunks = [];
  for await (const chunk of req) chunks.push(chunk);
  return Buffer.concat(chunks);
}

async function serveSocketIo(req, res) {
  const params = socketIoQuery(req.url);
  const sid = params.get("sid");
  const method = (req.method || "GET").toUpperCase();

  if (method === "POST") {
    await readBody(req);
    res.writeHead(200, { "Content-Type": "text/plain; charset=utf-8" });
    res.end("ok");
    return;
  }

  if (sid) {
    const abort = new AbortController();
    req.on("close", () => abort.abort());
    try {
      await waitMs(SOCKET_IO_POLL_MS, abort.signal);
    } catch {
      return;
    }
    if (res.writableEnded) return;
    res.writeHead(200, { "Content-Type": "text/plain; charset=utf-8" });
    res.end("6");
    return;
  }

  res.writeHead(200, { "Content-Type": "text/plain; charset=utf-8" });
  res.end('0{"sid":"static","upgrades":[],"pingInterval":25000,"pingTimeout":20000}');
}

function serveStatic(res, file) {
  const ext = file.slice(file.lastIndexOf(".")).toLowerCase();
  res.writeHead(200, { "Content-Type": MIME[ext] || "application/octet-stream" });
  createReadStream(file).pipe(res);
}

const server = createServer((req, res) => {
  const pathname = decodePath(req.url || "/");
  if (!pathname) {
    res.writeHead(400, { "Content-Type": "text/plain; charset=utf-8" });
    res.end("Bad Request");
    return;
  }

  if (pathname === "/healthz") {
    res.writeHead(200, { "Content-Type": "text/plain; charset=utf-8" });
    res.end("ok");
    return;
  }

  if (SOCKET_IO_RE.test(pathname)) {
    void serveSocketIo(req, res);
    return;
  }

  if (MINTLIFY_RE.test(pathname)) {
    res.writeHead(404, { "Content-Type": "text/plain; charset=utf-8" });
    res.end("404 Not Found");
    return;
  }

  if (pathname === "/" || pathname === "/index" || pathname === "/index/") {
    redirect(res, EN_DOCS_HOME);
    return;
  }

  if (
    pathname === "/zh" ||
    pathname === "/zh/" ||
    pathname === "/zh/index" ||
    pathname === "/zh/index/"
  ) {
    redirect(res, ZH_DOCS_HOME);
    return;
  }

  const file = resolveStatic(pathname);
  if (file) {
    serveStatic(res, file);
    return;
  }

  if (isZhDocsPath(pathname)) {
    res.writeHead(404, { "Content-Type": "text/plain; charset=utf-8" });
    res.end("404 Not Found");
    return;
  }

  const fallback = join(SITE_ROOT, "index.html");
  if (existsSync(fallback)) {
    serveStatic(res, fallback);
    return;
  }

  res.writeHead(404, { "Content-Type": "text/plain; charset=utf-8" });
  res.end("404 Not Found");
});

server.listen(PORT, "0.0.0.0", () => {
  console.log(`main-docs-server: :${PORT} static site=${SITE_ROOT}`);
});
