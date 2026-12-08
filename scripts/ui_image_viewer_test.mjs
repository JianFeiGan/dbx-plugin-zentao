// 图片查看器的行为测试。
// 运行：node scripts/ui_image_viewer_test.mjs
import { parseHTML } from "linkedom";
import { readFileSync } from "node:fs";

const { window } = parseHTML(`<!doctype html><html><body>
  <div class="image-viewer" id="image-viewer" hidden>
    <img id="image-viewer-img" alt="">
    <button id="image-viewer-close">×</button>
  </div>
</body></html>`);
const app = readFileSync(new URL("../ui/app.js", import.meta.url), "utf8");
const start = app.indexOf("function openImageViewer");
const end = app.indexOf("function showToast(");
if (start < 0 || end < 0) throw new Error("无法切出图片查看器代码段");

const api = new Function("document",
  `const $ = (id) => document.getElementById(id);
   ${app.slice(start, end)}
   return { openImageViewer, closeImageViewer, imageViewerOpen };`,
)(window.document);

const { document } = window;
const viewer = document.getElementById("image-viewer");
const image = document.getElementById("image-viewer-img");
let failures = 0;
const check = (name, ok, detail) => {
  if (ok) { console.log(`ok   ${name}`); return; }
  failures += 1;
  console.log(`FAIL ${name}${detail ? `\n     ${detail}` : ""}`);
};

check("初始关闭", viewer.hidden === true && api.imageViewerOpen() === false);

api.openImageViewer("https://zentao.example.com/pro/file-read-1.png", "截图");
check("打开后显示", viewer.hidden === false && api.imageViewerOpen() === true);
check("写入图片地址与 alt",
  image.getAttribute("src") === "https://zentao.example.com/pro/file-read-1.png" && image.getAttribute("alt") === "截图",
  image.outerHTML);
check("打开时锁定页面滚动", document.body.classList.contains("viewer-open"));

api.closeImageViewer();
check("关闭后隐藏并清除 src",
  viewer.hidden === true && !image.hasAttribute("src") && api.imageViewerOpen() === false, image.outerHTML);
check("关闭后恢复滚动", !document.body.classList.contains("viewer-open"));

api.openImageViewer("", "空地址");
check("空地址不打开", viewer.hidden === true);

console.log(failures ? `\nIMAGE VIEWER FAILED (${failures})` : "\nIMAGE VIEWER OK");
process.exit(failures ? 1 : 0);
