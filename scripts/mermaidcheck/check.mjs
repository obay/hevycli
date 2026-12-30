// Checks that every Mermaid diagram in the given Markdown files parses:
//
//   node scripts/mermaidcheck/check.mjs README.md docs/architecture.md
//
// It reads the diagrams with the library that GitHub draws them with, though
// maybe in another version, and it does not draw them.
import { readFileSync } from "node:fs";
import { JSDOM } from "jsdom";

const files = process.argv.slice(2);
if (files.length === 0) {
  console.error("usage: node check.mjs file.md ...");
  process.exit(2);
}

// Mermaid cleans the labels with the document of a browser.
const { window } = new JSDOM("");
globalThis.window = window;
globalThis.document = window.document;
const { default: mermaid } = await import("mermaid");
mermaid.initialize({ startOnLoad: false });

// diagrams returns the Mermaid blocks in text, each with the line it starts on.
// A block may be inside a list or a quote. A block that another code block
// quotes is not a diagram.
function diagrams(text) {
  const found = [];
  let block = null;
  text.split(/\r?\n/).forEach((line, i) => {
    const [, prefix, fence, info] = line.match(/^([\s>]*)(`{3,}|~{3,})?(.*)$/);
    if (block === null) {
      if (fence) {
        block = { line: i + 1, prefix, fence, closed: false, lines: [] };
        if (/^\s*mermaid\b/i.test(info)) found.push(block);
      }
    } else if (fence?.startsWith(block.fence) && info.trim() === "") {
      block.closed = true;
      block = null;
    } else {
      block.lines.push(line.startsWith(block.prefix) ? line.slice(block.prefix.length) : line);
    }
  });
  return found;
}

let count = 0;
let failed = false;
function report(file, line, problem) {
  console.error(`${file}:${line}: ${problem}`);
  failed = true;
}

for (const file of files) {
  for (const { line, closed, lines } of diagrams(readFileSync(file, "utf8"))) {
    count++;
    if (!closed) {
      report(file, line, "Mermaid diagram is not closed");
      continue;
    }
    try {
      await mermaid.parse(lines.join("\n"));
    } catch (err) {
      report(file, line, `Mermaid diagram does not parse: ${err.message}`);
    }
  }
}

if (failed) process.exit(1);
console.log(`mermaidcheck: ${count} diagrams parse`);
