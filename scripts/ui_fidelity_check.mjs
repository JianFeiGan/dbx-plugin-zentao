// 用一段真实禅道 HTML（测试单描述 / Bug 复现步骤）核对清洗的保真度：
// 编辑档往返后 class / href / style 是否还在，展示档是否只丢 style，危险内容是否为 0。
//
// 用法：node scripts/ui_fidelity_check.mjs <html-file>
// 示例：node scripts/ui_fidelity_check.mjs /tmp/desc_16253.html
import { parseHTML } from "linkedom";
import { readFileSync } from "node:fs";

const file = process.argv[2];
if (!file) {
  console.error("用法: node scripts/ui_fidelity_check.mjs <html-file>");
  process.exit(2);
}

const { window } = parseHTML("<!doctype html><html><body></body></html>");
const app = readFileSync(new URL("../ui/app.js", import.meta.url), "utf8");
const api = new Function("document", "Node", "DOMParser",
  `${app.slice(app.indexOf("function el(tag"), app.indexOf("// 该实例的「操作系统」"))};
   return { sanitizeHtml, normalizeRich };`,
)(window.document, window.Node, window.DOMParser);

const html = readFileSync(file, "utf8");

function stats(markup) {
  const { document } = parseHTML("<!doctype html><body><div id=r></div></body>");
  const root = document.getElementById("r");
  root.innerHTML = markup;
  const tags = {}, attrs = {};
  for (const node of root.querySelectorAll("*")) {
    const tag = node.tagName.toLowerCase();
    tags[tag] = (tags[tag] || 0) + 1;
    for (const attr of node.attributes) attrs[attr.name] = (attrs[attr.name] || 0) + 1;
  }
  return { tags, attrs };
}

const before = stats(html);
const display = api.sanitizeHtml(html);
const editor = api.normalizeRich(html);
const afterDisplay = stats(display);
const afterEditor = stats(editor);

const kept = ["class", "href", "src", "colspan", "rowspan", "start"];
console.log("属性        原文  展示档  编辑档");
for (const name of kept) {
  const b = before.attrs[name] || 0;
  if (!b) continue;
  console.log(`${name.padEnd(11)} ${String(b).padStart(4)} ${String(afterDisplay.attrs[name] || 0).padStart(7)} ${String(afterEditor.attrs[name] || 0).padStart(8)}`);
}
console.log(`style        ${String(before.attrs.style || 0).padStart(4)} ${String(afterDisplay.attrs.style || 0).padStart(7)} ${String(afterEditor.attrs.style || 0).padStart(8)}   （展示档故意丢弃）`);

const dropped = kept.filter((name) => (before.attrs[name] || 0) > (afterEditor.attrs[name] || 0));
const dangerous = /<script|onerror=|onclick=|javascript:/i.test(display + editor);
console.log(`\n编辑档丢失的属性: ${dropped.length ? dropped.join(", ") : "无"}`);
console.log(`展示档 style 残留: ${afterDisplay.attrs.style || 0}`);
console.log(`危险内容残留: ${dangerous ? "有！" : "无"}`);
console.log(`字节: 原文 ${html.length} → 展示 ${display.length} → 编辑 ${editor.length}`);

const ok = !dropped.length && !dangerous && !(afterDisplay.attrs.style > 0);
console.log(ok ? "\nFIDELITY OK" : "\nFIDELITY FAILED");
process.exit(ok ? 0 : 1);
