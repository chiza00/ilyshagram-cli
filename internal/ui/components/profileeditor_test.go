package components

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyashagram/igcli/internal/domain"
)

func TestProfileEditor_StartsOnTheFirstField(t *testing.T) {
	e := NewProfileEditor(domain.User{FirstName: "Ada", LastName: "Lovelace", Bio: "math", Username: "ada"}, 100, 40)

	assert.Equal(t, 0, e.Focused())
	assert.Contains(t, e.View(), "First name")
	assert.Contains(t, e.View(), "Username")
}

func TestProfileEditor_AFirstSavesWhatTheFieldsHold(t *testing.T) {
	e := NewProfileEditor(domain.User{FirstName: "Ada", Username: "ada"}, 100, 40)

	_, cmd := e.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.Nil(t, cmd, "Enter on the first field moves instead of saving")

	_, cmd = e.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	_, cmd = e.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	_, cmd = e.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.NotNil(t, cmd)

	req, ok := cmd().(ProfileEditorSaveRequest)
	require.True(t, ok)
	assert.Equal(t, "Ada", req.FirstName)
	assert.Equal(t, "ada", req.Username)
	assert.Equal(t, "ada", req.PreviousUsername)
}

func TestProfileEditor_RefusesAnEmptyFirstName(t *testing.T) {
	e := NewProfileEditor(domain.User{FirstName: "Ada"}, 100, 40)
	e.fields[0].SetValue("  ")

	next, cmd := e.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})

	assert.Nil(t, cmd)
	assert.Contains(t, next.View(), "A first name is required.")
}
