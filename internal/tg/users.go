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

// UserAddress is how a user is named to Telegram. A person the account has a
// dialog with is addressed directly by their access hash; a person met only in
// a group is addressed through a message they wrote there, which is the only
// address available when no dialog exists and no hash was ever stored (#222).
//
// The caller fills in whichever it has: a non-zero AccessHash wins, and
// FromChat/FromMsgID are the fallback.
type UserAddress struct {
	UserID     int64
	AccessHash int64
	FromChat   domain.Peer
	FromMsgID  int
	// Self addresses the signed-in account without an access hash.
	Self bool
}

// inputUser builds the Telegram constructor for the address, or reports that
// the address names nobody reachable.
func (a UserAddress) inputUser() (tg.InputUserClass, error) {
	if a.Self {
		return &tg.InputUserSelf{}, nil
	}
	if a.UserID == 0 {
		return nil, &telerr.Error{Kind: telerr.PeerNotFound, Op: "get user"}
	}
	if a.AccessHash != 0 {
		return &tg.InputUser{UserID: a.UserID, AccessHash: a.AccessHash}, nil
	}
	if a.FromMsgID != 0 && a.FromChat.ID != 0 {
		return &tg.InputUserFromMessage{
			Peer:   peerToInput(a.FromChat),
			MsgID:  a.FromMsgID,
			UserID: a.UserID,
		}, nil
	}
	return nil, &telerr.Error{Kind: telerr.PeerNotFound, Op: "get user"}
}

// inputPeer builds the peer constructor for the address. It exists alongside
// inputUser because a file location names a peer rather than a user: an avatar
// is downloaded through inputPeerPhotoFileLocation, which takes an InputPeer
// (#223). The two forms mirror inputUser's exactly, so a person met only in a
// group is reachable here as well.
func (a UserAddress) inputPeer() (tg.InputPeerClass, error) {
	if a.Self {
		return &tg.InputPeerSelf{}, nil
	}
	if a.UserID == 0 {
		return nil, &telerr.Error{Kind: telerr.PeerNotFound, Op: "download avatar"}
	}
	if a.AccessHash != 0 {
		return &tg.InputPeerUser{UserID: a.UserID, AccessHash: a.AccessHash}, nil
	}
	if a.FromMsgID != 0 && a.FromChat.ID != 0 {
		return &tg.InputPeerUserFromMessage{
			Peer:   peerToInput(a.FromChat),
			MsgID:  a.FromMsgID,
			UserID: a.UserID,
		}, nil
	}
	return nil, &telerr.Error{Kind: telerr.PeerNotFound, Op: "download avatar"}
}

// FullUser is a full profile together with the address it arrived with. The
// two are kept apart because they go to different places: the profile is for
// a client to draw, the address is the owner's alone and never leaves it
// (#278). Peer is zero when the response named nobody reachable.
type FullUser struct {
	User domain.User
	Peer domain.Peer
}

// GetSelf fetches the signed-in account's own full profile.
func (c *GotdClient) GetSelf(ctx context.Context) (FullUser, error) {
	api, err := c.acquireAPI()
	if err != nil {
		return FullUser{}, err
	}
	var out FullUser
	err = WithRetry(ctx, func() error {
		full, err := api.UsersGetFullUser(ctx, &tg.InputUserSelf{})
		if err != nil {
			return err
		}
		selfID := int64(0)
		for _, uc := range full.Users {
			if u, ok := uc.(*tg.User); ok && u.Self {
				selfID = u.ID
				break
			}
		}
		if selfID == 0 {
			return &telerr.Error{Kind: telerr.NotFound, Op: "get self"}
		}
		out = FullUser{User: buildUser(selfID, full), Peer: domain.Peer{ID: selfID, Type: domain.PeerUser}}
		return nil
	})
	if err != nil {
		return FullUser{}, err
	}
	return out, nil
}

// UpdateProfile changes the account's first name, last name and bio. An empty
// last name or bio clears that field; the first name is required by the server.
func (c *GotdClient) UpdateProfile(ctx context.Context, firstName, lastName, bio string) error {
	api, err := c.acquireAPI()
	if err != nil {
		return err
	}
	req := &tg.AccountUpdateProfileRequest{}
	req.SetFirstName(firstName)
	req.SetLastName(lastName)
	req.SetAbout(bio)
	return WithRetry(ctx, func() error {
		_, err := api.AccountUpdateProfile(ctx, req)
		return err
	})
}

// UpdateUsername changes the public handle. An empty string removes it.
func (c *GotdClient) UpdateUsername(ctx context.Context, username string) error {
	api, err := c.acquireAPI()
	if err != nil {
		return err
	}
	return WithRetry(ctx, func() error {
		_, err := api.AccountUpdateUsername(ctx, strings.TrimPrefix(username, "@"))
		return err
	})
}

