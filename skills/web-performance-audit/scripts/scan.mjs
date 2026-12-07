#!/usr/bin/env node
// Scans a web app's source for common speed problems a script can see. Prints each finding with file, line and
// evidence as JSON on stdout, and a summary on stderr. Findings are leads to confirm by reading the code, not
// verdicts. No dependencies.
//
// Each finding names its fix by number in references/fixes.md.
//
//   node scan.mjs <repo-root>
import { readdirSync, readFileSync, statSync, existsSync } from "node:fs";
import { extname, join, relative } from "node:path";
import { spawnSync } from "node:child_process";

const root = process.argv[2];
if (!root || !existsSync(root)) {
  console.error("Usage: node scan.mjs <repo-root>");
  process.exit(2);
}
const MIN_IMAGE_BYTES = 100 * 1024;

// Build output, dependencies, and tests and fixtures: users never load them, and fixtures plant problems on purpose
const SKIP = new Set(["node_modules", ".git", "dist", "build", ".next", ".nuxt", ".svelte-kit", "out", "coverage",
  "vendor", ".turbo", ".vercel", ".web-performance-audit", "__pycache__", ".venv", "venv", "test", "tests", "__tests__",
  "spec", "e2e", "testdata", "fixtures", "__fixtures__", "evals"]);
