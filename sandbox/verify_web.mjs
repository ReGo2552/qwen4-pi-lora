#!/usr/bin/env node
import http from "node:http";
import fs from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
import { pathToFileURL } from "node:url";

const require = createRequire(import.meta.url);
const { chromium } = require("playwright");

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".htm": "text/html; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".js": "application/javascript; charset=utf-8",
  ".mjs": "application/javascript; charset=utf-8",
  ".json": "application/json; charset=utf-8",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".jpg": "image/jpeg",
  ".jpeg": "image/jpeg",
  ".webp": "image/webp",
  ".ico": "image/x-icon",
  ".txt": "text/plain; charset=utf-8",
};

function parseArgs(argv) {
  const opts = {
    url: "",
    file: "",
    root: "",
    spec: "",
    viewports: ["1280x800", "390x844"],
    checkOverflow: true,
    timeoutMs: 15000,
    allowConsoleRegex: null,
  };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--url") opts.url = argv[++i] || "";
    else if (a === "--file") opts.file = argv[++i] || "";
    else if (a === "--root") opts.root = argv[++i] || "";
    else if (a === "--spec") opts.spec = argv[++i] || "";
    else if (a === "--viewports") opts.viewports = (argv[++i] || "").split(",").filter(Boolean);
    else if (a === "--no-overflow-check") opts.checkOverflow = false;
    else if (a === "--check-overflow") opts.checkOverflow = true;
    else if (a === "--timeout-ms") opts.timeoutMs = Number(argv[++i] || "15000");
    else if (a === "--allow-console-error") opts.allowConsoleRegex = new RegExp(argv[++i]);
  }
  return opts;
}

function parseViewport(vp) {
  const [w, h] = vp.split("x").map((n) => Number(n));
  if (!Number.isFinite(w) || !Number.isFinite(h) || w <= 0 || h <= 0) {
    throw new Error(`Invalid viewport: ${vp}`);
  }
  return { width: w, height: h, label: vp };
}

function startStaticServer(rootDir) {
  const absRoot = path.resolve(rootDir);
  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      const urlPath = decodeURIComponent((req.url || "/").split("?")[0]);
      let rel = urlPath === "/" ? "/index.html" : urlPath;
      const target = path.resolve(absRoot, "." + rel);
      if (!target.startsWith(absRoot)) {
        res.writeHead(403);
        res.end("Forbidden");
        return;
      }
      fs.stat(target, (err, stat) => {
        if (err || !stat.isFile()) {
          res.writeHead(404);
          res.end("Not found");
          return;
        }
        const ext = path.extname(target).toLowerCase();
        res.writeHead(200, { "Content-Type": MIME[ext] || "application/octet-stream" });
        fs.createReadStream(target).pipe(res);
      });
    });
    server.on("error", reject);
    server.listen(0, "127.0.0.1", () => {
      const addr = server.address();
      resolve({ server, port: addr.port, baseUrl: `http://127.0.0.1:${addr.port}` });
    });
  });
}

function createExpect(checks) {
  return {
    ok(cond, msg) {
      checks.push({ name: msg, passed: Boolean(cond) });
      if (!cond) throw new Error(`Assertion failed: ${msg}`);
    },
    equal(actual, expected, msg) {
      const passed = actual === expected;
      checks.push({ name: msg, passed, actual, expected });
      if (!passed) throw new Error(`Assertion failed (${msg}): expected ${JSON.stringify(expected)}, got ${JSON.stringify(actual)}`);
    },
    includes(haystack, needle, msg) {
      const passed = String(haystack).includes(String(needle));
      checks.push({ name: msg, passed });
      if (!passed) throw new Error(`Assertion failed (${msg}): expected to include ${JSON.stringify(needle)}`);
    },
  };
}

