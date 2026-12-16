"""docs-api-mcp 手工测试客户端（通过 stdio 直接发 JSON-RPC 调用 MCP 工具）

用法：
    python test_client.py                          # 默认测 get_groups（entry 缺省 web）
    python test_client.py get_groups entry=api
    python test_client.py get_frontend_apis_by_group entry=web group=leave_request
    python test_client.py query_api entry=web api=/users/list
    python test_client.py query_api entry=web api=system_menu/edit

说明：
    - 工具名：gen_api / get_groups / get_frontend_apis_by_group / query_api
    - 除工具名外的参数均按 key=value 传入，全部作为该工具的 arguments
    - 可用环境变量 MCP_EXE、DOCS_DIR 覆盖默认的可执行文件与 docs-api 目录
"""

import json
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
EXE = os.environ.get("MCP_EXE", os.path.join(HERE, "docs-api-mcp.exe"))
DOCS = os.environ.get("DOCS_DIR", os.path.join(HERE, "..", "docs-api"))

PROTOCOL_VERSION = "2025-06-18"


def send(p, obj):
    p.stdin.write(json.dumps(obj, ensure_ascii=False) + "\n")
    p.stdin.flush()


def read_msg(p):
    while True:
        line = p.stdout.readline()
        if not line:
            return None
        line = line.strip()
        if not line:
            continue
        return json.loads(line)


def main():
    tool = sys.argv[1] if len(sys.argv) > 1 else "get_groups"
    args = {}
    for kv in sys.argv[2:]:
        if kv.startswith("{"):
            args.update(json.loads(kv))
        else:
            k, _, v = kv.partition("=")
            args[k] = v

    p = subprocess.Popen(
        [os.path.abspath(EXE), "--docs-dir", os.path.abspath(DOCS)],
        stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
        text=True, encoding="utf-8", bufsize=1,
    )

    # 1. 握手
    send(p, {"jsonrpc": "2.0", "id": 1, "method": "initialize",
             "params": {"protocolVersion": PROTOCOL_VERSION, "capabilities": {},
                        "clientInfo": {"name": "manual-test", "version": "1.0"}}})
    init = read_msg(p) or {}
    print("=== initialize ===")
    print(json.dumps(init.get("result", {}).get("serverInfo"), ensure_ascii=False))

    # 2. 必须发送 initialized 通知，否则后续 tools/call 会被拒绝
    send(p, {"jsonrpc": "2.0", "method": "notifications/initialized"})

    # 3. 查看工具列表
    send(p, {"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
    tools = read_msg(p) or {}
    print("\n=== tools/list ===")
    for t in tools.get("result", {}).get("tools", []):
        print("-", t["name"])

    # 4. 调用工具
    print("\n=== tools/call -> %s | args: %s ===" % (tool, json.dumps(args, ensure_ascii=False)))
    send(p, {"jsonrpc": "2.0", "id": 3, "method": "tools/call",
             "params": {"name": tool, "arguments": args}})
    resp = read_msg(p)
    if resp is None:
        print("no response")
    elif "error" in resp:
        print("[JSON-RPC error]")
        print(json.dumps(resp["error"], ensure_ascii=False, indent=2))
    else:
        result = resp.get("result", {})
        if result.get("isError"):
            print("[tool isError=true]")
        for c in result.get("content", []):
            print(c.get("text", ""))

    p.stdin.close()
    try:
        p.wait(timeout=10)
    except subprocess.TimeoutExpired:
        p.kill()
    err = p.stderr.read()
    if err.strip():
        print("\n=== stderr ===")
        print(err)


if __name__ == "__main__":
    main()
