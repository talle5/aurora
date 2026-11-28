import { existsSync, mkdirSync, renameSync, statSync, writeFileSync } from "node:fs";
import path from "node:path";

const ROOT = path.resolve(import.meta.dirname, "..");
const TARGET_DIR = path.join(ROOT, "pdfcpu-wasm");
const FORCE = process.argv.includes("--force");

const FILES = ["pdfcpu.wasm", "wasm_exec.js"];

function formatSize(bytes) {
  if (bytes >= 1024 * 1024) {
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
  }
  return `${(bytes / 1024).toFixed(1)} KB`;
}

async function downloadFile(url, dest) {
  const headers = { "User-Agent": "aurora-wasm-fetcher" };
  if (process.env.GITHUB_TOKEN) {
    headers.Authorization = `Bearer ${process.env.GITHUB_TOKEN}`;
  }

  const res = await fetch(url, { redirect: "follow", headers });
  if (!res.ok) {
    throw new Error(`HTTP ${res.status} ${res.statusText} while fetching ${url}`);
  }

  const buf = Buffer.from(await res.arrayBuffer());
  if (buf.length === 0) {
    throw new Error(`Downloaded empty file from ${url}`);
  }

  const tmp = `${dest}.tmp-${process.pid}`;
  writeFileSync(tmp, buf);
  renameSync(tmp, dest);
  return buf.length;
}

async function main() {
  const cdnBase = process.env.VITE_WASM_BASE_URL?.trim();
  if (cdnBase) {
    console.log(
      `[fetch-wasm] VITE_WASM_BASE_URL is set (${cdnBase}); skipping local download.`,
    );
    return;
  }

  const repo = process.env.WASM_GITHUB_REPO || "talle5/aurora";
  const tag = process.env.WASM_RELEASE_TAG || "wasm-latest";
  const releaseBaseUrl = `https://github.com/${repo}/releases/download/${tag}`;

  mkdirSync(TARGET_DIR, { recursive: true });

  for (const file of FILES) {
    const dest = path.join(TARGET_DIR, file);
    if (!FORCE && existsSync(dest)) {
      const size = statSync(dest).size;
      if (size > 0) {
        console.log(
          `[fetch-wasm] Reusing cached pdfcpu-wasm/${file} (${formatSize(size)})`,
        );
        continue;
      }
    }

    const url = `${releaseBaseUrl}/${file}`;
    console.log(`[fetch-wasm] Downloading ${url}...`);
    const size = await downloadFile(url, dest);
    console.log(`[fetch-wasm] Saved pdfcpu-wasm/${file} (${formatSize(size)})`);
  }
}

main().catch((err) => {
  console.error(`[fetch-wasm] Failed: ${err.message}`);
  process.exit(1);
});
