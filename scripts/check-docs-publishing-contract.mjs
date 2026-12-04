#!/usr/bin/env node
import { execFileSync } from "node:child_process";
import { existsSync, readFileSync, readdirSync } from "node:fs";

const files = [
  "README.md",
  "production-api-worker/README.md",
  "production-api-worker/docs/api-contract.md",
  "production-api-worker/api/openapi.yaml",
  "chapters/07-large-project-concurrent-crawler.md",
  "chapters/09-build-and-deploy.md",
  "chapters/11-advanced-testing.md",
  "Cheatsheet/cheatsheet-advanced.md",
  "圖解筆記3-4整合/golang-complete-visual-course.html",
  "docs/index.html",
  "docs/golang-microservice-tutorial.html",
  "scripts/fix-docs-index-links.mjs",
  "scripts/check-html-home-links.mjs",
  "production-api-worker/Makefile",
  ".github/workflows/ci.yml",
];

const required = {
  "README.md": [
    "教材版本：`v1.0.94`",
    "Docs publishing contract gate",
    "node scripts/check-docs-publishing-contract.mjs",
    "node scripts/fix-docs-index-links.mjs --check",
    "node scripts/check-html-home-links.mjs",
  ],
  "production-api-worker/README.md": [
    "Docs Publishing Contract",
    "make docs-publishing-check",
    "node scripts/check-docs-publishing-contract.mjs",
  ],
  "production-api-worker/docs/api-contract.md": [
    "版本：v1.0.94",
    "Docs publishing contract gate",
    "node scripts/check-docs-publishing-contract.mjs",
    "fix-docs-index-links.mjs --check",
    "check-html-home-links.mjs",
  ],
  "production-api-worker/api/openapi.yaml": [
    "version: v1.0.94",
    "Docs publishing contract gate",
    "check-docs-publishing-contract.mjs",
    "all 58 root contract checker scripts",
  ],
  "chapters/07-large-project-concurrent-crawler.md": [
    "Docs publishing contract gate",
    "node scripts/check-docs-publishing-contract.mjs",
  ],
  "chapters/09-build-and-deploy.md": [
    "Docs publishing contract gate",
    "node scripts/check-docs-publishing-contract.mjs",
  ],
  "chapters/11-advanced-testing.md": [
    "Docs publishing contract gate",
    "node scripts/check-docs-publishing-contract.mjs",
  ],
  "Cheatsheet/cheatsheet-advanced.md": [
    "Docs publishing contract gate",
    "node scripts/check-docs-publishing-contract.mjs",
  ],
  "圖解筆記3-4整合/golang-complete-visual-course.html": [
    "Docs publishing contract gate",
    "node scripts/check-docs-publishing-contract.mjs",
  ],
  "docs/index.html": [
    "Docs publishing contract gate",
    "node scripts/check-docs-publishing-contract.mjs",
    "ReleaseNote/index.html",
    "主頁教程",
  ],
  "docs/golang-microservice-tutorial.html": [
    '@media (max-width: 1199px)',
    '#architecture .diagram { display: none; }',
    '.compact-architecture { display: block;',
    '<ol class="request-steps"',
    '<dl class="architecture-support">',
  ],
  "scripts/fix-docs-index-links.mjs": [
    "forbidden docs/index link pattern remains",
    "docs/index has missing local targets",
  ],
  "scripts/check-html-home-links.mjs": [
    "HTML pages missing a link back to docs/index.html",
    "home link check passed",
  ],
  "production-api-worker/Makefile": [
    "docs-publishing-check",
    "node scripts/check-docs-publishing-contract.mjs",
  ],
  ".github/workflows/ci.yml": [
    "Check docs publishing contract",
    "node scripts/check-docs-publishing-contract.mjs",
  ],
};

const missing = [];

for (const file of files) {
  if (!existsSync(file)) {
    missing.push(`missing file: ${file}`);
    continue;
  }
  const text = readFileSync(file, "utf8");
  for (const term of required[file]) {
    if (!text.includes(term)) {
      missing.push(`${file} missing term: ${term}`);
    }
  }
}

const docsIndex = existsSync("docs/index.html") ? readFileSync("docs/index.html", "utf8") : "";
for (const forbidden of [
  'href="../docs/',
  'href="../ReleaseNote/',
  'href="../examples/',
  'href="../production-api-worker/',
  'href="/docs/',
  'href="/ReleaseNote/',
  'data-src="../',
]) {
  if (docsIndex.includes(forbidden)) {
    missing.push(`docs/index.html contains forbidden publishing path: ${forbidden}`);
  }
}

// The jump card opens the snippet library, not the unpublished case collection.
for (const file of ["docs/index.html", "圖解筆記3-4整合/golang-complete-visual-course.html"]) {
  if (!existsSync(file)) continue; // Missing files are already reported above.
  const html = readFileSync(file, "utf8");
  const title = html.match(/<section id="examples-200">[\s\S]*?<h2>Note 3 合併：([^<]+)<\/h2>/)?.[1];
  const cards = [...html.matchAll(/<a class="jump-card"[^>]*href="#([^"]+)"[^>]*>[\s\S]*?<strong>([^<]+)<\/strong>[\s\S]*?<\/a>/g)];
  const label = cards.find(([, id]) => id === "examples-200")?.[2];
  if (cards.length !== 8 || cards.some(([, id]) => !html.includes(`id="${id}"`))) {
    missing.push(`${file}: project jump cards must be native links to sections`);
  }
  if (title !== "200 個常用語法範例" || label !== title ||
      /200 常用案例|40 個真實工程案例/.test(html)) {
    missing.push(`${file}: the examples navigation must describe the published snippet library`);
  }
}

const microservice = existsSync("docs/golang-microservice-tutorial.html")
  ? readFileSync("docs/golang-microservice-tutorial.html", "utf8") : "";
const compactSteps = microservice.match(/<ol class="request-steps"[^>]*>([\s\S]*?)<\/ol>/)?.[1] ?? "";
const steps = Array.from(compactSteps.matchAll(/<li><strong>\d+\. ([^<]+)<\/strong>/g), ([, title]) => title);
if (steps.join(" → ") !== "Client → HTTP Handler → Service Layer → Repository") {
  missing.push("microservice compact architecture is missing the ordered request path");
}

const contractScripts = readdirSync("scripts")
  .filter((file) => /^check-.*-contract\.mjs$/.test(file))
  .sort();
if (contractScripts.length !== 58) {
  missing.push(`expected 58 root contract checker scripts, found ${contractScripts.length}`);
}

if (missing.length > 0) {
  console.error("docs publishing contract check failed:");
  for (const item of missing) console.error(`- ${item}`);
  process.exit(1);
}

execFileSync("node", ["scripts/fix-docs-index-links.mjs", "--check"], { stdio: "inherit" });
execFileSync("node", ["scripts/check-html-home-links.mjs"], { stdio: "inherit" });

console.log(JSON.stringify({
  status: "ok",
  contract: "docs publishing",
  rootContractCheckers: contractScripts.length,
  files: files.length,
}, null, 2));
