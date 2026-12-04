package components

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ilyashagram/igcli/internal/domain"
)

func pressKey(code rune, text string) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code, Text: text}
}

// The loading view must render a full box before any gift has arrived. It
// used to pass height 0 to RenderBox and panic in the view.
func TestGifts_LoadingViewRenders(t *testing.T) {
	g := NewGiftsModel(1, "Ada", 100, 40)

	view := g.View()

	assert.Contains(t, view, "Loading gifts")
	assert.Contains(t, view, "Gifts - Ada")
}

func TestGifts_HideAndShowRequestTheOppositeOfTheGift(t *testing.T) {
	g := NewGiftsModel(1, "Ada", 100, 40)
	g.SetPage(domain.GiftPage{Gifts: []domain.Gift{{MsgID: 3, Title: "Ionic Dryer", Unsaved: false}}})

	_, cmd := g.Update(pressKey('s', "s"))
	require.NotNil(t, cmd)
	req, ok := cmd().(GiftActionRequest)
	require.True(t, ok)
	assert.Equal(t, "hide", req.Action)
	assert.Equal(t, 3, req.Gift.MsgID)

	g.SetPage(domain.GiftPage{Gifts: []domain.Gift{{MsgID: 3, Title: "Ionic Dryer", Unsaved: true}}})
	_, cmd = g.Update(pressKey('s', "s"))
	require.NotNil(t, cmd)
	req, ok = cmd().(GiftActionRequest)
	require.True(t, ok)
	assert.Equal(t, "show", req.Action)
}

func TestGifts_ConvertAsksBeforeSending(t *testing.T) {
	g := NewGiftsModel(1, "Ada", 100, 40)
	g.SetPage(domain.GiftPage{Gifts: []domain.Gift{{MsgID: 4, Title: "Star gift", ConvertStars: 50}}})

	_, cmd := g.Update(pressKey('c', "c"))
	assert.Nil(t, cmd)
	assert.Contains(t, g.View(), "Convert Star gift to 50 Stars? y/n")

	_, cmd = g.Update(pressKey('y', "y"))
	require.NotNil(t, cmd)
	req, ok := cmd().(GiftActionRequest)
	require.True(t, ok)
	assert.Equal(t, "convert", req.Action)
}

func TestGifts_TransferIsOfferedForATransferableCollectible(t *testing.T) {
	g := NewGiftsModel(1, "Ada", 100, 40)
	g.SetPage(domain.GiftPage{Gifts: []domain.Gift{{
		MsgID: 5, Title: "Ionic Dryer", Unique: true, CanTransfer: true, TransferStars: 25,
	}}})

	_, cmd := g.Update(pressKey('t', "t"))

	assert.Nil(t, cmd)
	assert.Contains(t, g.View(), "Transfer to")
	assert.True(t, strings.Contains(ansi.Strip(g.View()), "send"))
	assert.True(t, strings.Contains(ansi.Strip(g.View()), "back"))
}
