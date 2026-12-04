package components

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ilyashagram/igcli/internal/ui/theme"
)

// ClosePluginOutputMsg closes a plugin result.
type ClosePluginOutputMsg struct{}

// PluginOutput shows what a plugin returned. It is deliberately read-only: a
// plugin's place to act is its host API, not a live panel in the client.
type PluginOutput struct {
	title  string
	lines  []string
	top    int
	width  int
	height int
}

func NewPluginOutput(title, text string, width, height int) *PluginOutput {
	inner := width - 12
	if inner > 100 {
		inner = 100
	}
	if inner < 30 {
		inner = 30
	}
	var lines []string
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if raw == "" {
			lines = append(lines, "")
			continue
		}
		for len(raw) > inner {
			lines = append(lines, raw[:inner])
			raw = raw[inner:]
		}
		lines = append(lines, raw)
	}
	return &PluginOutput{title: title, lines: lines, width: width, height: height}
}

func (p *PluginOutput) Update(msg tea.Msg) (*PluginOutput, tea.Cmd) {
	kp, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return p, nil
	}
	switch kp.String() {
	case "esc", "space", "enter":
		return nil, func() tea.Msg { return ClosePluginOutputMsg{} }
	case "j", "down":
		if p.top < len(p.lines)-p.viewHeight() {
			p.top++
		}
	case "k", "up":
		if p.top > 0 {
			p.top--
		}
	}
	return p, nil
}

func (p *PluginOutput) viewHeight() int {
	h := p.height - 8
	if h < 3 {
		h = 3
	}
	return h
}

func (p *PluginOutput) View() string {
	inner := p.width - 12
	if inner > 100 {
		inner = 100
	}
	if inner < 30 {
		inner = 30
	}
	end := p.top + p.viewHeight()
	if end > len(p.lines) {
		end = len(p.lines)
	}
	visible := p.lines[p.top:end]
	hint := OverlayHint([][2]string{{"j/k", "scroll"}, {"esc", "close"}}, theme.T().SurfaceHelp)
	return RenderBox(strings.Join(visible, "\n"), p.title, "", hint, "", lipgloss.RoundedBorder(), nil, inner+2, 0)
}
