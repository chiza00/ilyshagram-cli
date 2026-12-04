package tg

import (
	"testing"
	"time"

	"github.com/gotd/td/tg"
)

// A transfer fee does not hide the transfer action: the server charges it and
// decides whether the gift can move. Only a time lock does.
func TestGiftFromSaved_ATransferFeeStillOffersTransfer(t *testing.T) {
	saved := tg.SavedStarGift{
		MsgID:         7,
		TransferStars: 25,
		Gift:          &tg.StarGiftUnique{Title: "Ionic Dryer", Num: 1},
	}

	gift := giftFromSaved(saved, nil)

	if !gift.Unique || !gift.CanTransfer {
		t.Fatalf("gift = %+v", gift)
	}
	if gift.TransferStars != 25 {
		t.Fatalf("transfer stars = %d", gift.TransferStars)
	}
}

func TestGiftFromSaved_ATimeLockHidesTransfer(t *testing.T) {
	saved := tg.SavedStarGift{
		MsgID: 8,
		Gift:  &tg.StarGiftUnique{Title: "Ionic Dryer", Num: 2},
	}
	saved.SetCanTransferAt(int(time.Now().Add(time.Hour).Unix()))

	gift := giftFromSaved(saved, nil)

	if gift.CanTransfer {
		t.Fatalf("gift = %+v", gift)
	}
}

func TestGiftFromSaved_ARegularGiftCannotTransfer(t *testing.T) {
	saved := tg.SavedStarGift{
		MsgID: 9,
		Gift:  &tg.StarGift{Title: "Star gift", Stars: 50},
	}

	gift := giftFromSaved(saved, nil)

	if gift.Unique || gift.CanTransfer {
		t.Fatalf("gift = %+v", gift)
	}
}
