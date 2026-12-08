// 富文本字段（buildRichText）的行为测试，跑在 linkedom 上。
// 运行：npm i linkedom && node scripts/ui_richtext_test.mjs
import { parseHTML } from "linkedom";
import { readFileSync } from "node:fs";

const APP = process.env.APP_JS || new URL("../ui/app.js", import.meta.url).pathname;
const { window } = parseHTML("<!doctype html><html><body></body></html>");
const source = readFileSync(APP, "utf8");
const from = source.indexOf("function el(tag");
const to = source.indexOf("// 该实例的「操作系统」");
if (from < 0 || to < 0) throw new Error("无法从 app.js 切出富文本相关代码段");
const api = new Function(
  "document", "Node", "DOMParser",
  `${source.slice(from, to)}; return { buildRichText, normalizeRich, sanitizeHtml };`,
)(window.document, window.Node, window.DOMParser);

const { document } = window;
let failures = 0;
const check = (name, ok, detail) => {
  if (ok) {
    console.log(`ok   ${name}`);
    return;
  }
  failures += 1;
  console.log(`FAIL ${name}${detail ? `\n     ${detail}` : ""}`);
};
const fire = (node, type) =>
  node.dispatchEvent(new window.Event(type, { bubbles: true, cancelable: true }));

// 1. 结构
const field = api.buildRichText({ key: "steps", label: "复现步骤", required: true, value: "<div>a</div><div>b</div>" });
const hidden = field.querySelector('input[type="hidden"][name="steps"]');
check("hidden 用字段名承载 HTML", !!hidden);
check("必填标记传递到 hidden", hidden.dataset.required === "1" && hidden.dataset.label === "复现步骤", hidden.dataset.required);
check("初始值被规范化成段落", hidden.value === "<p>a</p><p>b</p>", hidden.value);
const editor = field.querySelector(".rt-editor");
check("编辑器内容与 hidden 一致", editor.innerHTML === hidden.value, editor.innerHTML);
check("编辑器可编辑", editor.getAttribute("contenteditable") === "true" || editor.contentEditable === "true");
const buttons = [...field.querySelectorAll(".rt-btn")];
check("工具栏含 9 个格式按钮 + 源码开关", buttons.length === 10, `got ${buttons.length}`);
check("源码开关默认关闭", !field.querySelector(".rt-toggle").classList.contains("on"));

// 2. 保存前同步
editor.innerHTML = "<div>直接改编辑器</div>";
field._sync();
check("_sync 把编辑器内容写回 hidden 并规范化", hidden.value === "<p>直接改编辑器</p>", hidden.value);

// 3. _setValue
field._setValue("<div>外部赋值</div>");
check("_setValue 同时更新 hidden 与编辑器",
  hidden.value === "<p>外部赋值</p>" && editor.innerHTML === "<p>外部赋值</p>", `${hidden.value} / ${editor.innerHTML}`);

// 4. 源码模式往返
const toggle = field.querySelector(".rt-toggle");
const sourceBox = field.querySelector(".rt-source");
fire(toggle, "mousedown");
check("切到源码：显示 textarea、隐藏编辑器",
  !sourceBox.hidden && editor.hidden && toggle.classList.contains("on"), `${sourceBox.hidden}/${editor.hidden}`);
check("源码内容取自 hidden", sourceBox.value === "<p>外部赋值</p>", sourceBox.value);
const formatButtons = buttons.filter((button) => !button.classList.contains("rt-toggle"));
check("源码模式禁用格式按钮（它们作用于隐藏的编辑器）",
  formatButtons.every((button) => button.disabled) && !toggle.disabled,
  formatButtons.map((button) => button.disabled).join(","));
sourceBox.value = "<div>源码里写的</div><script>bad()</script>";
field._sync();
check("源码模式下 _sync 以 textarea 为准并清洗",
  hidden.value === "<p>源码里写的</p>", hidden.value);
fire(toggle, "mousedown");
check("切回富文本：编辑器同步且已清洗",
  sourceBox.hidden && !editor.hidden && editor.innerHTML === "<p>源码里写的</p>", editor.innerHTML);
check("切回后格式按钮恢复可用", formatButtons.every((button) => !button.disabled));

// 5. 空值
const empty = api.buildRichText({ key: "desc", label: "版本描述" });
check("空值不产生内容", empty.querySelector("input").value === "" , empty.querySelector("input").value);

console.log(failures ? `\nRICHTEXT FAILED (${failures})` : "\nRICHTEXT OK");
process.exit(failures ? 1 : 0);
