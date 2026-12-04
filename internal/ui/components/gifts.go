package components

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/ilyashagram/igcli/internal/domain"
	"github.com/ilyashagram/igcli/internal/ui/theme"
)

// GiftActionRequest asks the root to perform one gift action.
type GiftActionRequest struct {
	Gift   domain.Gift
	Action string // show, hide, convert, transfer
	Target string
}

// CloseGiftsMsg closes the gift list.
type CloseGiftsMsg struct{}

// GiftsModel is the gift list and detail overlay. It keeps no Telegram client:
// the root loads pages and performs the actions, and passes the answers back.
type GiftsModel struct {
	userID   int64
	title    string
	gifts    []domain.Gift
	cursor   int
	width    int
	height   int
	loading  bool
	err      string
	status   string
	mode     giftMode
	confirm  string
	transfer textinput.Model
}

type giftMode int

const (
	giftList giftMode = iota
	giftConfirmConvert
	giftTransfer
)

func NewGiftsModel(userID int64, title string, width, height int) *GiftsModel {
	if strings.TrimSpace(title) == "" {
		title = "Gifts"
	}
	ti := textinput.New()
	ti.Placeholder = "@username"
	ti.CharLimit = 32
	ti.SetWidth(30)
	return &GiftsModel{userID: userID, title: title, width: width, height: height, loading: true, transfer: ti}
}

func (g *GiftsModel) UserID() int64 { return g.userID }
func (g *GiftsModel) Loading() bool { return g.loading }

func (g *GiftsModel) SetPage(page domain.GiftPage) {
	g.gifts = page.Gifts
	g.loading = false
	if page.Count > 0 && g.title == "" {
		g.title = "Gifts"
	}
	if g.cursor >= len(g.gifts) {
		g.cursor = max(0, len(g.gifts)-1)
	}
}

func (g *GiftsModel) SetError(err error) {
	g.loading = false
	if err == nil {
		g.err = ""
		return
	}
	g.err = err.Error()
}

func (g *GiftsModel) SetStatus(text string) { g.status = text }

func (g *GiftsModel) Selected() (domain.Gift, bool) {
	if g.cursor < 0 || g.cursor >= len(g.gifts) {
		return domain.Gift{}, false
	}
	return g.gifts[g.cursor], true
}

func (g *GiftsModel) Update(msg tea.Msg) (*GiftsModel, tea.Cmd) {
	kp, ok := msg.(tea.KeyPressMsg)
	if !ok {
		if g.mode == giftTransfer {
			var cmd tea.Cmd
			g.transfer, cmd = g.transfer.Update(msg)
			return g, cmd
		}
		return g, nil
	}
	if g.mode == giftTransfer {
		switch kp.String() {
		case "esc":
			g.mode = giftList
			g.transfer.Blur()
			return g, nil
		case "enter":
			target := strings.TrimSpace(g.transfer.Value())
			gift, ok := g.Selected()
			if !ok || target == "" {
				return g, nil
			}
			g.mode = giftList
			g.transfer.Blur()
			return g, func() tea.Msg {
				return GiftActionRequest{Gift: gift, Action: "transfer", Target: target}
			}
		}
		var cmd tea.Cmd
		g.transfer, cmd = g.transfer.Update(msg)
		return g, cmd
	}
	if g.mode == giftConfirmConvert {
		switch strings.ToLower(kp.String()) {
		case "y":
			gift, ok := g.Selected()
			g.mode = giftList
			if !ok {
				return g, nil
			}
			return g, func() tea.Msg { return GiftActionRequest{Gift: gift, Action: "convert"} }
		case "n", "esc":
			g.mode = giftList
			return g, nil
		}
		return g, nil
	}
	switch kp.String() {
	case "esc", "space":
		return nil, func() tea.Msg { return CloseGiftsMsg{} }
	case "j", "down":
		if g.cursor < len(g.gifts)-1 {
			g.cursor++
		}
	case "k", "up":
		if g.cursor > 0 {
			g.cursor--
		}
	case "s":
		if gift, ok := g.Selected(); ok {
			action := "hide"
			if gift.Unsaved {
				action = "show"
			}
			return g, func() tea.Msg { return GiftActionRequest{Gift: gift, Action: action} }
		}
	case "c":
		if gift, ok := g.Selected(); ok && !gift.Unique && gift.ConvertStars > 0 {
			g.mode = giftConfirmConvert
		}
	case "t":
		if gift, ok := g.Selected(); ok && gift.Unique && gift.CanTransfer {
			g.mode = giftTransfer
			g.transfer.SetValue("")
			g.transfer.Focus()
		}
	}
	return g, nil
}

