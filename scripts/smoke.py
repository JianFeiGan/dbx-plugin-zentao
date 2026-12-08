#!/usr/bin/env python3
"""End-to-end smoke test: fake ZenTao + real sidecar over stdio JSONL."""
import json
import subprocess
import sys
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer

import os
PORT = int(os.environ.get("ZENTAO_SMOKE_PORT", "18080"))
ROOT = "/pro"


def envelope(inner):
    return json.dumps({"status": "success", "data": json.dumps(inner, ensure_ascii=False), "md5": "x"})


PROFILE = {"user": {"id": "410", "account": "qa", "realname": "QA", "password": "leak"}}
PRODUCTS = {
    "products": {"16": "PA_ITBP", "32": "AIX"},
    "productStats": [{"id": "16", "code": "pa", "status": "normal"},
                     {"id": "32", "code": "aix", "status": "normal"}],
    "pager": {"recTotal": 2, "recPerPage": 20, "pageTotal": 1, "pageID": 1},
}
BUGS = {
    "bugs": [
        {"id": "24377", "product": "16", "module": "8383", "title": "列表深分页异常",
         "severity": "3", "pri": "2", "status": "active", "assignedTo": "dev1",
         "openedBy": "qa", "openedDate": "2026-11-25 20:32:26", "password": "leak"},
        {"id": "24378", "product": "16", "title": "第二页数据", "severity": "1", "pri": "1",
         "status": "resolved", "assignedTo": "dev2", "openedBy": "qa",
         "openedDate": "2026-11-26 09:00:00"},
    ],
    "users": {"qa": "QA", "dev1": "开发一"},
    "modules": {"8383": "/PA/fitment管理"},
    "pager": {"recTotal": 355, "recPerPage": 20, "pageTotal": 18, "pageID": 1},
    "productName": "PA_ITBP",
}
TASKS = {
    "tasks": {"16253": {"id": "16253", "name": "V1.0 回归", "product": "16",
                        "owner": "qa", "pri": "2", "begin": "2026-11-27",
                        "end": "2026-12-18", "status": "wait"}},
    "pager": {"recTotal": 1, "recPerPage": 20, "pageTotal": 1, "pageID": 1},
    "productName": "PA_ITBP",
}
MY_TASKS = {
    "tasks": [{"id": "16194", "name": "【前端】fitment -优化", "product": "16",
               "owner": "qa", "pri": "1", "begin": "2026-11-20", "end": "2026-11-21",
               "status": "doing", "project": "1431", "build": "18995",
               "projectName": "独立站_20261102_1130", "buildName": "1022版本-fitment页面"}],
    "users": {"qa": "QA"},
    "pager": {"recTotal": 8, "recPerPage": 20, "pageTotal": 1, "pageID": 1},
}
BUG_DETAIL = {
    "bug": {"id": "24377", "title": "列表深分页异常", "severity": "3", "pri": "2",
            "status": "active", "assignedTo": "dev1", "openedBy": "qa",
            "openedDate": "2026-11-25 20:32:26", "steps": "<p>复现步骤</p>"},
    "users": {"qa": "QA"},
    "actions": {"1": {"id": "1", "actor": "qa", "action": "创建",
                      "date": "2026-11-25 20:32:26", "comment": ""}},
    "modulePath": [{"id": "8383", "name": "fitment管理", "parent": "0", "path": "/PA"}],
    "productName": "PA_ITBP",
}


seen_paths = []


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        path = self.path.split("?")[0]
        if not path.startswith(ROOT + "/"):
            self.send_response(404)
            self.end_headers()
            return
        path = path[len(ROOT) + 1:]
        body = None
        if path == "my-profile.json":
            body = envelope(PROFILE)
        elif path.startswith("product-all-"):
            body = envelope(PRODUCTS)
        elif path.startswith("bug-view-"):
            body = envelope(BUG_DETAIL)
        elif path.startswith("bug-browse-"):
            body = envelope(BUGS)
        elif path.startswith("testtask-browse-"):
            body = envelope(TASKS)
        elif path.startswith("my-testtask-"):
            seen_paths.append(path)
            body = envelope(MY_TASKS)
        elif path.startswith("testtask-cases-"):
            seen_paths.append(path)
            body = envelope({"runs": [], "pager": {"recTotal": 0, "recPerPage": 20,
                                                   "pageTotal": 0, "pageID": 1}})
        elif path.startswith("testtask-view-"):
            body = envelope({"task": {"id": "16253", "name": "V1.0 回归", "status": "wait"},
                             "users": {"qa": "QA"},
                             "stories": [{"id": "1", "title": "需求一"}],
                             "bugs": []})
        else:
            self.send_response(404)
            self.end_headers()
            return
        payload = body.encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)


