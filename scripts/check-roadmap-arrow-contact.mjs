#!/usr/bin/env node
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const pages = [
  "docs/index.html",
  "圖解筆記3-4整合/index.html",
  "圖解筆記3-4整合/golang-complete-visual-course.html"
];
for (const page of pages) {
  const html = readFileSync(new URL("../" + page, import.meta.url), "utf8");
  const svg = html.match(/<section id="roadmap">[\s\S]*?(<svg[\s\S]*?<\/svg>)/)?.[1];
  assert.ok(svg, page);
  assert.match(svg, /<marker id="arrow"[^>]*refX="12" refY="6"[^>]*>\s*<path d="M 0 0 L 12 6 L 0 12 z"/, page);
  const lines = svg.match(/<g class="flow-line" marker-end="url\(#arrow\)">([\s\S]*?)<\/g>/)?.[1];
  assert.ok(lines, page);
  const edges = [...lines.matchAll(/<path d="M(\d+) (\d+) H(\d+)">/g)].map(m => m.slice(1).map(Number));
  const boxes = [...svg.matchAll(/<rect x="(\d+)" y="(\d+)" width="(\d+)" height="(\d+)"/g)].map(m => m.slice(1).map(Number));
  assert.equal(edges.length, 4, page);
  assert.equal(boxes.length, 6, page);
  edges.forEach(([from, y, to], i) => {
    const [sx, sy, sw, sh] = boxes[i];
    const [tx, ty, , th] = boxes[i + 1];
    assert.equal(from, sx + sw, `${page}: edge ${i + 1} starts on source outline`);
    assert.equal(to, tx, `${page}: edge ${i + 1} ends on target outline`);
    assert.equal(y, sy + sh / 2, page);
    assert.equal(y, ty + th / 2, page);
  });
  const branch = lines.match(/<path d="M(\d+) (\d+) V(\d+)">/);
  assert.ok(branch, page);
  const [bx, by, bw] = boxes.at(-1);
  assert.equal(Number(branch[1]), bx + bw / 2, page);
  assert.equal(Number(branch[3]), by, page);
}
console.log("All roadmap arrows contact their destination outlines in the three course copies.");
