#!/usr/bin/env node
// Runs Lighthouse on a simulated slow phone several times for one URL, and prints the median of each number, the
// bytes by type and the top savings Lighthouse estimates with the requests behind them, as JSON. Each full report is
// a few hundred KB; this keeps only what the audit needs. Needs Chrome or Chromium; Lighthouse 13.7.0 comes through
// npx.
//
//   node lighthouse.mjs <url> [runs=3]
import { spawnSync } from "node:child_process";

const LIGHTHOUSE = ["-y", "lighthouse@13.7.0", "--only-categories=performance", "--form-factor=mobile",
  "--throttling-method=simulate", "--output=json", "--output-path=stdout", "--chrome-flags=--headless=new", "--quiet"];

// The rows of an audit's details; newer audits nest tables inside a list
const rows = (d) => (Array.isArray(d?.items) ? d.items.flatMap((i) => (Array.isArray(i?.items) ? rows(i) : [i])) : []);

// The requests an audit blames, largest first: the URL and the time or bytes it would save
function culprits(audit) {
  return rows(audit.details)
    .filter((i) => typeof i.url === "string" && (i.wastedMs > 0 || i.wastedBytes > 0))
    .sort((x, y) => (y.wastedMs ?? 0) - (x.wastedMs ?? 0) || (y.wastedBytes ?? 0) - (x.wastedBytes ?? 0))
    .slice(0, 3)
    .map((i) => ({ url: i.url, ...(i.wastedMs > 0 && { ms: Math.round(i.wastedMs) }),
      ...(i.wastedBytes > 0 && { bytes: Math.round(i.wastedBytes) }) }));
}

// The numbers one report gives; INP needs real taps and clicks, so a page load has none
function summarize(report) {
  if (report.runtimeError) throw new Error(`Lighthouse: ${report.runtimeError.message}`);
  const a = report.audits;
  const ms = (s) => Math.max(s.LCP ?? 0, s.FCP ?? 0, s.TBT ?? 0);
  return {
    lcp_ms: Math.round(a["largest-contentful-paint"].numericValue),
    tbt_ms: Math.round(a["total-blocking-time"].numericValue),
    cls: Number(a["cumulative-layout-shift"].numericValue.toFixed(3)),
    total_bytes: a["total-byte-weight"].numericValue,
    js_bytes: a["resource-summary"]?.details?.items?.find((i) => i.resourceType === "script")?.transferSize ?? null,
    // font, stylesheet, image, script, document and third-party: shows where the bytes go
    bytes_by_type: Object.fromEntries((a["resource-summary"]?.details?.items ?? [])
      .filter((i) => i.resourceType !== "total" && i.transferSize > 0)
      .map((i) => [i.resourceType, i.transferSize])),
    savings: Object.values(a)
      .filter((x) => x.score !== null && x.score < 0.9 && ms(x.metricSavings ?? {}) > 0)
      .sort((x, y) => ms(y.metricSavings) - ms(x.metricSavings))
      .slice(0, 5)
      .map((x) => ({ id: x.id, title: x.title, estimate: x.displayValue ?? "", ...x.metricSavings,
        requests: culprits(x) })),
  };
}

// The lower median, as timing.sh takes it
const median = (values) => [...values].sort((x, y) => x - y)[Math.floor((values.length - 1) / 2)];

// Medians across runs; the bytes by type and the savings come from the run with the median LCP
function combine(runs) {
  const out = { runs: runs.length };
  for (const key of ["lcp_ms", "tbt_ms", "cls", "total_bytes", "js_bytes"]) out[key] = median(runs.map((r) => r[key]));
  const mid = runs.find((r) => r.lcp_ms === out.lcp_ms);
  out.bytes_by_type = mid.bytes_by_type;
  out.savings = mid.savings;
  return out;
}

const [url, runsArg = "3"] = process.argv.slice(2);
const runs = Number(runsArg);
if (!url || !Number.isInteger(runs) || runs < 1) {
  console.error("Usage: node lighthouse.mjs <url> [runs=3]");
  process.exit(2);
}
const results = [];
for (let i = 0; i < runs; i++) {
  const lh = spawnSync("npx", [...LIGHTHOUSE, url], { encoding: "utf8", maxBuffer: 1 << 28 });
  if (lh.status !== 0) {
    console.error(lh.stderr || `Lighthouse exited with ${lh.status}`);
    process.exit(1);
  }
  results.push(summarize(JSON.parse(lh.stdout)));
}
console.log(JSON.stringify(combine(results), null, 2));