def main():
    binary = sys.argv[1] if len(sys.argv) > 1 else "../bin/dbx-plugin-zentao"
    server = HTTPServer(("127.0.0.1", PORT), Handler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()

    process = subprocess.Popen([binary], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                               stderr=subprocess.PIPE, text=True, bufsize=1)
    counter = [0]

    def call(method, params):
        counter[0] += 1
        request = {"jsonrpc": "2.0", "id": counter[0], "method": method, "params": params}
        process.stdin.write(json.dumps(request) + "\n")
        process.stdin.flush()
        line = process.stdout.readline()
        if not line:
            raise SystemExit(f"no response for {method}: {process.stderr.read()}")
        response = json.loads(line)
        if "error" in response:
            raise SystemExit(f"{method} failed: {response['error']}")
        return response["result"]

    init = call("plugin/initialize", {"host": {"protocolVersions": [1]},
                                      "plugin": {"id": "io.github.jianfeigan.zentao", "version": "0.1.0"}})
    print("initialize:", json.dumps(init, ensure_ascii=False))

    connection = {
        "connection": {
            "id": "conn-1", "name": "禅道 Pro", "db_type": "plugin",
            "host": "127.0.0.1", "port": PORT, "username": "qa",
            "external_config": {"scheme": "http", "base_path": ROOT, "auth_mode": "cookie",
                                "request_timeout_secs": 5, "read_only": True, "page_size": 20},
            "connection_secrets": {"session_cookie": "test-sid"},
        },
        "runtime": {"host": "127.0.0.1", "port": PORT},
    }
    print("connect:", call("connection/connect", connection))

    me = call("zentao/me", {"connectionId": "conn-1"})
    assert me["user"]["account"] == "qa", me
    assert "password" not in json.dumps(me), "password leaked"
    print("me:", json.dumps(me, ensure_ascii=False))

    products = call("zentao/products", {"connectionId": "conn-1"})
    assert products["total"] == 2 and len(products["items"]) == 2, products
    print("products:", json.dumps(products, ensure_ascii=False))

    bugs = call("zentao/bugs", {"connectionId": "conn-1", "productId": 16,
                                "browseType": "all", "page": 1, "pageSize": 20})
    assert bugs["total"] == 355 and len(bugs["items"]) == 2, bugs
    assert "leak" not in json.dumps(bugs), "password leaked in bugs"
    print("bugs:", bugs["total"], [item["id"] for item in bugs["items"]])

    detail = call("zentao/bug", {"connectionId": "conn-1", "bugId": 24377})
    assert detail["bug"]["id"] == 24377 and detail["actions"], detail
    print("bug:", detail["bug"]["title"], "actions:", len(detail["actions"]))

    tasks = call("zentao/testtasks", {"connectionId": "conn-1", "productId": 16})
    assert tasks["total"] == 1, tasks
    print("testtasks:", json.dumps(tasks["items"], ensure_ascii=False))

    task_detail = call("zentao/testtask", {"connectionId": "conn-1", "taskId": 16253})
    assert task_detail["task"]["id"] == 16253 and task_detail["stories"], task_detail
    print("testtask detail: stories", len(task_detail["stories"]))

    cases = call("zentao/testtask/cases", {"connectionId": "conn-1", "taskId": 16253,
                                           "page": 1, "pageSize": 20})
    assert cases["total"] == 0, cases
    assert seen_paths[-1] == "testtask-cases-16253-all-0-id_desc-0-20-1.json", seen_paths[-1]
    print("cases path:", seen_paths[-1])

    mine = call("zentao/my-testtasks", {"connectionId": "conn-1", "scope": "open"})
    assert mine["total"] == 8 and mine["items"][0]["id"] == 16194, mine
    assert seen_paths[-1] == "my-testtask-wait-id_desc-0-20-1.json", seen_paths[-1]
    print("my testtasks:", seen_paths[-1], "ids", [t["id"] for t in mine["items"]])

    tools = call("mcp/tools", {})
    manifest_path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "manifest.json")
    with open(manifest_path, encoding="utf-8") as handle:
        manifest = json.load(handle)
    declared = next(item for item in manifest["contributions"] if item["type"] == "mcp")["tools"]
    served = {tool["name"] for tool in tools["tools"]}
    assert served == set(declared), (sorted(served - set(declared)), sorted(set(declared) - served))
    print("mcp tools:", len(served), "match manifest")

    mcp_call = call("mcp/call", {"tool": "list_bugs",
                                 "arguments": {"productId": 16, "pageSize": 20},
                                 "lifecycle": connection})
    content = mcp_call["content"][0]["text"]
    assert json.loads(content)["total"] == 355, content
    print("mcp call: list_bugs ok")

    counter[0] += 1
    process.stdin.write(json.dumps({"jsonrpc": "2.0", "id": counter[0], "method": "zentao/bugs",
                                    "params": {"connectionId": "conn-1", "productId": "1-2"}}) + "\n")
    process.stdin.flush()
    rejected = json.loads(process.stdout.readline())
    assert "error" in rejected and "invalid_params" in rejected["error"]["message"], rejected
    print("injection rejected:", rejected["error"]["message"])

    process.stdin.close()
    process.wait(timeout=5)
    server.shutdown()
    print("\nSMOKE OK")


if __name__ == "__main__":
    main()