async function main() {
  const started = Date.now();
  const opts = parseArgs(process.argv.slice(2));
  if (!opts.url && !opts.file) {
    console.error("Usage: verify_web.mjs (--url <http-url> | --file <html-file> [--root <dir>]) [--spec <checks.mjs>] [--viewports 1280x800,390x844]");
    process.exit(2);
  }

  let staticSrv = null;
  let targetUrl = opts.url;
  let baseUrl = opts.url;

  if (opts.file) {
    const absFile = path.resolve(opts.file);
    if (!fs.existsSync(absFile)) {
      console.log(JSON.stringify({ ok: false, error: `File not found: ${absFile}` }, null, 2));
      process.exit(1);
    }
    const rootDir = opts.root ? path.resolve(opts.root) : path.dirname(absFile);
    staticSrv = await startStaticServer(rootDir);
    const rel = path.relative(rootDir, absFile).split(path.sep).join("/");
    baseUrl = staticSrv.baseUrl;
    targetUrl = `${staticSrv.baseUrl}/${rel}`;
  } else {
    const u = new URL(targetUrl);
    baseUrl = `${u.protocol}//${u.host}`;
  }

  const report = {
    ok: true,
    target_url: targetUrl,
    console_errors: [],
    page_errors: [],
    failed_requests: [],
    overflow_issues: [],
    spec_checks: [],
    spec_error: "",
    duration_ms: 0,
  };

  let browser = null;
  try {
    let specMod = null;
    if (opts.spec) {
      specMod = await import(pathToFileURL(path.resolve(opts.spec)).href);
    }

    browser = await chromium.launch({ headless: true });
    const viewports = opts.viewports.map(parseViewport);
    const targetOrigin = new URL(targetUrl).origin;

    for (let idx = 0; idx < viewports.length; idx++) {
      const vp = viewports[idx];
      const context = await browser.newContext({ viewport: { width: vp.width, height: vp.height } });
      const page = await context.newPage();
      page.setDefaultTimeout(opts.timeoutMs);

      page.on("console", (msg) => {
        if (msg.type() === "error") {
          const text = msg.text();
          if (!opts.allowConsoleRegex || !opts.allowConsoleRegex.test(text)) {
            report.console_errors.push({ viewport: vp.label, text });
          }
        }
      });
      page.on("pageerror", (err) => {
        report.page_errors.push({ viewport: vp.label, text: String(err) });
      });
      page.on("requestfailed", (req) => {
        const errText = req.failure()?.errorText || "requestfailed";
        if (errText === "net::ERR_ABORTED") return;
        report.failed_requests.push({
          viewport: vp.label,
          url: req.url(),
          failure: errText,
        });
      });
      page.on("response", (res) => {
        try {
          if (new URL(res.url()).origin === targetOrigin && res.status() >= 400) {
            report.failed_requests.push({
              viewport: vp.label,
              url: res.url(),
              status: res.status(),
            });
          }
        } catch {
          // ignore non-standard URLs
        }
      });

      const resp = await page.goto(targetUrl, { waitUntil: "networkidle", timeout: opts.timeoutMs });
      if (!resp || resp.status() >= 400) {
        report.failed_requests.push({
          viewport: vp.label,
          url: targetUrl,
          status: resp ? resp.status() : 0,
        });
      }

      if (opts.checkOverflow) {
        const metrics = await page.evaluate(() => ({
          scrollWidth: document.documentElement.scrollWidth,
          innerWidth: window.innerWidth,
        }));
        if (metrics.scrollWidth > metrics.innerWidth + 1) {
          report.overflow_issues.push({
            viewport: vp.label,
            scroll_width: metrics.scrollWidth,
            inner_width: metrics.innerWidth,
          });
        }
      }

      if (specMod && typeof specMod.run === "function" && idx === 0) {
        try {
          const expect = createExpect(report.spec_checks);
          await specMod.run(page, { baseUrl, targetUrl, viewport: vp, expect });
        } catch (err) {
          report.spec_error = String(err?.stack || err);
        }
      }

      await context.close();
    }
  } catch (err) {
    report.spec_error = report.spec_error || String(err?.stack || err);
  } finally {
    if (browser) await browser.close();
    if (staticSrv) await new Promise((r) => staticSrv.server.close(r));
  }

  report.duration_ms = Date.now() - started;
  report.ok =
    report.console_errors.length === 0 &&
    report.page_errors.length === 0 &&
    report.failed_requests.length === 0 &&
    report.overflow_issues.length === 0 &&
    report.spec_error === "";

  console.log(JSON.stringify(report, null, 2));
  process.exit(report.ok ? 0 : 1);
}

main();
