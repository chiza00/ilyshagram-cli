// Package plugins runs small Python programs that extend igcli. A plugin is a
// directory with plugin.json and an entry script; it speaks JSON Lines over
// stdin/stdout, and the host keeps the protocol and permissions out of the
// plugin's way.
package plugins

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"

	"github.com/ilyashagram/igcli/internal/core/project"
	"github.com/ilyashagram/igcli/internal/domain"
)

//go:embed sdk/igcli_plugin.py
var sdkFS embed.FS

// Manifest is plugin.json.
type Manifest struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	Entry       string   `json:"entry"`
	Permissions []string `json:"permissions"`
}

// Command is one command a plugin registered at startup.
type Command struct {
	Plugin      string
	PluginTitle string
	Name        string
	Title       string
	Description string
	Args        string // none | text
}

// Invocation is what the plugin sees about the open chat.
type Invocation struct {
	ChatID       int64
	ChatTitle    string
	MessageID    int
	MessageText  string
	SelfID       int64
	SelfName     string
	SelfUsername string
}

// RunResult is what one command produced.
type RunResult struct {
	Output  string
	Notices []string
}

// Host is the safe API a plugin may call. The client implements it through
// the account owner; the manager enforces manifest permissions first.
type Host interface {
	Chats(ctx context.Context, limit int) ([]project.ChatRow, error)
	History(ctx context.Context, chatID int64, before, limit int) ([]domain.Message, error)
	Send(ctx context.Context, chatID int64, text string) error
	GetUser(ctx context.Context, userID int64) (domain.User, error)
	Gifts(ctx context.Context, userID int64, offset string, limit int) (domain.GiftPage, error)
}

// Manager owns the installed plugin processes.
type Manager struct {
	dir    string
	log    *zap.Logger
	sdkDir string
	python string
	args   []string

	mu      sync.Mutex
	plugins []*pluginProcess
	byCmd   map[string]*pluginProcess
	closed  bool
}

type pluginProcess struct {
	manifest Manifest
	dir      string
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	lines    chan []byte
	stderr   *bytes.Buffer
	nextID   atomic.Int64
	commands []Command
}

