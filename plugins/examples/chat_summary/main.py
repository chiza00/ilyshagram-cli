from collections import Counter
from igcli_plugin import Plugin

plugin = Plugin("chat_summary", version="1.0.0", description="A read-only chat summary")


@plugin.command("summary", title="Summarize this chat", description="Count recent messages and senders", args="none")
def summary(ctx):
    if not ctx.chat_id:
        return "Open a chat first."
    messages = ctx.history(ctx.chat_id, limit=50)
    senders = Counter((m.get("sender_name") or "unknown") for m in messages)
    lines = ["Recent messages: %d" % len(messages), "Most active senders:"]
    for name, count in senders.most_common(5):
        lines.append("  %s: %d" % (name, count))
    return "\n".join(lines)


if __name__ == "__main__":
    plugin.run()
