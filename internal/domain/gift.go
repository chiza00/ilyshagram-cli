package domain

// Gift is one collectible or regular star gift owned by a profile. It is a
// display value: the owner keeps the address needed to act on it.
type Gift struct {
	// MsgID addresses a gift received in a private chat.
	MsgID int
	// SavedID addresses a gift received by a channel.
	SavedID int64
	// Title is the gift's collectible title, or a plain name for a regular one.
	Title string
	// Slug is the collectible deep-link slug, empty for a regular gift.
	Slug string
	// Number is the collectible number among gifts of the same type.
	Number int
	// Stars is the price in Telegram Stars.
	Stars int64
	// ConvertStars is what converting this gift returns in Stars.
	ConvertStars int64
	// UpgradeStars is what an upgrade to a collectible costs.
	UpgradeStars int64
	// TransferStars is what transferring this gift costs, zero for free.
	TransferStars int64
	// Date is the unix time the gift was received.
	Date int
	// Sender is the name of the giver, empty for an anonymous gift.
	Sender string
	// Message is the note attached to the gift.
	Message string
	// Unique is set for a collectible (NFT-ready) gift.
	Unique bool
	// Limited and SoldOut describe a limited regular gift.
	Limited bool
	SoldOut bool
	// NameHidden, Unsaved and PinnedToTop are the profile presentation flags.
	NameHidden  bool
	Unsaved     bool
	PinnedToTop bool
	// CanUpgrade, CanExport, CanTransfer and CanResell are the actions the
	// server currently offers. They are advisory: the RPC remains the judge.
	CanUpgrade  bool
	CanExport   bool
	CanTransfer bool
	CanResell   bool
	// AvailabilityIssued and AvailabilityTotal describe a collectible supply.
	AvailabilityIssued int
	AvailabilityTotal  int
	// Attributes are the collectible's model, backdrop and pattern.
	Attributes []GiftAttribute
	// OwnerAddress and GiftAddress are TON addresses of an exported NFT.
	OwnerAddress string
	GiftAddress  string
	// ValueAmount and ValueCurrency are the gift's estimated value.
	ValueAmount   int64
	ValueCurrency string
	ValueUSD      int64
	Refunded      bool
}

// GiftAttribute is one named collectible attribute.
type GiftAttribute struct {
	Kind   string // model, backdrop, pattern
	Name   string
	Rarity string
}

// GiftPage is one page of a profile's gifts.
type GiftPage struct {
	Gifts      []Gift
	Count      int
	NextOffset string
}

// GiftLabel is a short one-line name for a list row.
func (g Gift) GiftLabel() string {
	if g.Title != "" {
		return g.Title
	}
	if g.Unique {
		return "Collectible gift"
	}
	return "Star gift"
}