type wireMessage struct {
	JSONRPC string          `json:"jsonrpc,omitempty"`
	ID      int64           `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *wireError      `json:"error,omitempty"`
}

type wireError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type helloResult struct {
	Name     string         `json:"name"`
	Version  string         `json:"version"`
	Commands []helloCommand `json:"commands"`
}

type helloCommand struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Args        string `json:"args"`
}

// DefaultDir is where igcli looks for user plugins.
func DefaultDir() string {
	if d := strings.TrimSpace(os.Getenv("IGCLI_PLUGINS_DIR")); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "igcli", "plugins")
}

// LoadDir starts every valid plugin in dir and returns their commands. A bad
// plugin is logged and skipped; one broken plugin does not stop the client.
func LoadDir(dir string, log *zap.Logger) *Manager {
	if dir != "" {
		if abs, err := filepath.Abs(dir); err == nil {
			dir = abs
		}
	}
	m := &Manager{dir: dir, log: log, byCmd: make(map[string]*pluginProcess)}
	if log == nil {
		m.log = zap.NewNop()
	}
	if dir == "" {
		return m
	}
	m.sdkDir = writeSDK(m.log)
	m.python, m.args = findPython()
	if m.python == "" {
		if entries, _ := os.ReadDir(dir); len(entries) > 0 {
			m.log.Warn("plugins are installed but no Python interpreter was found")
		}
		return m
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return m
	}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		p, err := m.loadOne(filepath.Join(dir, entry.Name()))
		if err != nil {
			m.log.Warn("plugin skipped", zap.String("dir", entry.Name()), zap.Error(err))
			continue
		}
		m.plugins = append(m.plugins, p)
		for _, c := range p.commands {
			m.byCmd[c.Plugin+":"+c.Name] = p
		}
	}
	return m
}

func (m *Manager) loadOne(dir string) (*pluginProcess, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "plugin.json"))
	if err != nil {
		return nil, err
	}
	var manifest Manifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return nil, fmt.Errorf("plugin.json: %w", err)
	}
	if strings.TrimSpace(manifest.Name) == "" {
		manifest.Name = filepath.Base(dir)
	}
	if manifest.Entry == "" {
		manifest.Entry = "main.py"
	}
	entry := filepath.Join(dir, manifest.Entry)
	if _, err := os.Stat(entry); err != nil {
		return nil, fmt.Errorf("entry %s: %w", manifest.Entry, err)
	}
	p := &pluginProcess{manifest: manifest, dir: dir}
	if err := p.start(m); err != nil {
		return nil, err
	}
	res, err := p.handshake(m)
	if err != nil {
		p.stop()
		return nil, err
	}
	for _, c := range res.Commands {
		if strings.TrimSpace(c.Name) == "" {
			continue
		}
		if c.Title == "" {
			c.Title = c.Name
		}
		if c.Args != "text" {
			c.Args = "none"
		}
		p.commands = append(p.commands, Command{
			Plugin:      manifest.Name,
			PluginTitle: manifest.Name,
			Name:        c.Name,
			Title:       c.Title,
			Description: c.Description,
			Args:        c.Args,
		})
	}
	sort.Slice(p.commands, func(i, j int) bool { return p.commands[i].Name < p.commands[j].Name })
	return p, nil
}

func (m *Manager) count() int { return len(m.plugins) }

// Commands lists every command the loaded plugins registered.
func (m *Manager) Commands() []Command {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Command
	for _, p := range m.plugins {
		out = append(out, p.commands...)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Plugin != out[j].Plugin {
			return out[i].Plugin < out[j].Plugin
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Count says how many plugins are loaded, for diagnostics.
func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.plugins)
}

// Run starts the plugin that owns command and runs one command. Commands are
// serialized: a plugin gets one host call at a time.
func (m *Manager) Run(ctx context.Context, command, pluginName string, inv Invocation, host Host) (RunResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return RunResult{}, errors.New("plugins are closed")
	}
	p := m.byCmd[pluginName+":"+command]
	if p == nil {
		return RunResult{}, fmt.Errorf("plugin command %s:%s is not loaded", pluginName, command)
	}
	if p.cmd == nil || p.cmd.Process == nil {
		if err := p.start(m); err != nil {
			return RunResult{}, err
		}
	}
	params := map[string]any{
		"command": command,
		"context": map[string]any{
			"chat_id":      inv.ChatID,
			"chat_title":   inv.ChatTitle,
			"message_id":   inv.MessageID,
			"message_text": inv.MessageText,
			"self": map[string]any{
				"id":       inv.SelfID,
				"name":     inv.SelfName,
				"username": inv.SelfUsername,
			},
		},
	}
	res, notices, err := p.request(ctx, m, host, "command.run", params)
	if err != nil {
		return RunResult{Notices: notices}, err
	}
	return RunResult{Output: renderResult(res), Notices: notices}, nil
}

// Close stops every plugin process.
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	m.closed = true
	for _, p := range m.plugins {
		p.stop()
	}
	if m.sdkDir != "" {
		_ = os.RemoveAll(m.sdkDir)
	}
}

func (p *pluginProcess) start(m *Manager) error {
	if p.cmd != nil && p.cmd.Process != nil {
		return nil
	}
	entry := filepath.Join(p.dir, p.manifest.Entry)
	args := append(append([]string{}, m.args...), "-u", entry)
	cmd := exec.Command(m.python, args...)
	cmd.Dir = p.dir
	env := os.Environ()
	if m.sdkDir != "" {
		sdkPath := m.sdkDir
		if existing := os.Getenv("PYTHONPATH"); existing != "" {
			sdkPath += string(os.PathListSeparator) + existing
		}
		env = append(env, "PYTHONPATH="+sdkPath)
	}
	cmd.Env = env
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr := &bytes.Buffer{}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	p.cmd = cmd
	p.stdin = stdin
	p.stderr = stderr
	p.lines = make(chan []byte, 16)
	p.nextID.Store(1000)
	go func() {
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			p.lines <- append([]byte(nil), scanner.Bytes()...)
		}
		close(p.lines)
	}()
	return nil
}

func (p *pluginProcess) stop() {
	if p.stdin != nil {
		_ = p.stdin.Close()
	}
	if p.cmd != nil && p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
		_ = p.cmd.Wait()
	}
	p.cmd = nil
	p.stdin = nil
}

func (p *pluginProcess) handshake(m *Manager) (helloResult, error) {
	res, _, err := p.request(context.Background(), m, nil, "hello", map[string]any{
		"protocol": 1,
		"host":     "igcli",
	})
	if err != nil {
		return helloResult{}, err
	}
	var out helloResult
	if err := json.Unmarshal(res, &out); err != nil {
		return helloResult{}, fmt.Errorf("hello: %w", err)
	}
	return out, nil
}

func (p *pluginProcess) request(ctx context.Context, m *Manager, host Host, method string, params any) (json.RawMessage, []string, error) {
	id := p.nextID.Add(1)
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
		"params":  params,
	})
	if err != nil {
		return nil, nil, err
	}
	if _, err := p.stdin.Write(append(body, '\n')); err != nil {
		return nil, nil, err
	}
	var notices []string
	timeout := time.NewTimer(20 * time.Second)
	defer timeout.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, notices, ctx.Err()
		case <-timeout.C:
			return nil, notices, errors.New("plugin did not answer in time")
		case line, ok := <-p.lines:
			if !ok {
				detail := strings.TrimSpace(p.stderr.String())
				if detail != "" {
					return nil, notices, fmt.Errorf("plugin %s exited: %s", p.manifest.Name, detail)
				}
				return nil, notices, fmt.Errorf("plugin %s exited", p.manifest.Name)
			}
			var msg wireMessage
			if err := json.Unmarshal(line, &msg); err != nil {
				continue
			}
			if msg.Method != "" {
				if err := p.answerHost(ctx, m, host, msg, &notices); err != nil {
					p.writeError(msg.ID, err)
				}
				continue
			}
			if msg.ID != id {
				continue
			}
			if msg.Error != nil {
				return nil, notices, errors.New(msg.Error.Message)
			}
			return msg.Result, notices, nil
		}
	}
}

func (p *pluginProcess) answerHost(ctx context.Context, m *Manager, host Host, msg wireMessage, notices *[]string) error {
	if host == nil {
		return errors.New("the host is not available during startup")
	}
	var params map[string]any
	if len(msg.Params) > 0 {
		_ = json.Unmarshal(msg.Params, &params)
	}
	allowed := false
	switch msg.Method {
	case "chats.list", "messages.history", "profile.get", "gifts.list":
		allowed = p.hasPermission("read")
	case "messages.send":
		allowed = p.hasPermission("send")
	case "ui.toast":
		allowed = p.hasPermission("ui")
	default:
		return fmt.Errorf("unknown host method %q", msg.Method)
	}
	if !allowed {
		return fmt.Errorf("plugin %s lacks permission for %s", p.manifest.Name, msg.Method)
	}
	var result any
	var err error
	switch msg.Method {
	case "ui.toast":
		text, _ := params["text"].(string)
		if text != "" {
			*notices = append(*notices, text)
		}
		result = true
	case "chats.list":
		limit := intParam(params, "limit", 30)
		var rows []project.ChatRow
		rows, err = host.Chats(ctx, limit)
		result = chatRowsForPlugin(rows)
	case "messages.history":
		var messages []domain.Message
		messages, err = host.History(ctx, int64Param(params, "chat_id"), intParam(params, "before", 0), intParam(params, "limit", 20))
		result = messagesForPlugin(messages)
	case "messages.send":
		err = host.Send(ctx, int64Param(params, "chat_id"), stringParam(params, "text"))
		result = err == nil
	case "profile.get":
		var user domain.User
		user, err = host.GetUser(ctx, int64Param(params, "user_id"))
		result = userForPlugin(user)
	case "gifts.list":
		var page domain.GiftPage
		page, err = host.Gifts(ctx, int64Param(params, "user_id"), stringParam(params, "offset"), intParam(params, "limit", 30))
		result = giftPageForPlugin(page)
	}
	if err != nil {
		return err
	}
	return p.writeResponse(msg.ID, result)
}

func (p *pluginProcess) hasPermission(name string) bool {
	for _, p := range p.manifest.Permissions {
		if p == name || p == "*" {
			return true
		}
	}
	return false
}

func (p *pluginProcess) writeResponse(id int64, result any) error {
	return p.writeJSON(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
}

func (p *pluginProcess) writeError(id int64, err error) {
	_ = p.writeJSON(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"error":   map[string]any{"code": -32000, "message": err.Error()},
	})
}

func (p *pluginProcess) writeJSON(v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = p.stdin.Write(append(body, '\n'))
	return err
}

func renderResult(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, raw, "", "  "); err == nil {
		return buf.String()
	}
	return string(raw)
}

func findPython() (string, []string) {
	for _, name := range []string{"python", "python3"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	if path, err := exec.LookPath("py"); err == nil {
		return path, []string{"-3"}
	}
	return "", nil
}

func writeSDK(log *zap.Logger) string {
	dir, err := os.MkdirTemp("", "igcli-plugin-sdk-")
	if err != nil {
		return ""
	}
	body, err := sdkFS.ReadFile("sdk/igcli_plugin.py")
	if err != nil {
		return ""
	}
	if err := os.WriteFile(filepath.Join(dir, "igcli_plugin.py"), body, 0o600); err != nil {
		log.Warn("plugin SDK could not be written", zap.Error(err))
		return ""
	}
	return dir
}

func intParam(params map[string]any, key string, fallback int) int {
	if v, ok := params[key].(float64); ok {
		return int(v)
	}
	return fallback
}

func int64Param(params map[string]any, key string) int64 {
	if v, ok := params[key].(float64); ok {
		return int64(v)
	}
	return 0
}

func stringParam(params map[string]any, key string) string {
	if v, ok := params[key].(string); ok {
		return v
	}
	return ""
}
