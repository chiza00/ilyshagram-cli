package tg

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gotd/td/tg"
	"go.uber.org/zap"

	"github.com/ilyashagram/igcli/internal/domain"
	"github.com/ilyashagram/igcli/internal/telerr"
)

// GetSavedGifts fetches the gifts a profile owns or displays. addr names the
// profile; the owner keeps the address, so the client never handles an access
// hash. The first page is enough for the overlay; NextOffset pages on.
func (c *GotdClient) GetSavedGifts(ctx context.Context, addr UserAddress, offset string, limit int) (domain.GiftPage, error) {
	api, err := c.acquireAPI()
	if err != nil {
		return domain.GiftPage{}, err
	}
	peer, err := addr.inputPeer()
	if err != nil {
		return domain.GiftPage{}, err
	}
	if limit <= 0 {
		limit = 30
	}
	var out domain.GiftPage
	err = WithRetry(ctx, func() error {
		res, err := api.PaymentsGetSavedStarGifts(ctx, &tg.PaymentsGetSavedStarGiftsRequest{
			Peer:   peer,
			Offset: offset,
			Limit:  limit,
		})
		if err != nil {
			c.log.Error("PaymentsGetSavedStarGifts failed", zap.Error(err), zap.Int64("user_id", addr.UserID))
			return err
		}
		out = domain.GiftPage{Count: res.Count, NextOffset: res.NextOffset}
		names := giftSenderNames(res.Users)
		for _, saved := range res.Gifts {
			out.Gifts = append(out.Gifts, giftFromSaved(saved, names))
		}
		return nil
	})
	if err != nil {
		return domain.GiftPage{}, err
	}
	return out, nil
}

// SetGiftUnsaved shows or hides a gift on the profile.
func (c *GotdClient) SetGiftUnsaved(ctx context.Context, gift domain.Gift, unsave bool) error {
	api, err := c.acquireAPI()
	if err != nil {
		return err
	}
	if gift.MsgID == 0 {
		return &telerr.Error{Kind: telerr.NotFound, Op: "gift", Detail: "this gift has no message address"}
	}
	return WithRetry(ctx, func() error {
		_, err := api.PaymentsSaveStarGift(ctx, &tg.PaymentsSaveStarGiftRequest{
			Unsave:   unsave,
			Stargift: &tg.InputSavedStarGiftUser{MsgID: gift.MsgID},
		})
		return err
	})
}

// ConvertGift turns a regular gift into Stars. The server answers false when
// the gift cannot be converted; that is not an error.
func (c *GotdClient) ConvertGift(ctx context.Context, gift domain.Gift) (bool, error) {
	api, err := c.acquireAPI()
	if err != nil {
		return false, err
	}
	if gift.MsgID == 0 {
		return false, &telerr.Error{Kind: telerr.NotFound, Op: "gift", Detail: "this gift has no message address"}
	}
	var converted bool
	err = WithRetry(ctx, func() error {
		converted, err = api.PaymentsConvertStarGift(ctx, &tg.InputSavedStarGiftUser{MsgID: gift.MsgID})
		return err
	})
	return converted, err
}

// TransferGift sends a collectible gift to another user. The target must be
// addressable; a username resolved by the caller supplies its access hash.
func (c *GotdClient) TransferGift(ctx context.Context, gift domain.Gift, to UserAddress) error {
	api, err := c.acquireAPI()
	if err != nil {
		return err
	}
	if gift.MsgID == 0 {
		return &telerr.Error{Kind: telerr.NotFound, Op: "gift", Detail: "this gift has no message address"}
	}
	peer, err := to.inputPeer()
	if err != nil {
		return err
	}
	return WithRetry(ctx, func() error {
		_, err := api.PaymentsTransferStarGift(ctx, &tg.PaymentsTransferStarGiftRequest{
			Stargift: &tg.InputSavedStarGiftUser{MsgID: gift.MsgID},
			ToID:     peer,
		})
		return err
	})
}

