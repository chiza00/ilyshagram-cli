from igcli_plugin import Plugin

plugin = Plugin("hello", version="1.0.0", description="Minimal igcli plugin")


@plugin.command("hello", title="Say hello", description="Show a toast and a result", args="none")
def hello(ctx):
    ctx.toast("Hello from the Python plugin")
    return "Hello, %s!\nThe plugin protocol is working." % (ctx.self_name or "there")


if __name__ == "__main__":
    plugin.run()
