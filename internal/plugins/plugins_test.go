package plugins_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ilyashagram/igcli/internal/core/project"
	"github.com/ilyashagram/igcli/internal/domain"
	"github.com/ilyashagram/igcli/internal/plugins"
)

// fakeHost is the account side a plugin reaches through the manager.
type fakeHost struct {
	chats int
}

func (h *fakeHost) Chats(_ context.Context, limit int) ([]project.ChatRow, error) {
	rows := make([]project.ChatRow, 0, limit)
	for i := 0; i < limit && i < h.chats; i++ {
		rows = append(rows, project.ChatRow{ID: int64(100 + i), Title: "Chat", Kind: project.ChatKindUser, IsUser: true})
	}
	return rows, nil
}

func (h *fakeHost) History(_ context.Context, _ int64, _, _ int) ([]domain.Message, error) {
	return []domain.Message{{ID: 1, ChatID: 1, SenderName: "Ada", Text: "hello", Date: time.Unix(1, 0)}}, nil
}

func (h *fakeHost) Send(_ context.Context, _ int64, _ string) error { return nil }

func (h *fakeHost) GetUser(_ context.Context, userID int64) (domain.User, error) {
	return domain.User{ID: userID, FirstName: "Ada", LastName: "Lovelace", Username: "ada"}, nil
}

func (h *fakeHost) Gifts(_ context.Context, _ int64, _ string, _ int) (domain.GiftPage, error) {
	return domain.GiftPage{}, nil
}

// A plugin is a Python file: the manager starts it, reads the commands it
// registered, and lets it call back into the account through permissions.
func TestManagerLoadsAndRunsAPythonPlugin(t *testing.T) {
	if _, err := exec.LookPath("python"); err != nil {
		if _, err := exec.LookPath("python3"); err != nil {
			t.Skip("no Python interpreter")
		}
	}
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "probe")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{
  "name": "probe",
  "version": "1.0.0",
  "description": "test",
  "entry": "main.py",
  "permissions": ["read"]
}`
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	script := `from igcli_plugin import Plugin

plugin = Plugin("probe", version="1.0.0")


@plugin.command("echo", title="Echo")
def echo(ctx):
    chats = ctx.chats(limit=2)
    me = ctx.profile(ctx.self_id)
    return "chats=%d name=%s" % (len(chats), me.get("name"))


@plugin.command("history", title="History")
def history(ctx):
    messages = ctx.history(1, limit=1)
    if not messages:
        return "empty"
    return "sender=%s text=%s" % (messages[0].get("sender_name"), messages[0].get("text"))


if __name__ == "__main__":
    plugin.run()
`
	if err := os.WriteFile(filepath.Join(pluginDir, "main.py"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}

	manager := plugins.LoadDir(dir, nil)
	t.Cleanup(manager.Close)
	if manager.Count() != 1 {
		t.Fatalf("loaded %d plugins", manager.Count())
	}
	commands := manager.Commands()
	if len(commands) != 2 || commands[0].Name != "echo" || commands[1].Name != "history" || commands[0].Plugin != "probe" {
		t.Fatalf("commands: %+v", commands)
	}

	result, err := manager.Run(context.Background(), "echo", "probe", plugins.Invocation{SelfID: 7}, &fakeHost{chats: 2})
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "chats=2 name=Ada Lovelace" {
		t.Fatalf("output %q", result.Output)
	}

	result, err = manager.Run(context.Background(), "history", "probe", plugins.Invocation{}, &fakeHost{chats: 2})
	if err != nil {
		t.Fatal(err)
	}
	if result.Output != "sender=Ada text=hello" {
		t.Fatalf("history output %q", result.Output)
	}
}

// A manifest is the whole of a plugin's authority: without read, a read call
// comes back as an error rather than account data.
func TestManagerRefusesAnUndeclaredPermission(t *testing.T) {
	if _, err := exec.LookPath("python"); err != nil {
		if _, err := exec.LookPath("python3"); err != nil {
			t.Skip("no Python interpreter")
		}
	}
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "quiet")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"name":"quiet","version":"1","entry":"main.py","permissions":["ui"]}`
	if err := os.WriteFile(filepath.Join(pluginDir, "plugin.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	script := `from igcli_plugin import Plugin

plugin = Plugin("quiet")


@plugin.command("read")
def read(ctx):
    try:
        ctx.chats()
    except Exception as exc:
        return "denied: " + str(exc)
    return "allowed"


if __name__ == "__main__":
    plugin.run()
`
	if err := os.WriteFile(filepath.Join(pluginDir, "main.py"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}

	manager := plugins.LoadDir(dir, nil)
	t.Cleanup(manager.Close)
	result, err := manager.Run(context.Background(), "read", "quiet", plugins.Invocation{}, &fakeHost{chats: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.Output, "denied") {
		t.Fatalf("output %q", result.Output)
	}
}