// giftFromSaved folds one wire gift into the domain value the overlay draws.
func giftFromSaved(saved tg.SavedStarGift, names map[int64]string) domain.Gift {
	out := domain.Gift{
		MsgID:       saved.MsgID,
		SavedID:     saved.SavedID,
		Date:        saved.Date,
		Message:     strings.TrimSpace(saved.Message.Text),
		NameHidden:  saved.NameHidden,
		Unsaved:     saved.Unsaved,
		PinnedToTop: saved.PinnedToTop,
		CanUpgrade:  saved.CanUpgrade,
		Refunded:    saved.Refunded,
	}
	if saved.FromID != nil {
		out.Sender = names[peerID(saved.FromID)]
	}
	now := int(time.Now().Unix())
	transferLocked := false
	if at, ok := saved.GetCanTransferAt(); ok && at > now {
		transferLocked = true
	}
	exportLocked := false
	if at, ok := saved.GetCanExportAt(); ok && at > now {
		exportLocked = true
	}
	resellLocked := false
	if at, ok := saved.GetCanResellAt(); ok && at > now {
		resellLocked = true
	}
	switch g := saved.Gift.(type) {
	case *tg.StarGift:
		out.Title = g.Title
		out.Stars = g.Stars
		out.ConvertStars = firstNonZero(saved.ConvertStars, g.ConvertStars)
		out.UpgradeStars = firstNonZero(saved.UpgradeStars, g.UpgradeStars)
		out.TransferStars = saved.TransferStars
		out.Limited = g.Limited
		out.SoldOut = g.SoldOut
		out.AvailabilityTotal, _ = g.GetAvailabilityTotal()
		out.AvailabilityIssued, _ = g.GetAvailabilityRemains()
	case *tg.StarGiftUnique:
		out.Unique = true
		out.Title = g.Title
		out.Slug = g.Slug
		out.Number = g.Num
		out.AvailabilityIssued = g.AvailabilityIssued
		out.AvailabilityTotal = g.AvailabilityTotal
		out.OwnerAddress = g.OwnerAddress
		out.GiftAddress = g.GiftAddress
		out.ValueAmount = g.ValueAmount
		out.ValueCurrency = g.ValueCurrency
		out.ValueUSD = g.ValueUsdAmount
		out.TransferStars = saved.TransferStars
		out.Attributes = giftAttributes(g.Attributes)
		// A collectible gift can be transferred unless the server named a time
		// before which it cannot. The fee, when there is one, does not hide the
		// action: the server charges it and remains the judge.
		out.CanTransfer = !transferLocked
		out.CanExport = !exportLocked
		out.CanResell = !resellLocked
	}
	return out
}

func firstNonZero(values ...int64) int64 {
	for _, v := range values {
		if v != 0 {
			return v
		}
	}
	return 0
}

func peerID(peer tg.PeerClass) int64 {
	switch p := peer.(type) {
	case *tg.PeerUser:
		return p.UserID
	case *tg.PeerChat:
		return p.ChatID
	case *tg.PeerChannel:
		return p.ChannelID
	default:
		return 0
	}
}

func giftSenderNames(users []tg.UserClass) map[int64]string {
	out := make(map[int64]string, len(users))
	for _, uc := range users {
		u, ok := uc.(*tg.User)
		if !ok {
			continue
		}
		name := strings.TrimSpace(u.FirstName + " " + u.LastName)
		if name == "" {
			name = u.Username
		}
		if name != "" {
			out[u.ID] = name
		}
	}
	return out
}

func giftAttributes(attrs []tg.StarGiftAttributeClass) []domain.GiftAttribute {
	out := make([]domain.GiftAttribute, 0, len(attrs))
	for _, a := range attrs {
		switch v := a.(type) {
		case *tg.StarGiftAttributeModel:
			out = append(out, domain.GiftAttribute{Kind: "model", Name: v.Name, Rarity: rarityName(v.Rarity)})
		case *tg.StarGiftAttributePattern:
			out = append(out, domain.GiftAttribute{Kind: "pattern", Name: v.Name, Rarity: rarityName(v.Rarity)})
		case *tg.StarGiftAttributeBackdrop:
			out = append(out, domain.GiftAttribute{Kind: "backdrop", Name: v.Name, Rarity: rarityName(v.Rarity)})
		case *tg.StarGiftAttributeOriginalDetails:
			if v.Date > 0 {
				out = append(out, domain.GiftAttribute{Kind: "original", Name: "sent " + time.Unix(int64(v.Date), 0).Format("2 Jan 2006")})
			}
		}
	}
	return out
}

func rarityName(r tg.StarGiftAttributeRarityClass) string {
	switch v := r.(type) {
	case *tg.StarGiftAttributeRarityUncommon:
		return "uncommon"
	case *tg.StarGiftAttributeRarityRare:
		return "rare"
	case *tg.StarGiftAttributeRarityEpic:
		return "epic"
	case *tg.StarGiftAttributeRarityLegendary:
		return "legendary"
	case *tg.StarGiftAttributeRarity:
		if v.Permille > 0 {
			return fmt.Sprintf("%.1f%%", float64(v.Permille)/10)
		}
	}
	return ""
}
