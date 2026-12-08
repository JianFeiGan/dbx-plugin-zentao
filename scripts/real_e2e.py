#!/usr/bin/env python3
"""Real-instance end-to-end check: drives the sidecar binary against ZenTao."""
import json
import os
import subprocess
import sys

COOKIE = os.environ.get("ZENTAO_COOKIE", "")
HOST = os.environ.get("ZENTAO_HOST", "zentao.example.com")
BASE_PATH = os.environ.get("ZENTAO_BASE_PATH", "/pro")
# 真实实例上的示例对象，按你的环境通过环境变量指定
PRODUCT_ID = int(os.environ.get("ZENTAO_PRODUCT_ID", "1"))
BUG_ID = int(os.environ.get("ZENTAO_BUG_ID", "1"))
TESTTASK_ID = int(os.environ.get("ZENTAO_TESTTASK_ID", "1"))
MODULE_NAME = os.environ.get("ZENTAO_MODULE_NAME", "")

if not COOKIE:
    raise SystemExit("ZENTAO_COOKIE is required")

binary = sys.argv[1] if len(sys.argv) > 1 else "../bin/dbx-plugin-zentao"
process = subprocess.Popen([binary], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                           stderr=subprocess.PIPE, text=True, bufsize=1)
counter = [0]


def raw_call(method, params):
    counter[0] += 1
    process.stdin.write(json.dumps({"jsonrpc": "2.0", "id": counter[0], "method": method,
                                    "params": params}) + "\n")
    process.stdin.flush()
    line = process.stdout.readline()
    if not line:
        raise SystemExit(f"no response for {method}: {process.stderr.read()}")
    return json.loads(line)


def call(method, params):
    response = raw_call(method, params)
    if "error" in response:
        raise SystemExit(f"{method} failed: {response['error']['message']}")
    return response["result"]


def main():
    init = call("plugin/initialize", {"host": {"protocolVersions": [1]},
                                      "plugin": {"id": "io.github.jianfeigan.zentao", "version": "0.1.0"}})
    print("initialize ok:", init["plugin"]["id"], "protocol", init["protocolVersion"])

    connection = {
        "connection": {
            "id": "real-1", "name": "禅道 Pro", "db_type": "plugin",
            "host": HOST, "port": 443,
            "external_config": {"scheme": "https", "base_path": BASE_PATH,
                                "auth_mode": "cookie", "request_timeout_secs": 30,
                                "read_only": True, "page_size": 20, "keep_alive_secs": 0},
            "connection_secrets": {"session_cookie": COOKIE},
        },
        "runtime": {"host": HOST, "port": 443},
    }
    print("connect:", call("connection/connect", connection))

    me = call("zentao/me", {"connectionId": "real-1"})
    assert me["user"]["account"], me
    assert "password" not in json.dumps(me), "password leaked"
    print("me:", me["user"]["account"], me["user"].get("realname"))

    default = call("zentao/default-product", {"connectionId": "real-1"})
    print("default product:", default["productId"])
    assert default["productId"] > 0, default

    products = call("zentao/products", {"connectionId": "real-1", "status": "noclosed", "pageSize": 50})
    names = {p["id"]: p["name"] for p in products["items"]}
    assert PRODUCT_ID in names, products
    print("products:", products["total"], "first:", names.get(PRODUCT_ID))

    bugs = call("zentao/bugs", {"connectionId": "real-1", "productId": PRODUCT_ID,
                                "browseType": "unclosed", "page": 1, "pageSize": 20, "recTotal": 0})
    assert len(bugs["items"]) == 20, len(bugs["items"])
    print("bugs unclosed:", bugs["total"], "page", bugs["page"], "of", bugs["pageTotal"])
    assert "steps" not in json.dumps(bugs["items"][0]), "list leaked steps"

    page2 = call("zentao/bugs", {"connectionId": "real-1", "productId": PRODUCT_ID,
                                 "browseType": "unclosed", "page": 2, "pageSize": 20,
                                 "recTotal": bugs["total"]})
    first_ids = {b["id"] for b in bugs["items"]}
    second_ids = {b["id"] for b in page2["items"]}
    assert not (first_ids & second_ids), "page 2 repeats page 1"
    print("page 2 distinct ids:", len(second_ids))

    all_bugs = call("zentao/bugs", {"connectionId": "real-1", "productId": PRODUCT_ID,
                                    "browseType": "all", "page": 1, "pageSize": 100})
    print("bugs all:", all_bugs["total"], "returned", len(all_bugs["items"]))

    detail = call("zentao/bug", {"connectionId": "real-1", "bugId": BUG_ID})
    assert detail["bug"]["id"] == BUG_ID and detail["bug"]["steps"], detail["bug"].keys()
    print("bug %d:" % BUG_ID, detail["bug"]["status"], "steps", len(detail["bug"]["steps"]),
          "actions", len(detail["actions"]), "users", len(detail["users"]))

    tasks = call("zentao/testtasks", {"connectionId": "real-1", "productId": PRODUCT_ID,
                                      "scope": "local", "status": "totalStatus", "page": 1, "pageSize": 20})
    assert tasks["total"] > 0 and len(tasks["items"]) == 20, tasks["total"]
    products_in_tasks = {t["productId"] for t in tasks["items"]}
    assert products_in_tasks == {PRODUCT_ID}, products_in_tasks
    print("testtasks:", tasks["total"], "page 1 items", len(tasks["items"]))

    task = call("zentao/testtask", {"connectionId": "real-1", "taskId": TESTTASK_ID})
    assert task["task"]["id"] == TESTTASK_ID, task
    print("testtask %d:" % TESTTASK_ID, task["task"]["status"], "stories", len(task["stories"]),
          "bugs", len(task["bugs"]))

    cases = call("zentao/testtask/cases", {"connectionId": "real-1", "taskId": TESTTASK_ID,
                                           "browseType": "all", "page": 1, "pageSize": 20})
    print("cases:", cases["total"], "items", len(cases["items"]))

    modules = call("zentao/modules", {"connectionId": "real-1", "productId": PRODUCT_ID})
    if MODULE_NAME:
        assert any(m["name"] == MODULE_NAME for m in modules), len(modules)
    print("modules:", len(modules))

    tools = call("mcp/tools", {})
    print("mcp tools:", len(tools["tools"]))

    mcp = call("mcp/call", {"tool": "list_bugs",
                            "arguments": {"productId": PRODUCT_ID, "browseType": "unclosed", "pageSize": 5},
                            "lifecycle": connection})
    text = mcp["content"][0]["text"]
    assert json.loads(text)["total"] == bugs["total"], text[:200]
    print("mcp list_bugs total:", json.loads(text)["total"])

    bad = raw_call("zentao/bugs", {"connectionId": "real-1", "productId": PRODUCT_ID, "moduleId": "1-2"})
    assert "error" in bad and "invalid_params" in bad["error"]["message"], bad
    print("invalid moduleId rejected")

    process.stdin.close()
    process.wait(timeout=5)
    print("\nREAL E2E OK")


if __name__ == "__main__":
    main()
