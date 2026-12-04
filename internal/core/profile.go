package core

import (
	"context"
	"strings"

	"github.com/ilyashagram/igcli/internal/domain"
	"github.com/ilyashagram/igcli/internal/telerr"
	internaltg "github.com/ilyashagram/igcli/internal/tg"
)

// GetSelf answers with the signed-in account's own full profile.
func (o *Owner) GetSelf(ctx context.Context) (domain.User, error) {
	full, err := o.client.GetSelf(ctx)
	if err != nil {
		return domain.User{}, err
	}
	return full.User, nil
}

// UpdateProfile changes the account's own name and bio. The first name is
// required; a blank last name or bio clears that field.
func (o *Owner) UpdateProfile(ctx context.Context, firstName, lastName, bio string) error {
	firstName = strings.TrimSpace(firstName)
	if firstName == "" {
		return &telerr.Error{Kind: telerr.Rejected, Op: "update profile", Detail: "the first name cannot be empty"}
	}
	return o.client.UpdateProfile(ctx, firstName, strings.TrimSpace(lastName), strings.TrimSpace(bio))
}

// UpdateUsername changes the public handle. An empty string removes it.
func (o *Owner) UpdateUsername(ctx context.Context, username string) error {
	username = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(username), "@"))
	return o.client.UpdateUsername(ctx, username)
}

// GetSavedGifts answers with the gifts a profile owns or displays. The
// signed-in account is addressed without an access hash.
func (o *Owner) GetSavedGifts(ctx context.Context, userID int64, offset string, limit int) (domain.GiftPage, error) {
	addr, err := o.giftAddress(userID)
	if err != nil {
		return domain.GiftPage{}, err
	}
	return o.client.GetSavedGifts(ctx, addr, offset, limit)
}

func (o *Owner) SetGiftUnsaved(ctx context.Context, gift domain.Gift, unsave bool) error {
	return o.client.SetGiftUnsaved(ctx, gift, unsave)
}

func (o *Owner) ConvertGift(ctx context.Context, gift domain.Gift) (bool, error) {
	return o.client.ConvertGift(ctx, gift)
}

// TransferGift sends a collectible gift to a user named by username. The
// username is resolved here, so the client never handles an access hash.
func (o *Owner) TransferGift(ctx context.Context, gift domain.Gift, username string) error {
	username = strings.TrimPrefix(strings.TrimSpace(username), "@")
	if username == "" {
		return &telerr.Error{Kind: telerr.Rejected, Op: "transfer gift", Detail: "a recipient username is required"}
	}
	chat, err := o.ResolveChat(ctx, ChatName{Username: username})
	if err != nil {
		return err
	}
	addr, err := o.userAddress(chat.ID)
	if err != nil {
		return err
	}
	return o.client.TransferGift(ctx, gift, addr)
}

func (o *Owner) giftAddress(userID int64) (internaltg.UserAddress, error) {
	selfID := o.Account().LoggedInUser.ID
	if userID == 0 || userID == selfID {
		return internaltg.UserAddress{UserID: selfID, Self: true}, nil
	}
	return o.userAddress(userID)
}
