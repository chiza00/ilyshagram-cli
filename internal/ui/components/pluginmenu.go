package components

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ilyashagram/igcli/internal/plugins"
	"github.com/ilyashagram/igcli/internal/ui/theme"
)

// RunPluginCommandMsg asks the root to run one plugin command.
type RunPluginCommandMsg struct{ Command plugins.Command }

// ClosePluginMenuMsg closes the plugin menu.
type ClosePluginMenuMsg struct{}

// PluginMenu lists every command the installed Python plugins registered.
type PluginMenu struct {
	commands []plugins.Command
	cursor   int
	width    int
	height   int
}

func NewPluginMenu(commands []plugins.Command, width, height int) *PluginMenu {
	return &PluginMenu{commands: commands, width: width, height: height}
}

func (m *PluginMenu) Update(msg tea.Msg) (*PluginMenu, tea.Cmd) {
	kp, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch kp.String() {
	case "esc", "space":
		return nil, func() tea.Msg { return ClosePluginMenuMsg{} }
	case "j", "down":
		if m.cursor < len(m.commands)-1 {
			m.cursor++
		}
	case "k", "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "enter":
		if len(m.commands) > 0 {
			command := m.commands[m.cursor]
			return nil, func() tea.Msg { return RunPluginCommandMsg{Command: command} }
		}
	}
	return m, nil
}

func (m *PluginMenu) View() string {
	inner := m.width - 10
	if inner > 96 {
		inner = 96
	}
	if inner < 32 {
		inner = 32
	}
	var rows []string
	if len(m.commands) == 0 {
		rows = append(rows, "No plugin commands are installed.", "", "Put plugins in ~/.config/igcli/plugins and restart igcli.")
	} else {
		for i, c := range m.commands {
			marker := "  "
			if i == m.cursor {
				marker = "> "
			}
			title := c.Plugin + ": " + c.Title
			row := marker + title
			if c.Description != "" {
				row += "  " + c.Description
			}
			rows = append(rows, TruncateText(row, inner))
		}
	}
	hint := OverlayHint([][2]string{{"j/k", "move"}, {"enter", "run"}, {"esc", "close"}}, theme.T().SurfaceHelp)
	return RenderBox(strings.Join(rows, "\n"), "Plugins", "", hint, "", lipgloss.RoundedBorder(), nil, inner+2, 0)
}
