// 一键解决的筛选与分页逻辑测试。
// 运行：npm i linkedom && node scripts/ui_bulk_resolve_test.mjs
import { parseHTML } from "linkedom";
import { readFileSync } from "node:fs";

const { window } = parseHTML("<!doctype html><html><body></body></html>");
const app = readFileSync(new URL("../ui/app.js", import.meta.url), "utf8");
const start = app.indexOf("const RESOLUTION_OPTIONS");
const end = app.indexOf("// 一键解决：");
if (start < 0 || end < 0 || end < start) throw new Error("无法切出一键解决代码段");

const state = { productId: 17 };
let pages = [];
const rpc = async (method, params) => {
  if (method !== "zentao/bugs") throw new Error("unexpected rpc " + method);
  return pages[params.page - 1] || { items: [], total: 0 };
};
const api = new Function("document", "rpc", "state",
  `${app.slice(start, end)}; return { filterBulkBugs, collectAssignedBugs };`,
)(window.document, rpc, state);

const { filterBulkBugs, collectAssignedBugs } = api;
let failures = 0;
const check = (name, ok, detail) => {
  if (ok) { console.log(`ok   ${name}`); return; }
  failures += 1;
  console.log(`FAIL ${name}${detail ? `\n     ${detail}` : ""}`);
};

const bugs = [
  { id: 1, projectId: 1421, openedBuild: "1022版本", status: "active" },
  { id: 2, projectId: 1421, openedBuild: "1023版本", status: "active" },
  { id: 3, projectId: 1432, openedBuild: "1022版本", status: "active" },
];

check("不筛选返回全部", filterBulkBugs(bugs, 0, "").length === 3, String(filterBulkBugs(bugs, 0, "").length));
check("按迭代筛选", filterBulkBugs(bugs, 1421, "").map((b) => b.id).join(",") === "1,2",
  filterBulkBugs(bugs, 1421, "").map((b) => b.id).join(","));
check("按影响版本名筛选",
  filterBulkBugs(bugs, 0, "1022版本").map((b) => b.id).join(",") === "1,3",
  filterBulkBugs(bugs, 0, "1022版本").map((b) => b.id).join(","));
check("迭代 + 版本同时筛选",
  filterBulkBugs(bugs, 1421, "1022版本").map((b) => b.id).join(",") === "1",
  filterBulkBugs(bugs, 1421, "1022版本").map((b) => b.id).join(","));
check("无匹配返回空", filterBulkBugs(bugs, 9999, "").length === 0);

// 分页：两页共 150 条，其中 1 条已解决要剔除
const page1 = Array.from({ length: 100 }, (_, i) => ({ id: i + 1, status: "active" }));
const page2 = Array.from({ length: 50 }, (_, i) => ({ id: i + 101, status: i === 0 ? "resolved" : "active" }));
pages = [{ items: page1, total: 150 }, { items: page2, total: 150 }];
const collected = await collectAssignedBugs();
check("跨页收集并只保留激活状态", collected.length === 149, String(collected.length));
check("第二页的已解决 Bug 被剔除", !collected.some((b) => b.id === 101), JSON.stringify(collected.slice(-2)));

// 单页不足 pageSize 时应停止翻页
pages = [{ items: [{ id: 1, status: "active" }], total: 1 }];
const single = await collectAssignedBugs();
check("单页数据不再继续请求", single.length === 1, String(single.length));

// 错误对象归一化：内部抛的 {kind, detail} 必须原样透传
const nStart = app.indexOf("function normalizeError");
const nEnd = app.indexOf("function rpc(");
const normalizeError = new Function(`return (${app.slice(nStart, nEnd).match(/function normalizeError[\s\S]*?\n}/)[0]})`)();
const fromObject = normalizeError({ kind: "invalid_params", detail: "没有符合条件的 Bug" });
check("对象错误保留 kind 与 detail",
  fromObject.kind === "invalid_params" && fromObject.detail === "没有符合条件的 Bug",
  JSON.stringify(fromObject));
check("对象错误不再变成 [object Object]", !JSON.stringify(fromObject).includes("[object Object]"),
  JSON.stringify(fromObject));
const fromError = normalizeError(new Error("auth_required: login required"));
check("字符串错误仍按前缀解析", fromError.kind === "auth_required", JSON.stringify(fromError));

console.log(failures ? `\nBULK RESOLVE FAILED (${failures})` : "\nBULK RESOLVE OK");
process.exit(failures ? 1 : 0);
