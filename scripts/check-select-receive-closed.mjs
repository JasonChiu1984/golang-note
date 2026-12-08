#!/usr/bin/env node
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

for (const page of [
  "docs/index.html",
  "圖解筆記3-4整合/index.html",
  "圖解筆記3-4整合/golang-complete-visual-course.html",
  "圖解筆記3/golang-visual-course.html"
]) {
  const html = readFileSync(new URL("../" + page, import.meta.url), "utf8");
  const snippets = (html.match(/`select\s*\{[^`\n]*?fmt\.Println[^`\n]*?`/g) ?? []);
  const nonblocking = snippets.filter(s => s.includes('fmt.Println("not ready")'));
  const withContext = snippets.filter(s => s.includes("case <-ctx.Done():"));
  assert.equal(nonblocking.length, 1, page);
  assert.equal(withContext.length, 1, page);
  for (const code of [...nonblocking, ...withContext]) {
    assert.match(code, /case v, ok := <-ch:\\n\\tif !ok \{\\n\\t\\tfmt\.Println\("closed"\)\\n\\t\\t(?:break|return)\\n\\t\}\\n\\tfmt\.Println\(v\)/, page);
  }
}
console.log("Select receive examples distinguish empty, closed and delivered zero values.");
