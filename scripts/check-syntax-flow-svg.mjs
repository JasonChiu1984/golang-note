#!/usr/bin/env node
import { readFileSync } from "node:fs";

const targets = [
  "docs/golang-syntax-application-svg.html",
  "圖解筆記3-4整合/golang-syntax-application-svg.html",
];

const expectedKeys = [
  "package",
  "import",
  "const",
  "var",
  "type",
  "func",
  "if",
  "else",
  "switch",
  "case",
  "default",
  "for",
  "range",
  "break",
  "continue",
  "fallthrough",
  "goto",
  "defer",
  "return",
  "interface",
  "struct",
  "map",
  "chan",
  "go",
  "select",
];

const requiredTerms = [
  "標準程式流程圖符號",
  "Start/End",
  "Process",
  "Decision",
  "Input/Output",
  "appendSvgMetadata",
  "drawFlowNode",
  "svgParallelogram",
  "svgDiamond",
  "aria-labelledby",
];

function countMatches(source, pattern) {
  return [...source.matchAll(pattern)].length;
}

function fail(file, message) {
  throw new Error(`${file}: ${message}`);
}

const retryEdges = [
  "limit-valid->invalid:是",
  "limit-valid->call:否",
  "call->ok:",
  "ok->nil:成功",
  "ok->limit-hit:失敗",
  "limit-hit->error:已達",
  "limit-hit->wait:失敗且未達上限",
  "wait->call:次數 +1",
];
const rangeEdges = [
  "enter->next:",
  "next->process:有值（含零值）",
  "process->next:再取下一筆",
  "next->exit:集合取完／通道關閉且排空",
  "next->wait:通道暫無值／nil",
  "wait->next:非 nil 可接收或關閉",
];
let retryReference;
let rangeReference;
for (const file of targets) {
  const html = readFileSync(file, "utf8");
  for (const term of requiredTerms) {
    if (!html.includes(term)) fail(file, `missing required term: ${term}`);
  }

  const flowCount = countMatches(html, /^\s*key: "/gm);
  const blueprintCount = countMatches(html, /^\s*flowTitle: "/gm);
  if (flowCount !== expectedKeys.length) {
    fail(file, `expected ${expectedKeys.length} syntax flow entries, got ${flowCount}`);
  }
  if (blueprintCount !== expectedKeys.length) {
    fail(file, `expected ${expectedKeys.length} flow blueprints, got ${blueprintCount}`);
  }

  for (const key of expectedKeys) {
    if (!html.includes(`key: "${key}"`)) fail(file, `missing syntax flow key: ${key}`);
    if (!html.includes(`${key}：`)) fail(file, `missing blueprint title for: ${key}`);
  }

  if (!html.includes("const nodes = flowSource.flowNodes")) {
    fail(file, "dynamic renderer is not using blueprint flow nodes");
  }
  const retry = html.match(/    const loopFlows = \{\n      for: \{\n([\s\S]*?)\n      \},/);
  if (!retry) fail(file, "retry diagram must use explicit paths");
  const retrySource = retry[1];
  if (retryReference !== undefined && retryReference !== retrySource) {
    fail(file, "retry desktop, compact and accessible text must match across mirrors");
  }
  retryReference = retrySource;
  const edgeBlock = retrySource.split("edges: [")[1];
  if (edgeBlock === undefined) fail(file, "retry diagram is missing its edge list");
  const endpoints = [...edgeBlock.matchAll(/\["([^"]+)","([^"]+)","M[^"]+"(?:,"([^"]+)"[^\]]*)?\]/g)]
    .map(([, from, to, label]) => `${from}->${to}:${label ?? ""}`);
  if (endpoints.join("|") !== retryEdges.join("|")) {
    fail(file, "retry edges must distinguish validation, success, exhausted attempts and backoff");
  }

  const rangeSource = html.match(/    const loopFlows = \{[\s\S]*?      range: \{\n([\s\S]*?)\n      \},/)?.[1];
  if (!rangeSource || (rangeReference !== undefined && rangeReference !== rangeSource)) {
    fail(file, "range desktop, compact and accessible text must match across mirrors");
  }
  rangeReference = rangeSource;
  const rangeEndpoints = [...rangeSource.split("edges: [")[1].matchAll(/\["([^"]+)", "([^"]+)", "M[^"]+"(?:, "([^"]+)"[^\]]*)?\]/g)]
    .map(([, from, to, label]) => `${from}->${to}:${label ?? ""}`);
  if (rangeEndpoints.join("|") !== rangeEdges.join("|")) {
    fail(file, "range must distinguish value, completion, and blocking");
  }

  if (html.includes("城市路線圖風格")) {
    fail(file, "old city-route wording should not remain in the flowchart section");
  }
}

console.log(`syntax flow SVG check passed: ${targets.length} files, ${expectedKeys.length} flows each`);
