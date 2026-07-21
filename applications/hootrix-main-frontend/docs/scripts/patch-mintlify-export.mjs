#!/usr/bin/env node
/**
 * Mint export 后处理：禁用 dev HotReloader、隐藏搜索 UI（自托管静态站无需 Mint CLI）。
 */
import { readFileSync, readdirSync, statSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

const BLOCK_SEARCH_SHORTCUT = `(function(){document.addEventListener("keydown",function(e){if((e.metaKey||e.ctrlKey)&&e.key.toLowerCase()==="k"){e.preventDefault();e.stopPropagation();}},true);})();`;

/** Mint export 内嵌 HotReloader，会连 socket.io；静态托管无需 HMR。 */
export function applyMintlifyStaticExportPatches(content) {
  let next = content.replace(
    /console\.warn\("Connected to Socket\.io"\),\(a=s\(\)\)/g,
    'console.warn("skip socket.io static export"),(a={on(){return this},disconnect(){}})',
  );

  // export 默认 ENV:"cli"，会触发 /_mintlify/api/user 探测 Mint CLI 登录；自托管静态站不需要。
  next = next.replace(/ENV:"cli"/g, 'ENV:"production"');

  // 兜底：即使仍走到 fetch，也不发网络请求。
  next = next.replace(
    /let e=await fetch\(`\$\{[^}]+\}\/_mintlify\/api\/user`\),t=await e\.json\(\)/g,
    "let e={json:async()=>({user:null})},t=await e.json()",
  );

  return next;
}

/** 在 HTML 注入脚本，阻止 Cmd/Ctrl+K 打开搜索。 */
export function applyMintlifyHtmlPatches(content) {
  if (!content.includes("</head>") || content.includes("hootrix-block-search-k")) return content;
  const tag = `<script id="hootrix-block-search-k">${BLOCK_SEARCH_SHORTCUT}</script>`;
  return content.replace("</head>", `${tag}</head>`);
}

function walkFiles(dir, extensions, out = []) {
  for (const name of readdirSync(dir)) {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) {
      walkFiles(path, extensions, out);
      continue;
    }
    if (extensions.some((ext) => name.endsWith(ext))) out.push(path);
  }
  return out;
}

function main() {
  const siteRoot = process.argv[2];
  if (!siteRoot) {
    console.error("usage: patch-mintlify-export.mjs <site-root>");
    process.exit(1);
  }

  let patched = 0;
  for (const file of walkFiles(siteRoot, [".html", ".js"])) {
    const content = readFileSync(file, "utf8");
    let next = content;
    if (file.endsWith(".js")) {
      next = applyMintlifyStaticExportPatches(next);
    } else {
      next = applyMintlifyHtmlPatches(next);
    }
    if (next === content) continue;
    writeFileSync(file, next);
    patched += 1;
  }

  console.log(`patch-mintlify-export: staticExport patched ${patched} file(s)`);
}

const isMain =
  process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href;
if (isMain) main();
