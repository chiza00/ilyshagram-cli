package components

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ilyashagram/igcli/internal/domain"
	"github.com/ilyashagram/igcli/internal/ui/theme"
)

// ProfileEditorSaveRequest carries the four editable profile fields.
type ProfileEditorSaveRequest struct {
	FirstName string
	LastName  string
	Bio       string
	Username  string
	// PreviousUsername is what the account had when the editor opened. The
	// root only sends a username change when the two differ.
	PreviousUsername string
}

// CloseProfileEditorMsg closes the editor without saving.
type CloseProfileEditorMsg struct{}

// ProfileEditor is the account's own profile form. It is deliberately four
// single-line fields: a terminal does not need a rich-text profile editor, and
// a long bio still wraps on the profile itself.
type ProfileEditor struct {
	fields [4]textinput.Model
	focus  int
	width  int
	height int
	err    string

	first, last, bio, username string
}

const (
	editorMargin = 3
	editorMaxW   = 64
)

func NewProfileEditor(user domain.User, width, height int) *ProfileEditor {
	e := &ProfileEditor{width: width, height: height}
	e.first, e.last, e.bio, e.username = user.FirstName, user.LastName, user.Bio, user.Username
	values := []string{e.first, e.last, e.bio, e.username}
	for i := range e.fields {
		ti := textinput.New()
		ti.SetValue(values[i])
		ti.CharLimit = 256
		ti.SetWidth(40)
		ti.Prompt = ""
		e.fields[i] = ti
	}
	e.fields[e.focus].Focus()
	return e
}

func (e *ProfileEditor) Focused() int { return e.focus }

func (e *ProfileEditor) value(i int) string { return strings.TrimSpace(e.fields[i].Value()) }

func (e *ProfileEditor) Update(msg tea.Msg) (*ProfileEditor, tea.Cmd) {
	kp, ok := msg.(tea.KeyPressMsg)
	if !ok {
		var cmd tea.Cmd
		e.fields[e.focus], cmd = e.fields[e.focus].Update(msg)
		return e, cmd
	}
	switch kp.String() {
	case "esc":
		return nil, func() tea.Msg { return CloseProfileEditorMsg{} }
	case "tab", "down":
		e.move(1)
		return e, nil
	case "shift+tab", "up":
		e.move(-1)
		return e, nil
	case "enter":
		if e.focus < len(e.fields)-1 {
			e.move(1)
			return e, nil
		}
		return e.save()
	case "ctrl+s":
		return e.save()
	}
	var cmd tea.Cmd
	e.fields[e.focus], cmd = e.fields[e.focus].Update(msg)
	return e, cmd
}

func (e *ProfileEditor) move(delta int) {
	e.fields[e.focus].Blur()
	e.focus = (e.focus + delta + len(e.fields)) % len(e.fields)
	e.fields[e.focus].Focus()
	e.fields[e.focus].CursorEnd()
}

func (e *ProfileEditor) save() (*ProfileEditor, tea.Cmd) {
	first := e.value(0)
	if first == "" {
		e.err = "A first name is required."
		return e, nil
	}
	req := ProfileEditorSaveRequest{
		FirstName:        first,
		LastName:         e.value(1),
		Bio:              e.value(2),
		Username:         strings.TrimPrefix(e.value(3), "@"),
		PreviousUsername: e.username,
	}
	return nil, func() tea.Msg { return req }
}

func (e *ProfileEditor) innerWidth() int {
	w := e.width - 2*editorMargin - 2
	if w > editorMaxW {
		w = editorMaxW
	}
	if w < 24 {
		w = 24
	}
	return w
}

func (e *ProfileEditor) View() string {
	labels := []string{"First name", "Last name", "Bio", "Username"}
	var rows []string
	inner := e.innerWidth()
	for i, ti := range e.fields {
		marker := "  "
		if i == e.focus {
			marker = "> "
		}
		label := theme.S().HelpDesc.Render(labels[i])
		value := ti.View()
		if i == e.focus {
			value = theme.S().HelpKey.Render(value)
		} else {
			value = theme.S().HelpDesc.Render(value)
		}
		row := marker + label + theme.Pad(1) + value
		rows = append(rows, TruncateText(row, inner))
	}
	if e.err != "" {
		rows = append(rows, "", theme.S().HelpFaint.Render(e.err))
	}
	hint := OverlayHint([][2]string{
		{"tab", "next"}, {"enter", "next/save"}, {"ctrl+s", "save"}, {"esc", "cancel"},
	}, theme.T().SurfaceHelp)
	outerW := inner + 2
	box := RenderBox(strings.Join(rows, "\n"), "Edit profile", "", hint, "", lipgloss.RoundedBorder(), nil, outerW, 0)
	return box
}
