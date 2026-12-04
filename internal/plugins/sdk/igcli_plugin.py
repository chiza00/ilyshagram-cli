"""Small Python SDK for igcli plugins.

A plugin is any Python file that creates a Plugin, registers commands with
@plugin.command, and calls plugin.run(). The host speaks JSON Lines on stdin
and stdout; this module keeps that wire out of the plugin's way and redirects
ordinary print() to stderr so a stray line cannot corrupt the protocol.
"""

import json
import sys
import traceback
from dataclasses import dataclass, field
from typing import Any, Callable, Dict, List, Optional


@dataclass
class Command:
    name: str
    title: str
    description: str = ""
    args: str = "none"  # none | text
    handler: Optional[Callable[["Context"], Any]] = None


@dataclass
class Context:
    plugin: "Plugin"
    command: str
    chat_id: int = 0
    chat_title: str = ""
    message_id: int = 0
    message_text: str = ""
    self_id: int = 0
    self_name: str = ""
    self_username: str = ""
    _api: Any = None

    def toast(self, text: str) -> None:
        """Ask igcli to show a short notice."""
        self._api("ui.toast", {"text": str(text)})

    def chats(self, limit: int = 30) -> List[Dict[str, Any]]:
        return self._api("chats.list", {"limit": limit})

    def history(self, chat_id: int, before: int = 0, limit: int = 20) -> List[Dict[str, Any]]:
        return self._api("messages.history", {"chat_id": chat_id, "before": before, "limit": limit})

    def send(self, chat_id: int, text: str) -> None:
        """Queue a message. The manifest must list the `send` permission."""
        self._api("messages.send", {"chat_id": chat_id, "text": text})

    def profile(self, user_id: int) -> Dict[str, Any]:
        return self._api("profile.get", {"user_id": user_id})

    def gifts(self, user_id: int = 0, offset: str = "", limit: int = 30) -> Dict[str, Any]:
        return self._api("gifts.list", {"user_id": user_id, "offset": offset, "limit": limit})


class Plugin:
    protocol = 1

    def __init__(self, name: str, version: str = "1.0", description: str = ""):
        self.name = name
        self.version = version
        self.description = description
        self.commands: Dict[str, Command] = {}

    def command(self, name: str, title: str = "", description: str = "", args: str = "none"):
        def register(fn: Callable[[Context], Any]):
            self.commands[name] = Command(
                name=name,
                title=title or name,
                description=description,
                args=args if args in ("none", "text") else "none",
                handler=fn,
            )
            return fn

        return register

    # JSON RPC helpers -----------------------------------------------------

    def _send(self, payload: Dict[str, Any]) -> None:
        sys.__stdout__.write(json.dumps(payload, ensure_ascii=False) + "\n")
        sys.__stdout__.flush()

    def _api(self, method: str, params: Dict[str, Any]) -> Any:
        self._next_id -= 1
        request_id = self._next_id
        self._send({"jsonrpc": "2.0", "id": request_id, "method": method, "params": params})
        while True:
            line = sys.__stdin__.readline()
            if not line:
                raise RuntimeError("igcli closed the plugin connection")
            msg = json.loads(line)
            if msg.get("id") == request_id and ("result" in msg or "error" in msg):
                if "error" in msg:
                    raise RuntimeError(msg["error"].get("message", "host error"))
                return msg.get("result")
            # The host only sends requests before a command result; if one
            # arrives while a plugin is waiting, answer it defensively.
            if msg.get("method"):
                self._answer_host(msg)
            else:
                # A stale response: ignore it rather than confusing the caller.
                continue

    def _answer_host(self, msg: Dict[str, Any]) -> None:
        self._send({
            "jsonrpc": "2.0",
            "id": msg.get("id"),
            "error": {"code": -32601, "message": "unsupported SDK call"},
        })

    def run(self) -> None:
        # Keep protocol stdout clean even if the plugin uses print().
        self._real_stdout = sys.stdout
        sys.stdout = sys.stderr
        self._next_id = 0

        line = sys.__stdin__.readline()
        if not line:
            return
        hello = json.loads(line)
        if hello.get("method") != "hello":
            return
        self._send({
            "jsonrpc": "2.0",
            "id": hello.get("id"),
            "result": {
                "name": self.name,
                "version": self.version,
                "commands": [
                    {
                        "name": c.name,
                        "title": c.title,
                        "description": c.description,
                        "args": c.args,
                    }
                    for c in self.commands.values()
                ],
            },
        })

        while True:
            line = sys.__stdin__.readline()
            if not line:
                return
            try:
                msg = json.loads(line)
            except json.JSONDecodeError:
                continue
            method = msg.get("method")
            request_id = msg.get("id")
            if method == "command.run":
                params = msg.get("params") or {}
                name = params.get("command", "")
                command = self.commands.get(name)
                if command is None:
                    self._send({
                        "jsonrpc": "2.0",
                        "id": request_id,
                        "error": {"code": -32601, "message": "unknown command: " + name},
                    })
                    continue
                ctx = Context(plugin=self, command=name, _api=self._api)
                c = params.get("context") or {}
                ctx.chat_id = int(c.get("chat_id") or 0)
                ctx.chat_title = str(c.get("chat_title") or "")
                ctx.message_id = int(c.get("message_id") or 0)
                ctx.message_text = str(c.get("message_text") or "")
                me = c.get("self") or {}
                ctx.self_id = int(me.get("id") or 0)
                ctx.self_name = str(me.get("name") or "")
                ctx.self_username = str(me.get("username") or "")
                try:
                    result = command.handler(ctx) if command.handler else ""
                    self._send({"jsonrpc": "2.0", "id": request_id, "result": result})
                except Exception as exc:  # noqa: BLE001 - report plugin errors to the host
                    traceback.print_exc(file=sys.stderr)
                    self._send({
                        "jsonrpc": "2.0",
                        "id": request_id,
                        "error": {"code": -32000, "message": str(exc)},
                    })
            elif method == "shutdown":
                return
