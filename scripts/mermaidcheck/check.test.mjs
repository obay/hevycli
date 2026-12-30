import { test } from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const script = join(import.meta.dirname, "check.mjs");

// check runs the program on one document with this text.
function check(t, text) {
  const dir = mkdtempSync(join(tmpdir(), "mermaidcheck-"));
  t.after(() => rmSync(dir, { recursive: true }));
  writeFileSync(join(dir, "a.md"), text);
  const { status, stdout, stderr } = spawnSync(process.execPath, [script, "a.md"], { cwd: dir, encoding: "utf8" });
  return { status, stdout, stderr };
}

const good = "```mermaid\nflowchart LR\n  A --> B\n```\n";
const bad = "```mermaid\nflowchart LR\n  A[one (two)] --> B\n```\n";

test("diagrams that parse", (t) => {
  const got = check(t, `# A\n\n${good}\n${good}`);
  assert.equal(got.stderr, "");
  assert.equal(got.stdout, "mermaidcheck: 2 diagrams parse\n");
  assert.equal(got.status, 0);
});

test("a diagram that does not parse is named by file and line", (t) => {
  const got = check(t, `# A\n\n${good}\n${bad}`);
  assert.match(got.stderr, /^a\.md:8: Mermaid diagram does not parse: /);
  assert.equal(got.status, 1);
});

test("a broken diagram in a list or a quote is found", (t) => {
  for (const prefix of ["  ", "> "]) {
    const got = check(t, bad.replace(/^(?=.)/gm, prefix));
    assert.match(got.stderr, /^a\.md:1: /);
    assert.equal(got.status, 1);
  }
});

test("a diagram that is never closed is an error", (t) => {
  const got = check(t, "# A\n\n```mermaid\nflowchart LR\n  A --> B\n");
  assert.match(got.stderr, /^a\.md:3: .*not closed/);
  assert.equal(got.status, 1);
});

test("other code blocks are not checked, also when they quote a diagram", (t) => {
  const got = check(t, "```text\nA --> \n```\n\n````markdown\n" + bad + "````\n");
  assert.equal(got.stdout, "mermaidcheck: 0 diagrams parse\n");
  assert.equal(got.status, 0);
});

test("a call without documents is an error", () => {
  const got = spawnSync(process.execPath, [script], { encoding: "utf8" });
  assert.equal(got.status, 2);
});
