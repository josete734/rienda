// Check the links and code fences used in our English and Spanish guides offline.
const assert = require("node:assert/strict");
const { readFileSync, readdirSync, statSync } = require("node:fs");
const path = require("node:path");

const root = path.join(__dirname, "..");
const read = (file) => readFileSync(path.join(root, file), "utf8");
const pages = ["", "docs"].flatMap((dir) =>
  readdirSync(path.join(root, dir)).filter((name) => name.endsWith(".md"))
    .map((name) => path.posix.join(dir, name)));
const downloads = new Set([
  "Rienda-macOS-universal.dmg", "Rienda-Windows-x64.zip", "SHA256SUMS.txt",
  ...["amd64", "arm64"].flatMap((arch) => [".deb", ".tar.gz"].map((ext) => "Rienda-Linux-" + arch + ext)),
]);
const release = "https://github.com/josete734/rienda/releases/latest/download/";

function headings(file) {
  return [...read(file).matchAll(/^#{1,6}\s+(.+)$/gm)].map(([, heading]) =>
    heading.trim().toLowerCase().replace(/[^\p{L}\p{N}\p{M} _-]/gu, "").replaceAll(" ", "-"));
}

let links = 0;
const snippets = new Map();
for (const file of pages) {
  const page = read(file);
  const assets = new Set();
  const markdown = page.replace(/^```\w* *\n[\s\S]*?^``` *$/gm, "");
  for (const [, md, html] of markdown.matchAll(/\]\(([^)\s]+)\)|(?:href|src)="([^"]+)"/g)) {
    const url = md || html;
    if (url.startsWith(release)) {
      const asset = url.slice(release.length);
      assert(downloads.has(asset), file + " links to unknown download " + asset);
      assets.add(asset);
    }
    if (url.startsWith("https://")) continue;
    const [name, fragment] = decodeURIComponent(url).split("#");
    const target = name ? path.posix.join(path.posix.dirname(file), name) : file;
    const where = file + " → " + url;
    assert(!target.startsWith("../") && !path.posix.isAbsolute(name), where);
    assert(statSync(path.join(root, target), { throwIfNoEntry: false })?.isFile(), where);
    if (fragment) assert(headings(target).includes(fragment), where);
    links++;
  }
  if (file.startsWith("README.")) assert.deepEqual(assets, downloads, file + " is missing downloads");

  const blocks = [...page.matchAll(/^```(json|toml)\n([\s\S]*?)^```$/gm)];
  snippets.set(file, blocks.map(([, lang, body]) => lang === "json" ? JSON.parse(body) : body));
}

for (const file of pages) {
  const other = file.endsWith(".es.md") ? file.replace(/\.es\.md$/, ".md") : file.replace(/\.md$/, ".es.md");
  assert(pages.includes(other), "Missing translation for " + file);
  assert.deepEqual(snippets.get(file), snippets.get(other), file + " has different MCP examples");
}

for (const [source, guide] of [["mcp.go", "clients"], ["cmd/rienda-tasks/mcp.go", "tasks"]]) {
  const tools = [...read(source).matchAll(/^\s*(?:tool|taskTool)\("(\w+)"/gm)];
  assert(tools.length, "Empty tool catalog in " + source);
  for (const suffix of [".md", ".es.md"]) {
    const file = "docs/" + guide + suffix;
    const page = read(file);
    for (const [, name] of tools) assert(page.includes("`" + name + "`"), file + " omits " + name);
  }
}
console.log(pages.length + " guides, " + links + " local links, " + downloads.size + " download names and both MCP catalogs checked.");
