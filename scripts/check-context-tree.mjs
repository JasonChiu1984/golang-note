#!/usr/bin/env node
import { readFileSync } from "node:fs";
import assert from "node:assert/strict";

const chapter = readFileSync("chapters/06-concurrency.md", "utf8");
const section = chapter.match(/^### Context Tree[^\n]*\n([\s\S]*?)(?=^### )/m)?.[1] ?? "";
const diagram = section.match(/```mermaid\n([\s\S]*?)\n```/)?.[1] ?? "";
const edges = [...diagram.matchAll(/^\s*([A-Z])(?:\["[^"\n]+"\])?\s*-->\s*([A-Z])\["([^"\n]+)"\]$/gm)];
assert.deepEqual(edges.map(([, parent, child]) => parent + child), ["AB", "BC", "CD", "DE"]);
for (const [, parent, child, label] of edges) {
  assert.ok(label.startsWith(child + "："), `child label should name ${child}`);
  assert.ok(label.endsWith("(" + parent + ")"), `constructor label should name parent ${parent}`);
}
for (const conclusion of [
  /B 逾時[^\n]+C、D、E[^\n]+A 不受影響/,
  /先手動取消 D[^\n]+D 與其子層 E[^\n]+A、B、C 不受影響/,
  /E 要求較晚的期限[^\n]+不能延長 B 的期限/,
  /WithoutCancel[^\n]+保留父層的值[^\n]+不繼承期限或取消訊號/,
]) {
  assert.match(section, conclusion);
}

console.log("context tree: diagram edges, constructor arguments and cancellation notes agree");

const pages = [
  "docs/index.html",
  "圖解筆記3-4整合/golang-complete-visual-course.html",
  "圖解筆記3-4整合/index.html",
];
for (const page of pages) {
  const html = readFileSync(page, "utf8");
  assert.doesNotMatch(html, /\bctx,\s*_\s*:=\s*context\.WithCancel\(parent\)/, page);
  assert.equal(
    html.split("func RunCase${caseID}(parent context.Context) (context.Context, context.CancelFunc) {\\n\\treturn context.WithCancel(parent)\\n}").length,
    2, page,
  );
  assert.match(html, /呼叫端使用完 child 後應呼叫 cancel\(\)/, page);
}
console.log("context cancellation ownership: public case and both offline copies agree");