// GetUser fetches a user's full profile via users.getFullUser.
//
// The response carries the person twice: the short tg.User in Users holds the
// name, the username and the presence, while UserFull holds the about text and
// the phone. Both are folded into one domain.User, because the split is
// Telegram's rather than the domain's.
func (c *GotdClient) GetUser(ctx context.Context, addr UserAddress) (FullUser, error) {
	api, err := c.acquireAPI()
	if err != nil {
		return FullUser{}, err
	}
	input, err := addr.inputUser()
	if err != nil {
		return FullUser{}, err
	}
	var out FullUser
	err = WithRetry(ctx, func() error {
		full, err := api.UsersGetFullUser(ctx, input)
		if err != nil {
			c.log.Error("UsersGetFullUser failed", zap.Error(err), zap.Int64("user_id", addr.UserID))
			return err
		}
		out = FullUser{User: buildUser(addr.UserID, full), Peer: userPeer(addr.UserID, full)}
		return nil
	})
	if err != nil {
		return FullUser{}, err
	}
	return out, nil
}

// userPeer takes the person's address from a users.getFullUser response, or
// the zero peer when there is none to take. A min user is skipped: its hash is
// only valid alongside the message it was seen in, so on its own it addresses
// nobody.
func userPeer(userID int64, full *tg.UsersUserFull) domain.Peer {
	if full == nil {
		return domain.Peer{}
	}
	for _, uc := range full.Users {
		u, ok := uc.(*tg.User)
		if !ok || u.ID != userID || u.Min || u.AccessHash == 0 {
			continue
		}
		return domain.Peer{ID: u.ID, Type: domain.PeerUser, AccessHash: u.AccessHash}
	}
	return domain.Peer{}
}

// buildUser folds a users.getFullUser response into a domain.User. A response
// whose Users slice does not carry the person asked about still yields what
// UserFull knows: a partial answer beats none, and the caller already holds a
// name.
func buildUser(userID int64, full *tg.UsersUserFull) domain.User {
	out := domain.User{ID: userID}
	if full == nil {
		return out
	}
	for _, uc := range full.Users {
		u, ok := uc.(*tg.User)
		if !ok || u.ID != userID {
			continue
		}
		_, isOnline := u.Status.(*tg.UserStatusOnline)
		out.Username = u.Username
		out.FirstName = u.FirstName
		out.LastName = u.LastName
		out.Online = isOnline
		out.IsSelf = u.Self
		out.IsBot = u.Bot
		out.IsContact = u.Contact
		out.IsMutualContact = u.MutualContact
		out.IsDeleted = u.Deleted
		out.Premium = u.Premium
		out.Verified = u.Verified
		out.Scam = u.Scam
		out.Fake = u.Fake
		out.Support = u.Support
		switch status := u.Status.(type) {
		case *tg.UserStatusOffline:
			out.LastSeenAt = time.Unix(int64(status.WasOnline), 0)
		case *tg.UserStatusRecently:
			out.Presence = "last seen recently"
		case *tg.UserStatusLastWeek:
			out.Presence = "last seen within a week"
		case *tg.UserStatusLastMonth:
			out.Presence = "last seen within a month"
		}
		// Telegram returns the phone on the short user, and only when privacy
		// permits it. An empty string is the ordinary case, not a failure.
		out.Phone = strings.TrimSpace(u.Phone)
		// A person with no avatar, and one whose privacy settings withhold it,
		// both arrive as userProfilePhotoEmpty (or no photo at all), which is
		// why neither is distinguished here: there is nothing to download in
		// either case, and the client draws the same monogram for both (#223).
		if photo, ok := u.Photo.(*tg.UserProfilePhoto); ok {
			out.AvatarID = photo.PhotoID
		}
		break
	}
	if about, ok := full.FullUser.GetAbout(); ok {
		out.Bio = strings.TrimSpace(about)
	}
	out.CommonChats = full.FullUser.CommonChatsCount
	out.Blocked = full.FullUser.Blocked
	if count, ok := full.FullUser.GetStargiftsCount(); ok {
		out.StargiftsCount = count
	}
	if birthday, ok := full.FullUser.GetBirthday(); ok {
		out.Birthday = formatBirthday(birthday)
	}
	return out
}

// formatBirthday writes a profile birthday the way a person says it, without
// the year when the profile does not show one.
func formatBirthday(b tg.Birthday) string {
	months := [...]string{"", "Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	month := ""
	if b.Month >= 1 && b.Month <= 12 {
		month = months[b.Month]
	}
	switch {
	case b.Day > 0 && month != "" && b.Year > 0:
		return fmt.Sprintf("%d %s %d", b.Day, month, b.Year)
	case b.Day > 0 && month != "":
		return fmt.Sprintf("%d %s", b.Day, month)
	case month != "" && b.Year > 0:
		return fmt.Sprintf("%s %d", month, b.Year)
	default:
		return ""
	}
}
