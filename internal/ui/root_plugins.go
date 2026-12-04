package ui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/ilyashagram/igcli/internal/core"
	"github.com/ilyashagram/igcli/internal/core/project"
	"github.com/ilyashagram/igcli/internal/domain"
	"github.com/ilyashagram/igcli/internal/plugins"
	"github.com/ilyashagram/igcli/internal/ui/components"
)

// pluginDoneMsg carries what a plugin command returned.
type pluginDoneMsg struct {
	title string
	res   plugins.RunResult
	err   error
}

// openPluginMenu lists the commands registered by installed Python plugins.
func (m RootModel) openPluginMenu() (RootModel, tea.Cmd) {
	if m.plugins == nil || m.plugins.Count() == 0 {
		return m, func() tea.Msg {
			return StatusErrMsg{
				Text: "No plugins installed. Put a plugin in ~/.config/igcli/plugins and restart igcli.",
				Sev:  components.SeverityWarning,
			}
		}
	}
	commands := m.plugins.Commands()
	if len(commands) == 0 {
		return m, func() tea.Msg {
			return StatusErrMsg{Text: "The installed plugins registered no commands.", Sev: components.SeverityWarning}
		}
	}
	m.pluginMenu = components.NewPluginMenu(commands, m.width, m.height)
	return m, nil
}

func (m RootModel) runPluginCommand(command plugins.Command) (RootModel, tea.Cmd) {
	if m.plugins == nil || m.owner == nil {
		return m, nil
	}
	inv := plugins.Invocation{
		ChatID:       m.currentChatID,
		ChatTitle:    m.chat.Title(),
		MessageID:    m.chat.SelectedMessageID(),
		SelfID:       m.account.LoggedInUser.ID,
		SelfName:     m.account.LoggedInUser.Name,
		SelfUsername: m.account.LoggedInUser.Username,
	}
	if text, ok := m.chat.SelectedMessageText(); ok {
		inv.MessageText = text
	}
	host := &uiPluginHost{ctx: m.ctx, owner: m.owner}
	manager := m.plugins
	ctx := m.ctx
	return m, func() tea.Msg {
		res, err := manager.Run(ctx, command.Name, command.Plugin, inv, host)
		return pluginDoneMsg{title: command.Title, res: res, err: err}
	}
}

func (m RootModel) handlePluginDone(msg pluginDoneMsg) (RootModel, tea.Cmd) {
	var cmds []tea.Cmd
	for _, text := range msg.res.Notices {
		cmds = append(cmds, func() tea.Msg {
			return StatusErrMsg{Text: text, Sev: components.SeverityInfo}
		})
	}
	if msg.err != nil {
		cmds = append(cmds, func() tea.Msg {
			return StatusErrMsg{Text: "plugin " + msg.title + ": " + msg.err.Error(), Sev: components.SeverityError}
		})
		return m, tea.Batch(cmds...)
	}
	if msg.res.Output != "" {
		m.pluginOutput = components.NewPluginOutput("Plugin: "+msg.title, msg.res.Output, m.width, m.height)
	}
	return m, tea.Batch(cmds...)
}

// uiPluginHost is the narrow surface a plugin may use. It reads through the
// same owner every window uses, so permissions are enforced here and nothing
// reaches the MTProto client directly.
type uiPluginHost struct {
	ctx   context.Context
	owner Owner
}

func (h *uiPluginHost) Chats(ctx context.Context, limit int) ([]project.ChatRow, error) {
	rows, err := h.owner.Chats(ctx)
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(rows) > limit {
		rows = rows[:limit]
	}
	return rows, nil
}

func (h *uiPluginHost) History(ctx context.Context, chatID int64, before, limit int) ([]domain.Message, error) {
	return h.owner.History(ctx, domain.HistoryKey{ChatID: chatID}, before, limit)
}

func (h *uiPluginHost) Send(ctx context.Context, chatID int64, text string) error {
	return h.owner.Send(ctx, core.SendRequest{Ref: core.NewRef(), ChatID: chatID, Text: text})
}

func (h *uiPluginHost) GetUser(ctx context.Context, userID int64) (domain.User, error) {
	return h.owner.GetUser(ctx, userID)
}

func (h *uiPluginHost) Gifts(ctx context.Context, userID int64, offset string, limit int) (domain.GiftPage, error) {
	return h.owner.GetSavedGifts(ctx, userID, offset, limit)
}
