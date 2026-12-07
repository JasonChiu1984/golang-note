#!/usr/bin/env node
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const cross = "CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go test -c -o compute-linux-arm64.test ./internal/compute";
for (const page of ["golang-assembly-tutorial.html", "golang-assembly-microservice.html"]) {
  const html = readFileSync(new URL("../docs/" + page, import.meta.url), "utf8");
  const commands = html.match(/GOARCH=(?:amd64|arm64)\s+go test[^<\n`]+/g) ?? [];
  assert(commands.length > 0 && commands.every(command => command.includes("go test -c ")), page + ": cross-testing commands must compile without running");
  assert(html.includes(cross), page + ": explicit Linux/ARM64 test-binary command");
  assert.match(html, /原生 ARM64 runner.{0,40}go test \.\/\.\.\. -count=1/, page + ": target-native test");
  assert(html.includes("exec format error"), page + ": distinguish platform execution errors");
}
console.log("Assembly platform instructions passed: cross-build and target-native tests are distinct.");
