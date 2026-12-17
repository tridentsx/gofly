"""Regenerate Pine Ridge using the local Kaiju editor's stdio MCP server."""
import itertools
import json
import os
from pathlib import Path
import struct
import subprocess
import tempfile


def generate(editor, project, env):
    ids = itertools.count(1)
    with subprocess.Popen(
        [editor, "mcp", "--project", project], cwd="bin/kaiju", env=env,
        stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True
    ) as server:
        def request(method, params, notify=False):
            msg = dict(jsonrpc="2.0", method=method, params=params)
            if not notify:
                msg["id"] = next(ids)
            server.stdin.write(json.dumps(msg) + "\n")
            server.stdin.flush()
            if notify:
                return
            for line in server.stdout:
                reply = json.loads(line)
                if reply.get("id") == msg["id"]:
                    if "error" in reply:
                        raise RuntimeError(reply["error"])
                    return reply["result"]
            raise RuntimeError("Kaiju MCP disconnected")

        def tool(name, **arguments):
            result = request("tools/call", dict(name=name, arguments=arguments))
            if result.get("isError"):
                raise RuntimeError(result["content"])
            return result["structuredContent"]

        request("initialize", dict(protocolVersion="2025-03-26", capabilities={},
                                  clientInfo=dict(name="gofly", version="1")))
        request("notifications/initialized", {}, notify=True)
        session = tool("inspect", query="session")
        if session["mode"] != "headless" or Path(session["project"]["root"]) != project:
            raise RuntimeError("unexpected Kaiju session")
        raw = bytearray()
        script = Path("tools/ridge.lua").read_text()
        for first in range(-96, 97, 8):
            params = dict(first=first, last=min(96, first+7))
            for row in tool("execute", script=script, params=params)["value"]:
                raw.extend(struct.pack("<193H", *row))
        if len(raw) != 193*193*2:
            raise ValueError("incomplete grid")
        return raw


if __name__ == "__main__":
    editor = Path("bin/gofly-editor").resolve()
    with tempfile.TemporaryDirectory() as tmp:
        project = Path(tmp).resolve() / "Ridge"
        env = dict(os.environ, XDG_CACHE_HOME=tmp, XDG_CONFIG_HOME=tmp)
        subprocess.run([editor, f"-newproject={project}", "-projectname=Ridge"],
                       cwd="bin/kaiju", env=env, check=True)
        data = generate(editor, project, env)
        Path("internal/field/ridge.u16").write_bytes(data)
