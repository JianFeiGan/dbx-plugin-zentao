// 会话续期 UI 的测试：auth_required 时出现动作按钮，点击打开宿主连接设置，
// 宿主不支持时按钮隐藏、只给文字提示。
// 运行：npm i linkedom && node scripts/ui_renew_test.mjs
import { parseHTML } from "linkedom";
import { readFileSync } from "node:fs";

const { window } = parseHTML(`<!doctype html><body>
  <div class="banner" id="banner" hidden>
    <span id="banner-text"></span>
    <button id="banner-action" hidden>更新会话</button>
    <button id="banner-close">✕</button>
  </div>
  <div id="toast" hidden></div>
</body>`);
const app = readFileSync(new URL("../ui/app.js", import.meta.url), "utf8");

// 从 normalizeError 切到 applyTheme：这段依赖 $ 和 ERROR_TEXT，但都在外面，
// 所以单独取 ERROR_TEXT 定义、补一个 $。
const start = app.indexOf("function normalizeError");
const end = app.indexOf("function applyTheme()");
const errorTextMatch = app.match(/const ERROR_TEXT = \{[\s\S]*?\n\};/);
if (start < 0 || end < 0 || !errorTextMatch) throw new Error("无法切出横幅/续期代码段");
const prelude = `const $ = (id) => document.getElementById(id);\n${errorTextMatch[0]}`;

let openedEdits = [];
let meCalls = 0;
let bootCalls = 0;
const toasts = [];
const host = {
  capabilities: { connectionEditApi: true },
  connections: {
    openEdit: (options) => {
      openedEdits.push(options);
      return Promise.resolve({ opened: true });
    },
  },
};
host.invoke = async () => {
  meCalls += 1;
  return { user: { account: "demo-user" } };
};
const state = { connectionId: "conn-9", user: null };

const api = new Function(
  "document", "window", "host", "state", "showToast", "boot", "rpc", "setTimeout", "setInterval", "clearInterval",
  `${prelude}
   ${app.slice(start, end)}
   return { showBanner, hideBanner, reportError, surfaceAuthError, openConnectionEditor, watchSessionRecovery };`,
)(window.document, window, host, state, (t) => toasts.push(t), () => { bootCalls += 1; },
   null, setTimeout, setInterval, clearInterval);

const { document } = window;
let failures = 0;
const check = (name, ok, detail) => {
  if (ok) { console.log(`ok   ${name}`); return; }
  failures += 1;
  console.log(`FAIL ${name}${detail ? `\n     ${detail}` : ""}`);
};
const action = document.getElementById("banner-action");
const banner = document.getElementById("banner");
const tick = (ms) => new Promise((r) => setTimeout(r, ms));

// 1. auth_required 走续期出口
api.reportError({ message: "auth_required: login required" });
check("横幅显示", !banner.hidden);
check("动作按钮显示", !action.hidden);
check("文案包含会话失效", document.getElementById("banner-text").textContent.includes("会话"),
  document.getElementById("banner-text").textContent);

// 2. 点按钮打开宿主连接设置
await action.onclick();
check("调用了宿主的 openEdit 且带 connectionId",
  openedEdits.length === 1 && openedEdits[0].connectionId === "conn-9", JSON.stringify(openedEdits));
check("提示用户去更新 Cookie", toasts.some((t) => t.includes("保存")), JSON.stringify(toasts));

// 3. 轮询恢复：第二次探测成功
await tick(3200);
check("恢复后自动重启工作台", bootCalls === 1, String(bootCalls));
check("恢复后横幅关闭", banner.hidden === true);
check("恢复提示", toasts.some((t) => t.includes("已恢复")), JSON.stringify(toasts));

// 4. 宿主不支持编辑 API 时按钮隐藏
api.hideBanner();
host.capabilities.connectionEditApi = false;
api.reportError({ message: "auth_required: x" });
check("无 connectionEditApi 时按钮隐藏", action.hidden === true);
check("横幅仍然说明原因", !banner.hidden);

// 5. 非 auth 错误不显示动作按钮
api.hideBanner();
api.reportError({ message: "upstream_error: boom" });
check("普通错误不出现动作按钮", action.hidden === true && !banner.hidden);

console.log(failures ? `\nRENEW FAILED (${failures})` : "\nRENEW OK");
process.exit(failures ? 1 : 0);
