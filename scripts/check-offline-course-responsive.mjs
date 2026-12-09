#!/usr/bin/env node
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const page = "圖解筆記3-4整合/index.html";
const html = readFileSync(new URL("../" + page, import.meta.url), "utf8");
assert.match(html, /\.syntax-grid,[^{}]+\{\s*grid-template-columns: repeat\(2, minmax\(0, 1fr\)\);/);
assert.match(html, /\.syntax-grid,[^{}]+\{\s*grid-template-columns: minmax\(0, 1fr\);/);
assert.match(html, /\.search-input \{ min-width: 0; width: 100%; \}/);
assert.match(html, /th, td \{ overflow-wrap: anywhere; \}/);
assert.doesNotMatch(html, /(?:html|body)\s*\{[^}]*overflow-x\s*:\s*hidden/);
console.log("Offline course grids shrink without clipping page overflow.");