const IMAGES = new Set([".png", ".jpg", ".jpeg", ".gif", ".bmp"]);
const JS = new Set([".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".vue", ".svelte", ".astro"]);
// Pages and the server-side templates that render them (Go, Jinja, Twig, Nunjucks)
const MARKUP = new Set([".html", ".htm", ".jsx", ".tsx", ".vue", ".svelte", ".astro", ".ejs", ".hbs", ".erb",
  ".liquid", ".templ", ".tmpl", ".gohtml", ".jinja", ".j2", ".twig", ".njk"]);
const BACKEND = new Set([...JS, ".py", ".rb", ".php", ".go"]);
const CODE = new Set([...MARKUP, ...BACKEND, ".sql"]);

// Checks that need one line only: `match` finds the pattern, `unless` rules it out on the same line, or on the line
// and the next two (the call's options) when `near` is set
const LINE_RULES = [
  { fix: 5, exts: MARKUP, match: /<script\b[^>]*\bsrc=["']?(https?:)?\/\//i,
    unless: /\b(async|defer)\b|type=["']module["']/i },
  { fix: 8, exts: MARKUP, match: /fonts\.(googleapis|gstatic)\.com/ },
  { fix: 20, exts: BACKEND, match: /\bfetch\s*\(\s*[`'"]https?:\/\//, unless: /signal|timeout/i, near: true },
  { fix: 20, exts: BACKEND, match: /\baxios(\.(get|post|put|patch|delete|request))?\s*\(/, unless: /timeout/i,
    near: true },
  { fix: 20, exts: BACKEND, match: /\brequests\.(get|post|put|patch|delete)\s*\(/, unless: /timeout\s*=/,
    near: true },
  { fix: 27, exts: CODE, match: /\bselect\s+\*\s+from\b|\.select\(\s*['"]\*['"]\s*\)/i },
];

const LOOP_JS = /^\s*(for|while)\b|\.(forEach|map)\s*\(/;
const LOOP_PY = /^\s*(async\s+)?(for|while)\b.*:\s*(#.*)?$/;
const QUERY = new RegExp(String.raw`await\s+[\w.]*(prisma|db|knex|sequelize|mongoose|supabase|pool|client|sql|query`
  + String.raw`|repository|repo|model|Model)\b[\w.]*\.(find\w*|query|select|get\w*|fetch\w*|where|first|all|count`
  + String.raw`|aggregate)\s*\(|\.objects\.(get|filter)\(|\bawait\s+sql` + "`");
const STRING = /(["'`])(?:\\.|(?!\1).)*\1/g; // brackets inside strings don't open or close blocks
const AWAITED_CALL = /const\s+(\w+)\s*=\s*await\s+(fetch|axios|\w+\.(get|find\w*|query))\b/;

const findings = [];
const add = (fix, file, line, evidence) =>
  findings.push({ fix, file: relative(root, file), line, evidence: evidence.trim().slice(0, 160) });

// In a git repo, the files git tracks or would track, so build output and ignored folders stay out; else a walk
function listFiles(dir) {
  const files = [];
  const push = (path, size) => files.push({ path, ext: extname(path).toLowerCase(), size });
  const git = spawnSync("git", ["-C", dir, "ls-files", "-co", "--exclude-standard"],
    { encoding: "utf8", maxBuffer: 1 << 28 });
  if (git.status === 0 && git.stdout.trim()) {
    for (const rel of git.stdout.split("\n").filter(Boolean)) {
      if (rel.split("/").some((part) => SKIP.has(part))) continue;
      const st = statSync(join(dir, rel), { throwIfNoEntry: false });
      if (st?.isFile()) push(join(dir, rel), st.size);
    }
    return files;
  }
  (function walk(d) {
    for (const name of readdirSync(d)) {
      if (SKIP.has(name)) continue;
      const p = join(d, name);
      const st = statSync(p, { throwIfNoEntry: false });
      if (st?.isDirectory() && !name.startsWith(".")) walk(p);
      else if (st?.isFile()) push(p, st.size);
    }
  })(dir);
  return files;
}

// Line-by-line checks for one source file
function checkSource({ path, ext, text }) {
  const lines = text.split("\n");
  const debounced = /debounce|throttle/i.test(text);
  const loops = []; // the depth (braces) or indent (Python) each open loop started at, for fix 23
  let depth = 0;

  lines.forEach((line, i) => {
    const n = i + 1;
    const near = lines.slice(i, i + 3).join(" ");

    for (const rule of LINE_RULES) {
      if (rule.exts.has(ext) && rule.match.test(line) && !rule.unless?.test(rule.near ? near : line)) {
        add(rule.fix, path, n, line);
      }
    }

    // Images without lazy loading (fix 13). Never lazy-load the LCP image, so confirm which is above the fold.
    const tag = MARKUP.has(ext) && /<img\b/i.test(line) && /<img\b[^>]*>?/i.exec(lines.slice(i, i + 4).join(" "))[0];
    if (tag && !/loading=|priority|fetchpriority/i.test(tag)) add(13, path, n, line);

    if (!JS.has(ext) && ext !== ".py") return;

    // A request on every keystroke (fix 10)
    if (!debounced && /on(Change|Input|KeyUp|KeyDown)\s*=|addEventListener\(\s*['"](input|keyup|keydown)/.test(line)
      && /fetch\(|axios|useQuery|\.get\(/.test(near)) add(10, path, n, line);

    // Two awaited calls in a row where the second doesn't use the first (fix 21)
    const a = AWAITED_CALL.exec(line);
    const b = lines[i + 1] && AWAITED_CALL.exec(lines[i + 1]);
    if (a && b && !new RegExp(`\\b${a[1]}\\b`).test(lines[i + 1].split("=").slice(1).join("="))) {
      add(21, path, n, `${line.trim()} / ${lines[i + 1].trim()}`);
    }

    // Database calls inside loops (fix 23). A JavaScript loop ends when the brace depth falls back to where it
    // started; a Python loop ends at the first line indented no deeper than its header.
    if (ext === ".py") {
      const indent = line.search(/\S/);
      if (indent >= 0) while (loops.length && indent <= loops.at(-1)) loops.pop();
      if (loops.length && QUERY.test(line)) add(23, path, n, line);
      if (LOOP_PY.test(line)) loops.push(indent);
    } else {
      if (LOOP_JS.test(line)) loops.push(depth);
      if (loops.length && QUERY.test(line)) add(23, path, n, line);
      const code = line.replace(STRING, "");
      depth += (code.match(/[{(]/g) ?? []).length - (code.match(/[})]/g) ?? []).length;
      // `for (…)` with no brace and no `;` has its body on the next line
      const bodyNext = /^\s*(for|while)\b/.test(code) && !/[{;]\s*$/.test(code);
      while (!bodyNext && loops.length && depth <= loops.at(-1)) loops.pop();
    }
  });
}

const files = listFiles(root);
for (const f of files) {
  if (IMAGES.has(f.ext) && f.size > MIN_IMAGE_BYTES) {
    add(1, f.path, 0, `${f.ext.slice(1)} file, ${Math.round(f.size / 1024)} KB`);
  }
}
const sources = files.filter((f) => CODE.has(f.ext) && f.size < 2_000_000)
  .map((f) => ({ ...f, text: readFileSync(f.path, "utf8") }));
sources.forEach(checkSource);

const summary = {};
for (const f of findings) summary[f.fix] = (summary[f.fix] ?? 0) + 1;
findings.sort((a, b) => a.fix - b.fix || a.file.localeCompare(b.file) || a.line - b.line);
console.log(JSON.stringify({ root: relative(process.cwd(), root) || ".", scanned: sources.length, files: files.length,
  summary, findings }, null, 2));
console.error(`web-performance-audit scan: ${sources.length} source files, ${findings.length} leads`);
for (const [fix, count] of Object.entries(summary)) console.error(`  fix ${fix}: ${count}`);
console.error("Leads, not verdicts: open each file and confirm before it goes in the report.");
