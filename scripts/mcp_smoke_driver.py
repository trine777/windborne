#!/usr/bin/env python3
"""MCP client driver for the windborne-mcp smoke run.

Speaks newline-delimited JSON-RPC over the server's stdio (a real MCP
client stand-in): initialize -> tools/list -> wallet_balance ->
forge_submit -> forge_status poll -> forge_result -> nail_upgrade ->
second status poll -> second forge_result -> an error-path probe.
Writes the full request/response transcript to evidence/.

Usage: mcp_smoke_driver.py <mcp-binary> <evidence-dir>
Env:   WINDBORNE_BASE_URL / WINDBORNE_PROVIDER_UID / WINDBORNE_PASSWORD
"""
import json
import os
import subprocess
import sys
import time

BINARY = sys.argv[1]
EVIDENCE = sys.argv[2]
os.makedirs(EVIDENCE, exist_ok=True)
TRANSCRIPT = open(os.path.join(EVIDENCE, "mcp_transcript.jsonl"), "w")

proc = subprocess.Popen(
    [BINARY], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
    stderr=open(os.path.join(EVIDENCE, "mcp_server_stderr.log"), "w"),
    text=True, bufsize=1, env=os.environ.copy(),
)

_next_id = [0]


def rpc(method, params=None, notification=False):
    msg = {"jsonrpc": "2.0", "method": method}
    if params is not None:
        msg["params"] = params
    if not notification:
        _next_id[0] += 1
        msg["id"] = _next_id[0]
    TRANSCRIPT.write(json.dumps({"dir": ">", "msg": msg}, ensure_ascii=False) + "\n")
    proc.stdin.write(json.dumps(msg) + "\n")
    proc.stdin.flush()
    if notification:
        return None
    line = proc.stdout.readline()
    if not line:
        raise RuntimeError(f"server closed stdout during {method}")
    resp = json.loads(line)
    TRANSCRIPT.write(json.dumps({"dir": "<", "msg": resp}, ensure_ascii=False) + "\n")
    TRANSCRIPT.flush()
    return resp


def call_tool(name, args, expect_error=False):
    resp = rpc("tools/call", {"name": name, "arguments": args})
    if "error" in resp:
        raise RuntimeError(f"{name}: protocol error {resp['error']}")
    result = resp["result"]
    text = result["content"][0]["text"]
    if result.get("isError"):
        if expect_error:
            return json.loads(text)
        raise RuntimeError(f"{name}: tool error: {text}")
    if expect_error:
        raise RuntimeError(f"{name}: expected an error result, got success: {text}")
    return json.loads(text)


def poll_forge(forge_id, budget_s=420):
    deadline = time.time() + budget_s
    while time.time() < deadline:
        view = call_tool("forge_status", {"forge_id": forge_id})
        print(f"  poll {forge_id[:8]}: status={view.get('status')} node={view.get('current_node')} "
              f"round={view.get('reforge_round')} tokens={view.get('tokens_spent')}", flush=True)
        if view.get("status") in ("done", "failed", "rejected"):
            return view
        time.sleep(3)
    raise RuntimeError(f"forge {forge_id} did not reach a terminal state in {budget_s}s")


def main():
    step = lambda s: print(f"\n== {s}", flush=True)

    step("initialize handshake")
    init = rpc("initialize", {"protocolVersion": "2025-06-18", "capabilities": {},
                              "clientInfo": {"name": "mcp-smoke", "version": "0"}})
    assert init["result"]["serverInfo"]["name"] == "windborne-mcp", init
    rpc("notifications/initialized", notification=True)

    step("tools/list")
    tools = rpc("tools/list")["result"]["tools"]
    names = sorted(t["name"] for t in tools)
    print("  tools:", names)
    assert names == ["forge_result", "forge_status", "forge_submit", "nail_upgrade", "wallet_balance"], names

    step("wallet_balance (pre-forge)")
    wallet = call_tool("wallet_balance", {})
    print("  wallet:", {k: wallet.get(k) for k in ("balance", "reserved", "available", "free_forge_quota")})
    json.dump(wallet, open(os.path.join(EVIDENCE, "wallet_before.json"), "w"), indent=2)

    step("forge_submit")
    submit = call_tool("forge_submit", {
        "intent_brief": "Forge a nail that summarises my daily notes into actionable items.",
        "idempotency_key": "mcp-smoke-forge-1",
    })
    print("  submitted:", submit["forge_id"], submit["status"])
    json.dump(submit, open(os.path.join(EVIDENCE, "forge_submit.json"), "w"), indent=2)

    step("forge_status poll until terminal")
    final = poll_forge(submit["forge_id"])
    json.dump(final, open(os.path.join(EVIDENCE, "forge_final_status.json"), "w"), indent=2)
    assert final["status"] == "done", f"forge ended {final}"
    assert final.get("skill_id"), final
    assert final.get("nodes_done") and final["nodes_done"][0] == "wind", final

    step("forge_result download")
    result = call_tool("forge_result", {"forge_id": submit["forge_id"], "output_dir": EVIDENCE})
    print("  artifact:", result["local_path"], result["bytes"], "bytes, nail:", result.get("nail"))
    json.dump(result, open(os.path.join(EVIDENCE, "forge_result.json"), "w"), indent=2)
    assert os.path.exists(result["local_path"]), result

    step("nail_upgrade (local pack -> new forge order)")
    upgrade = call_tool("nail_upgrade", {
        "nail_path": result["local_path"],
        "upgrade_brief": "Also group action items by owner and add a one-line executive summary at the top.",
        "idempotency_key": "mcp-smoke-upgrade-1",
    })
    print("  upgrade forge:", upgrade["forge_id"], "from", upgrade["upgraded_from"])
    json.dump(upgrade, open(os.path.join(EVIDENCE, "nail_upgrade_submit.json"), "w"), indent=2)
    assert upgrade["upgraded_from"]["forge_id"], upgrade

    step("second forge_status poll until terminal")
    final2 = poll_forge(upgrade["forge_id"])
    json.dump(final2, open(os.path.join(EVIDENCE, "upgrade_final_status.json"), "w"), indent=2)
    assert final2["status"] == "done", f"upgrade forge ended {final2}"

    step("second forge_result download (upgraded pack)")
    result2 = call_tool("forge_result", {"forge_id": upgrade["forge_id"], "output_dir": EVIDENCE})
    print("  upgraded artifact:", result2["local_path"], result2["bytes"], "bytes")
    json.dump(result2, open(os.path.join(EVIDENCE, "upgrade_result.json"), "w"), indent=2)
    assert os.path.exists(result2["local_path"]), result2

    step("error path: forge_status on a bogus id -> structured ErrNotFound")
    err = call_tool("forge_status", {"forge_id": "00000000-0000-0000-0000-000000000000"}, expect_error=True)
    print("  structured error:", err)
    json.dump(err, open(os.path.join(EVIDENCE, "error_path.json"), "w"), indent=2)
    assert err.get("error_code") == "ErrNotFound", err
    assert "advice" in err, err

    step("wallet_balance (post-forge, both forges billed)")
    wallet_after = call_tool("wallet_balance", {})
    print("  wallet:", {k: wallet_after.get(k) for k in ("balance", "reserved", "available", "free_forge_quota")})
    json.dump(wallet_after, open(os.path.join(EVIDENCE, "wallet_after.json"), "w"), indent=2)

    print("\nMCP SMOKE DRIVER PASSED")


try:
    main()
finally:
    TRANSCRIPT.close()
    proc.stdin.close()
    proc.wait(timeout=10)
