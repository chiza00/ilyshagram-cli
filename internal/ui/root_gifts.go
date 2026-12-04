package ui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/ilyashagram/igcli/internal/domain"
	"github.com/ilyashagram/igcli/internal/ui/components"
)

// giftsLoadedMsg carries a gift page back to the overlay that asked for it.
type giftsLoadedMsg struct {
	ask    int
	userID int64
	page   domain.GiftPage
	err    error
}

// openGifts replaces the profile with the gift list and starts loading it.
func (m RootModel) openGifts(userID int64, title string) (RootModel, tea.Cmd) {
	if m.owner == nil {
		return m, nil
	}
	m, closeCmd := m.closeProfile()
	m.giftsAsk++
	ask := m.giftsAsk
	m.giftsUserID = userID
	m.gifts = components.NewGiftsModel(userID, title, m.width, m.height)
	ctx, owner := m.ctx, m.owner
	load := func() tea.Msg {
		page, err := owner.GetSavedGifts(ctx, userID, "", 40)
		return giftsLoadedMsg{ask: ask, userID: userID, page: page, err: err}
	}
	return m, tea.Batch(closeCmd, load)
}

func (m RootModel) handleGiftsLoaded(msg giftsLoadedMsg) (RootModel, tea.Cmd) {
	if m.gifts == nil || msg.ask != m.giftsAsk || msg.userID != m.giftsUserID {
		return m, nil
	}
	if msg.err != nil {
		m.gifts.SetError(msg.err)
		return m, nil
	}
	m.gifts.SetPage(msg.page)
	return m, nil
}

// reloadGifts fetches the current page again after a successful action.
func (m RootModel) reloadGifts() tea.Cmd {
	if m.owner == nil || m.gifts == nil {
		return nil
	}
	ctx, owner, ask, userID := m.ctx, m.owner, m.giftsAsk, m.giftsUserID
	return func() tea.Msg {
		page, err := owner.GetSavedGifts(ctx, userID, "", 40)
		return giftsLoadedMsg{ask: ask, userID: userID, page: page, err: err}
	}
}

func (m RootModel) handleGiftAction(req components.GiftActionRequest) (RootModel, tea.Cmd) {
	if m.owner == nil || m.gifts == nil {
		return m, nil
	}
	ctx, owner := m.ctx, m.owner
	switch req.Action {
	case "show", "hide":
		unsave := req.Action == "hide"
		return m, tea.Batch(func() tea.Msg {
			if err := owner.SetGiftUnsaved(ctx, req.Gift, unsave); err != nil {
				return StatusErrMsg{Text: "gift: " + err.Error(), Sev: components.SeverityError}
			}
			return nil
		}, m.reloadGifts())
	case "convert":
		return m, tea.Batch(func() tea.Msg {
			ok, err := owner.ConvertGift(ctx, req.Gift)
			if err != nil {
				return StatusErrMsg{Text: "convert gift: " + err.Error(), Sev: components.SeverityError}
			}
			if !ok {
				return StatusErrMsg{Text: "The gift could not be converted.", Sev: components.SeverityWarning}
			}
			return nil
		}, m.reloadGifts())
	case "transfer":
		return m, tea.Batch(func() tea.Msg {
			if err := owner.TransferGift(ctx, req.Gift, req.Target); err != nil {
				return StatusErrMsg{Text: "transfer gift: " + err.Error(), Sev: components.SeverityError}
			}
			return nil
		}, m.reloadGifts())
	}
	return m, nil
}

// closeGifts removes the overlay and its request identity.
func (m *RootModel) closeGifts() {
	m.gifts = nil
	m.giftsAsk++
}
