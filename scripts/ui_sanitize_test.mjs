// 富文本清洗 / 规范化的回归测试。
// 运行：cd /tmp/uitest && npm i linkedom && node <此文件>
// （插件前端是零构建的浏览器脚本，这里把相关函数从 ui/app.js 里切出来在 linkedom DOM 上跑。）
import { parseHTML } from "linkedom";
import { readFileSync } from "node:fs";

const APP = process.env.APP_JS || new URL("../ui/app.js", import.meta.url).pathname;
const { window } = parseHTML("<!doctype html><html><body></body></html>");
const source = readFileSync(APP, "utf8");
const from = source.indexOf("const ALLOWED_TAGS");
const to = source.indexOf("// 该实例的「操作系统」");
if (from < 0 || to < 0 || to < from) throw new Error("无法从 app.js 切出清洗器代码段");
const chunk = source.slice(from, to);
const api = new Function(
  "document", "Node", "DOMParser",
  `${chunk}; return { sanitizeHtml, normalizeRich, textToHtml };`,
)(window.document, window.Node, window.DOMParser);

const { sanitizeHtml, normalizeRich, textToHtml } = api;
let failures = 0;

function check(name, actual, predicate, expected) {
  const ok = predicate(actual);
  if (!ok) {
    failures += 1;
    console.log(`FAIL ${name}\n     got: ${actual}\n     want: ${expected}`);
  } else {
    console.log(`ok   ${name}`);
  }
}

// ---- 危险内容必须被清掉 ----
const attacks = [
  ["script 整段丢弃", `<script>alert('x')</script><p>t</p>`, (o) => !/script/i.test(o) && o.includes("<p>t</p>")],
  ["img onerror 丢弃", `<img src=x onerror=alert(1)>`, (o) => !/onerror/i.test(o) && !/src=/i.test(o)],
  ["javascript: 链接", `<a href="javascript:alert(1)">x</a>`, (o) => o.includes("<a>x</a>")],
  ["大小写与空白绕过", `<a href="  JaVaScRiPt:alert(1)">x</a>`, (o) => !/href/i.test(o)],
  ["data:text/html 图片", `<img src="data:text/html;base64,PHNjcmlwdD4=">`, (o) => !/src=/i.test(o)],
  ["svg onload", `<svg onload=alert(1)></svg>`, (o) => !/svg/i.test(o)],
  ["iframe 丢弃", `<iframe src="//evil"></iframe>`, (o) => !/iframe/i.test(o)],
  ["属性事件", `<p onclick="alert(1)">t</p>`, (o) => o === "<p>t</p>"],
  ["style 标签", `<style>body{display:none}</style><p>t</p>`, (o) => !/style/i.test(o)],
  ["未知标签解包", `<marquee><p>t</p></marquee>`, (o) => o === "<p>t</p>"],
  ["form/button 丢弃", `<form><button>go</button></form>`, (o) => !/form|button/i.test(o)],
];

// ---- 富文本需要的标签/属性必须留下 ----
const keeps = [
  ["https 链接保留 + rel", `<a href="https://a.example/x">x</a>`,
    (o) => o.includes('href="https://a.example/x"') && o.includes('rel="noreferrer noopener"')],
  ["mailto 链接保留", `<a href="mailto:a@b.com">m</a>`, (o) => o.includes('href="mailto:a@b.com"')],
  ["站内相对链接保留", `<a href="/pro/story-view-23394-1-project-1432.html">x</a>`,
    (o) => o.includes('href="/pro/story-view-23394-1-project-1432.html"')],
  ["锚点保留", `<a href="#sec1">x</a>`, (o) => o.includes('href="#sec1"')],
  ["协议相对地址挡掉", `<a href="//evil.example/x">x</a>`, (o) => o === "<a>x</a>"],
  ["图片保留 + alt", `<img src="https://a.example/i.png" alt="图">`,
    (o) => o.includes('src="https://a.example/i.png"') && o.includes('alt="图"')],
  ["站内相对图片保留", `<img src="/pro/file-read-88.png">`, (o) => o.includes('src="/pro/file-read-88.png"')],
  ["class 保留（禅道用它挂语义标记）", `<span class="tag-hard">硬</span>`,
    (o) => o.includes('class="tag-hard"') && o.includes("<span")],
  ["表格 colspan/rowspan", `<td colspan="2" rowspan="3" onclick="x()">c</td>`,
    (o) => o.includes('colspan="2"') && o.includes('rowspan="3"') && !/onclick/i.test(o)],
  ["有序列表 start", `<ol start="3"><li>a</li></ol>`, (o) => o.includes('start="3"')],
  ["结构标签保留", `<table><tbody><tr><td>a</td></tr></tbody></table><pre>code</pre>`,
    (o) => o.includes("<table>") && o.includes("<pre>code</pre>")],
];

// ---- 行内样式按档位处理：展示丢弃、编辑保留（但剔除执行面） ----
const styled = [
  ["展示档丢弃 style", sanitizeHtml(`<p style="color:red">x</p>`), (o) => o === "<p>x</p>"],
  ["展示档保留 class", sanitizeHtml(`<div class="section"><p>x</p></div>`),
    (o) => o.includes('class="section"')],
  ["编辑档保留 style", normalizeRich(`<p style="color:red">x</p>`), (o) => o === '<p style="color:red">x</p>'],
  ["编辑档剔除 expression()", normalizeRich(`<p style="width:expression(alert(1))">x</p>`), (o) => o === "<p>x</p>"],
  ["编辑档剔除 url(javascript:)", normalizeRich(`<p style="background:url(javascript:alert(1))">x</p>`),
    (o) => o === "<p>x</p>"],
  ["编辑档剔除 behavior:", normalizeRich(`<p style="behavior:url(#default#x)">x</p>`), (o) => o === "<p>x</p>"],
];

// ---- 段落规范化 ----
const normalize = [
  ["div 段落转 p", `<div>a</div><div>b</div>`, (o) => o === "<p>a</p><p>b</p>"],
  ["空 div 转空段落", `<div><br></div>`, (o) => o === "<p><br></p>"],
  ["嵌套块保持 div", `<div><p>x</p></div>`, (o) => o.includes("<div>") && o.includes("<p>x</p>")],
  ["规范化里同样清洗", `<div onclick="x()">a<script>bad()</script></div>`,
    (o) => o === "<p>a</p>"],
];

// ---- 纯文本转段落 ----
const plain = [
  ["空行分段", `第一行\n第二行\n\n第三段`, (o) => o === "<p>第一行<br>第二行</p><p>第三段</p>"],
  ["转义尖括号", `a < b & c`, (o) => o === "<p>a &lt; b &amp; c</p>"],
  ["空输入", ``, (o) => o === ""],
];

for (const [name, input, predicate] of attacks) check(name, sanitizeHtml(input), predicate, "已清洗");
for (const [name, input, predicate] of keeps) check(name, sanitizeHtml(input), predicate, "保留");
for (const [name, output, predicate] of styled) check(name, output, predicate, "按档位处理");
for (const [name, input, predicate] of normalize) check(name, normalizeRich(input), predicate, "已规范化");
for (const [name, input, predicate] of plain) check(name, textToHtml(input), predicate, "已转换");

console.log(failures ? `\nSANITIZER FAILED (${failures})` : "\nSANITIZER OK");
process.exit(failures ? 1 : 0);