func (g *GiftsModel) innerWidth() int {
	w := g.width - 8
	if w > 110 {
		w = 110
	}
	if w < 30 {
		w = 30
	}
	return w
}

func (g *GiftsModel) View() string {
	inner := g.innerWidth()
	var rows []string
	switch {
	case g.loading:
		rows = append(rows, "Loading gifts...")
	case g.err != "":
		rows = append(rows, "Could not load gifts: "+g.err)
	case len(g.gifts) == 0:
		rows = append(rows, "No gifts on this profile.")
	default:
		for i, gift := range g.gifts {
			marker := "  "
			if i == g.cursor {
				marker = "> "
			}
			line := fmt.Sprintf("%s[%d] %s", marker, i+1, gift.GiftLabel())
			if gift.Unique {
				line += fmt.Sprintf("  NFT #%d", gift.Number)
			} else {
				line += "  regular"
			}
			if gift.Sender != "" {
				line += "  from " + gift.Sender
			}
			if gift.PinnedToTop {
				line += "  [pinned]"
			}
			if gift.Unsaved {
				line += "  [hidden]"
			}
			rows = append(rows, TruncateText(line, inner))
		}
		if gift, ok := g.Selected(); ok {
			rows = append(rows, "", theme.S().HelpFaint.Render(strings.Repeat("-", min(inner, 40))))
			for _, line := range giftDetailLines(gift, inner) {
				rows = append(rows, line)
			}
		}
	}
	if g.mode == giftConfirmConvert {
		if gift, ok := g.Selected(); ok {
			rows = append(rows, "", theme.S().HelpKey.Render(fmt.Sprintf("Convert %s to %d Stars? y/n", gift.GiftLabel(), gift.ConvertStars)))
		}
	}
	if g.mode == giftTransfer {
		rows = append(rows, "", "Transfer to: "+g.transfer.View())
	}
	if g.status != "" {
		rows = append(rows, "", theme.S().HelpFaint.Render(g.status))
	}
	hintPairs := [][2]string{
		{"j/k", "move"}, {"s", "show/hide"}, {"c", "to stars"}, {"t", "transfer"}, {"esc", "close"},
	}
	switch g.mode {
	case giftConfirmConvert:
		hintPairs = [][2]string{{"y", "confirm"}, {"n", "cancel"}, {"esc", "cancel"}}
	case giftTransfer:
		hintPairs = [][2]string{{"enter", "send"}, {"esc", "back"}}
	}
	hint := OverlayHint(hintPairs, theme.T().SurfaceHelp)
	box := RenderBox(strings.Join(rows, "\n"), "Gifts - "+g.title, "", hint, "", lipgloss.RoundedBorder(), nil, inner+2, 0)
	return box
}

func giftDetailLines(g domain.Gift, width int) []string {
	var out []string
	add := func(label, value string) {
		if value == "" {
			return
		}
		out = append(out, TruncateText(fmt.Sprintf("%-10s %s", label, value), width))
	}
	if g.Unique {
		add("Type", "collectible / NFT")
	} else {
		add("Type", "star gift")
	}
	if g.Stars > 0 {
		add("Price", fmt.Sprintf("%d Stars", g.Stars))
	}
	if g.ConvertStars > 0 {
		add("Convert", fmt.Sprintf("%d Stars", g.ConvertStars))
	}
	if g.UpgradeStars > 0 {
		add("Upgrade", fmt.Sprintf("%d Stars", g.UpgradeStars))
	}
	if g.TransferStars > 0 {
		add("Transfer", fmt.Sprintf("%d Stars", g.TransferStars))
	}
	if g.Date > 0 {
		add("Received", time.Unix(int64(g.Date), 0).Format("2 Jan 2006 15:04"))
	}
	add("Sender", g.Sender)
	add("Message", g.Message)
	if g.AvailabilityTotal > 0 {
		add("Supply", fmt.Sprintf("%d / %d", g.AvailabilityIssued, g.AvailabilityTotal))
	}
	if g.ValueUSD > 0 {
		add("Value", fmt.Sprintf("$%.2f", float64(g.ValueUSD)/100))
	}
	for _, attr := range g.Attributes {
		name := attr.Name
		if attr.Rarity != "" {
			name += " (" + attr.Rarity + ")"
		}
		add(strings.Title(attr.Kind), name)
	}
	if g.OwnerAddress != "" {
		add("Owner", g.OwnerAddress)
	}
	if g.GiftAddress != "" {
		add("NFT", g.GiftAddress)
	}
	return out
}
