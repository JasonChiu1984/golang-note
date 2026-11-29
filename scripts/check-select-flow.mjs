#!/usr/bin/env node
import { readFileSync } from "node:fs";
import assert from "node:assert/strict";

const chapter = readFileSync("chapters/06-concurrency.md", "utf8");
const section = chapter.match(/^## select\n([\s\S]*?)(?=^## )/m)?.[1] ?? "";
const go = section.match(/```go\n([\s\S]*?)\n```/)?.[1] ?? "";
const graph = section.match(/```mermaid\n([\s\S]*?)\n```/)?.[1] ?? "";
assert.match(go, /case <-ctx\.Done\(\):\s+return ctx\.Err\(\)/);
assert.match(go, /case job, ok := <-jobs:\s+if !ok \{\s+return errJobsClosed\s+\}\s+handle\(job\)\s+return nil/);
const edges = [...graph.matchAll(/^\s*([A-Z])(?:[\[{][^\n]+?[\]}])?\s*-->\|([^|\n]+)\|\s*([A-Z])[\[{]"([^"\n]+)"[\]}]$/gm)];
assert.deepEqual(edges.map(([, from, via, to, text]) => [from, via, to, text]), [
  ["A", "取消", "B", "取消錯誤"],
  ["A", "接收", "C", "ok？"],
  ["C", "是", "D", "處理"],
  ["C", "否", "E", "已關閉"],
]);
assert.match(section, /同時就緒[^\n]+不會優先/);
const stop = chapter.match(/^### Done Channel Pattern\n([\s\S]*?)(?=^### )/m)?.[1] ?? "";
assert.match(stop, /case result, ok := <-work:\s+if !ok \{\s+return[^\n]*\s+\}\s+process\(result\)/);
const fanIn = chapter.match(/^### Fan-out \/ Fan-in\n([\s\S]*?)(?=^### )/m)?.[1] ?? "";
const fanGraph = fanIn.match(/```mermaid\n([\s\S]*?)\n```/)?.[1] ?? "";
assert.match(fanGraph, /^flowchart TD\n/);
assert.deepEqual([...fanGraph.matchAll(/^\s*([A-Z0-9]+)(?:\["[^"\n]+"\])? --> ([A-Z0-9]+)/gm)].map(([, from, to]) => from + ":" + to), [
  "SRC:W1", "SRC:W2", "SRC:W3", "W1:MERGE", "W2:MERGE", "W3:MERGE", "MERGE:OUT",
]);
assert.match(fanIn, /defer close\(out\)\s+worker\(id, in, out\)/);
assert.match(fanIn, /必須讀到輸出關閉/);
assert.match(fanIn, /可能等待輸入或輸出的每一層都能退出/);
assert.match(fanIn, /唯一的關閉者等轉送者結束後關閉/);
console.log("select flow: cancellation, valid work and closed-channel routes agree");
