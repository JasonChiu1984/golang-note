#!/usr/bin/env node
import { readFileSync } from "node:fs";
import assert from "node:assert/strict";

const read = file => readFileSync(file, "utf8");
const docs = read("chapters/06-concurrency.md");
const cheatsheet = read("Cheatsheet/cheatsheet-advanced.md");
const section = docs.match(/^### Go 1\.25\+ 的 container-aware `GOMAXPROCS`\n([\s\S]*?)(?=^## )/m)?.[1] ?? "";

assert.match(section, /CPU limit（quota）[^\n]+不是 Kubernetes 的 CPU request/);
assert.match(section, /go 1\.24[^\n]+containermaxprocs=0[^\n]+updatemaxprocs=0[^\n]+換新版編譯器/);
assert.match(section, /runtime\.SetDefaultGOMAXPROCS\(\)[^\n]+`GODEBUG` 的開關仍適用/);
assert.match(section, /只顯示編譯期相容設定，不會量到容器 CPU quota/);
assert.match(cheatsheet, /主模組宣告 `go 1\.24` 以下預設停用容器感知與自動更新/);
const rows = ["go.mod", "production-api-worker/go.mod", "examples/go127/go.mod"];
for (const path of rows) {
  const version = read(path).match(/^go (\S+)$/m)?.[1];
  assert.ok(version && section.includes(`\`go ${version}\``), `review displayed module version for ${path}`);
}
console.log("GOMAXPROCS docs distinguish toolchain, language baseline, runtime configuration and deployment quota");
