// 站内链接处理测试：相对地址还原成绝对、点击自己接管（阻止工作台被导航掉）、
// 打开交给宿主 openUrl，重复点击有冷却。
// 运行：npm i linkedom && node scripts/ui_links_test.mjs
import { parseHTML } from "linkedom";
import { readFileSync } from "node:fs";

const { window } = parseHTML("<!doctype html><html><body></body></html>");
const app = readFileSync(new URL("../ui/app.js", import.meta.url), "utf8");
const from = app.indexOf("// 禅道返回的站内链接是相对路径");
const to = app.indexOf("// 该实例的「操作系统」");
if (from < 0 || to < 0) throw new Error("无法从 app.js 切出链接处理代码段");

const state = { baseUrl: "https://zentao.example.com/pro" };
const toasts = [];
const copied = [];
let opened = [];
const host = {
  capabilities: { openUrl: true },
  copy: (text) => copied.push(text),
  openUrl: (url) => {
    opened.push(url);
    return Promise.resolve({ opened: true });
  },
};
const fileCalls = [];
const api = new Function("document", "Node", "DOMParser", "state", "host", "showToast", "rpc",
  `${app.slice(from, to)}; return { prepareLinks, interceptLinks };`,
)(window.document, window.Node, window.DOMParser, state, host, (text) => toasts.push(text),
  async (method, params) => { fileCalls.push([method, params]); return { dataUrl: "data:image/png;base64,AAA" }; });

const { document } = window;
let failures = 0;
const check = (name, ok, detail) => {
  if (ok) { console.log(`ok   ${name}`); return; }
  failures += 1;
  console.log(`FAIL ${name}${detail ? `\n     ${detail}` : ""}`);
};
const tick = () => new Promise((resolve) => setTimeout(resolve, 0));
let prevented = 0;
const clickOn = (node) => api.interceptLinks({ target: node, preventDefault: () => { prevented += 1; } });
const linkWith = (url) => {
  const node = document.createElement("a");
  node.setAttribute("href", url);
  document.body.appendChild(node);
  return node;
};

// 1. 渲染准备：相对地址补成绝对，href 保留（悬停能看到、右键能复制）
const box = document.createElement("div");
box.innerHTML = '<a href="/pro/story-view-23394-1-project-1432.html">需求</a>' +
  '<a href="https://other.example/x">外链</a><a href="#sec">锚点</a>' +
  '<a href="/pro/%E9%9C%80%E6%B1%82.md">中文名</a><a>没有 href</a>';
api.prepareLinks(box);
const links = [...box.querySelectorAll("a")];
check("站内相对路径补成绝对",
  links[0].getAttribute("href") === "https://zentao.example.com/pro/story-view-23394-1-project-1432.html",
  links[0].outerHTML);
check("href 保留", links[0].hasAttribute("href"), links[0].outerHTML);
check("绝对外链保持不动", links[1].getAttribute("href") === "https://other.example/x", links[1].outerHTML);
check("锚点不动", links[2].getAttribute("href") === "#sec", links[2].outerHTML);
check("URL 编码路径也还原",
  links[3].getAttribute("href") === "https://zentao.example.com/pro/%E9%9C%80%E6%B1%82.md",
  links[3].getAttribute("href"));
check("无 href 不报错", links[4].getAttribute("href") === null);

// 1.5 步骤里的图片：相对路径补全，加载失败时由 sidecar 代取
const media = document.createElement("div");
media.innerHTML = '<img src="/pro/file-read-74333.png"><img src="https://a.example/x.png">';
api.prepareLinks(media);
const [local, remote] = [...media.querySelectorAll("img")];
check("图片相对路径补成绝对",
  local.getAttribute("src") === "https://zentao.example.com/pro/file-read-74333.png",
  local.outerHTML);
check("图片记录代取路径", local.dataset.path === "/pro/file-read-74333.png", local.dataset.path);
check("绝对图片保持不动", remote.getAttribute("src") === "https://a.example/x.png" && !remote.dataset.path,
  remote.outerHTML);
local.dispatchEvent(new window.Event("error"));
await tick();
check("加载失败后回退到 data URI",
  local.getAttribute("src").startsWith("data:image/png;base64,") &&
  fileCalls.length === 1 && fileCalls[0][0] === "zentao/file",
  JSON.stringify({ src: local.getAttribute("src"), fileCalls }));

// 2. baseUrl 缺失时不编假域名
state.baseUrl = "";
const bare = document.createElement("div");
bare.innerHTML = '<a href="/pro/x.html">x</a>';
api.prepareLinks(bare);
check("baseUrl 为空时保持原样", bare.querySelector("a").getAttribute("href") === "/pro/x.html",
  bare.querySelector("a").outerHTML);
state.baseUrl = "https://zentao.example.com/pro";

// 3. 点击：必须先挡住工作台被导航，再交给宿主
const first = linkWith("https://zentao.example.com/pro/story-view-1.html");
clickOn(first);
await tick();
check("点击调宿主 openUrl（系统浏览器）", opened.length === 1 && opened[0].endsWith("story-view-1.html"),
  JSON.stringify(opened));
check("同时阻止了工作台导航", prevented === 1, String(prevented));

clickOn(first);
await tick();
check("冷却期内重复点击不再开第二个", opened.length === 1, JSON.stringify(opened));
check("并给出提示别让人以为没反应", toasts.some((text) => text.includes("正在打开")), JSON.stringify(toasts));

clickOn(linkWith("https://zentao.example.com/pro/story-view-2.html"));
await tick();
check("不同链接不受冷却影响", opened.length === 2 && opened[1].endsWith("story-view-2.html"), JSON.stringify(opened));

// 4. 锚点放行（页面内跳转，不拦、不打开）
const preventedBeforeAnchor = prevented;
clickOn(linkWith("#section-2"));
await tick();
check("锚点不拦截也不打开", prevented === preventedBeforeAnchor && opened.length === 2);

// 5. 宿主取消 → 复制；无能力 → 复制
host.openUrl = () => Promise.resolve({ opened: false });
clickOn(linkWith("https://zentao.example.com/pro/story-view-3.html"));
await tick();
check("宿主取消后复制链接", copied.length === 1 && toasts.some((t) => t.includes("链接已复制")),
  JSON.stringify({ copied, toasts }));

const openedBefore = opened.length;
delete host.capabilities.openUrl;
delete host.openUrl;
clickOn(linkWith("https://zentao.example.com/pro/story-view-4.html"));
await tick();
check("无 openUrl 能力时只复制", copied.length === 2 && opened.length === openedBefore, JSON.stringify(copied));

// 6. 非链接点击不受影响
const guard = prevented;
clickOn(document.createElement("span"));
check("非链接点击不拦截", prevented === guard);

console.log(failures ? `\nLINKS FAILED (${failures})` : "\nLINKS OK");
process.exit(failures ? 1 : 0);
