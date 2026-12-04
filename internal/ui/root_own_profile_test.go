package ui

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyashagram/igcli/internal/store"
	"github.com/ilyashagram/igcli/internal/ui/components"
)

// g m is a global chord, and the person presses it from whichever pane has
// the focus. Each pane resolves its keys through the matcher, so the chord
// must finish there and reach the own-profile request.
func TestOwnProfile_TheChordAsksFromEveryPane(t *testing.T) {
	for name, focus := range map[string]Focus{"chat list": FocusChatList, "chat": FocusChat, "folders": FocusFolders} {
		t.Run(name, func(t *testing.T) {
			m := mainScreenModel().
				WithOwner(newOwnerStub(store.NewMemory())).
				WithContext(context.Background())
			m.focus = focus

			model, _ := m.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
			_, cmd := model.(RootModel).Update(tea.KeyPressMsg{Code: 'm', Text: "m"})

			require.NotNil(t, cmd, "g m did nothing")
			_, ok := cmd().(ownProfileMsg)
			assert.True(t, ok, "g m did not ask for the own profile")
		})
	}
}

func TestProfileEditorSave_RefreshesTheOwnProfile(t *testing.T) {
	m := mainScreenModel().
		WithOwner(newOwnerStub(store.NewMemory())).
		WithContext(context.Background())

	m, cmd := m.handleProfileEditorSave(components.ProfileEditorSaveRequest{
		FirstName: "Ada", LastName: "Lovelace", Bio: "math", Username: "ada",
	})

	require.NotNil(t, cmd)
	msg, ok := cmd().(ownProfileMsg)
	require.True(t, ok)
	assert.NoError(t, msg.err)
	assert.Equal(t, int64(1), msg.user.ID)
}
