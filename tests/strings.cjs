// Every text needs both languages, and every key in use needs a text.
const assert = require("node:assert/strict");
const { readFileSync, readdirSync } = require("node:fs");
const { join } = require("node:path");
const vm = require("node:vm");

const root = join(__dirname, "..");
const read = (file) => readFileSync(join(root, file), "utf8");
const { words, eventNames, errors } = vm.runInNewContext(
  read("ui/strings.js") + ";({ words, eventNames, errors })",
);

const marks = (value) => (value.match(/\{\d+\}/g) || []).sort().join();
const ending = (value) => value.match(/[.…]$/)?.[0];
for (const [group, table] of Object.entries({ words, eventNames, errors })) {
  for (const [key, pair] of Object.entries(table)) {
    const where = `${group}.${key}`;
    assert.equal(pair.length, 2, `${where} needs Spanish and English`);
    assert(pair.every((v) => typeof v === "string" && v === v.trim() && v), `${where} has an empty text`);
    assert.equal(marks(pair[0]), marks(pair[1]), `${where} has different placeholders`);
    assert.equal(ending(pair[0]), ending(pair[1]), `${where} ends differently`);
  }
}

const app = read("ui/app.js") + "\n" + read("ui/vision.js");
const direct = [...app.matchAll(/\b(?:t|text|group|status)\(\s*"(\w+)"/g)].map((m) => m[1]);
const buttons = [...app.matchAll(/\b(?:btn|iconBtn)\(\s*"[\w-]+",\s*"(\w+)"/g)].map((m) => m[1]);
for (const key of [...direct, ...buttons]) assert(words[key], `app.js uses missing text ${key}`);
for (const key of Object.keys(words)) {
  // Client instructions are looked up as t(mode + "First").
  if (/^(t3|codex|claude|mcp)(First|Second)$/.test(key)) continue;
  assert(new RegExp(`["\\s{]${key}["\\s,}]`).test(app), `words.${key} is never used`);
}

const go = readdirSync(root).filter((f) => f.endsWith(".go") && !f.endsWith("_test.go")).map(read).join("\n");
const kinds = [...go.matchAll(/h\.(?:log|end|stop)\("(\w+)"/g), ...go.matchAll(/h\.suspend\(.*"(\w+)", "(\w+)"\)/g)]
  .flatMap((m) => m.slice(1).filter(Boolean));
assert(kinds.length > 20);
for (const kind of kinds) assert(eventNames[kind], `Activity has no name for ${kind}`);

console.log(`${Object.keys({ ...words }).length} texts, ${Object.keys(eventNames).length} events and ${
  Object.keys(errors).length
} errors in Spanish and English.`);
