package plugins

import (
	"time"

	"github.com/ilyashagram/igcli/internal/core/project"
	"github.com/ilyashagram/igcli/internal/domain"
)

// The host answers plugins with plain maps whose keys are snake_case. The
// domain types are free to change shape; a plugin sees a small, stable view.

func chatRowsForPlugin(rows []project.ChatRow) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":          row.ID,
			"title":       row.Title,
			"username":    row.Username,
			"kind":        string(row.Kind),
			"is_user":     row.IsUser,
			"online":      row.Online,
			"unread":      row.Unread,
			"mentions":    row.Mentions,
			"reactions":   row.Reactions,
			"unread_mark": row.UnreadMark,
			"muted":       row.Muted,
			"archived":    row.Archived,
			"is_forum":    row.IsForum,
		})
	}
	return out
}

func messagesForPlugin(messages []domain.Message) []map[string]any {
	out := make([]map[string]any, 0, len(messages))
	for _, msg := range messages {
		item := map[string]any{
			"id":          msg.ID,
			"chat_id":     msg.ChatID,
			"sender_id":   msg.SenderID,
			"sender_name": msg.SenderName,
			"text":        msg.Text,
			"date":        msg.Date.Format(time.RFC3339),
			"out":         msg.IsOut,
			"topic_id":    msg.TopicID,
			"reply_to":    msg.ReplyToMsgID,
			"edited":      msg.ShowsEdited(),
		}
		if msg.Media != nil {
			item["media"] = msg.Media.Label()
		}
		out = append(out, item)
	}
	return out
}

func userForPlugin(user domain.User) map[string]any {
	item := map[string]any{
		"id":              user.ID,
		"username":        user.Username,
		"first_name":      user.FirstName,
		"last_name":       user.LastName,
		"name":            user.DisplayName(),
		"bio":             user.Bio,
		"phone":           user.Phone,
		"online":          user.Online,
		"is_bot":          user.IsBot,
		"is_contact":      user.IsContact,
		"is_mutual":       user.IsMutualContact,
		"is_self":         user.IsSelf,
		"common_chats":    user.CommonChats,
		"birthday":        user.Birthday,
		"stargifts_count": user.StargiftsCount,
		"presence":        user.Presence,
		"premium":         user.Premium,
		"verified":        user.Verified,
		"scam":            user.Scam,
		"fake":            user.Fake,
		"support":         user.Support,
		"blocked":         user.Blocked,
		"is_deleted":      user.IsDeleted,
	}
	if !user.LastSeenAt.IsZero() {
		item["last_seen_at"] = user.LastSeenAt.Format(time.RFC3339)
	}
	return item
}

func giftPageForPlugin(page domain.GiftPage) map[string]any {
	gifts := make([]map[string]any, 0, len(page.Gifts))
	for _, gift := range page.Gifts {
		item := map[string]any{
			"msg_id":         gift.MsgID,
			"saved_id":       gift.SavedID,
			"title":          gift.Title,
			"slug":           gift.Slug,
			"number":         gift.Number,
			"label":          gift.GiftLabel(),
			"stars":          gift.Stars,
			"convert_stars":  gift.ConvertStars,
			"upgrade_stars":  gift.UpgradeStars,
			"transfer_stars": gift.TransferStars,
			"date":           gift.Date,
			"sender":         gift.Sender,
			"message":        gift.Message,
			"unique":         gift.Unique,
			"limited":        gift.Limited,
			"sold_out":       gift.SoldOut,
			"name_hidden":    gift.NameHidden,
			"unsaved":        gift.Unsaved,
			"pinned":         gift.PinnedToTop,
			"can_upgrade":    gift.CanUpgrade,
			"can_export":     gift.CanExport,
			"can_transfer":   gift.CanTransfer,
			"can_resell":     gift.CanResell,
			"issued":         gift.AvailabilityIssued,
			"total":          gift.AvailabilityTotal,
			"owner_address":  gift.OwnerAddress,
			"gift_address":   gift.GiftAddress,
			"value_usd":      gift.ValueUSD,
		}
		if len(gift.Attributes) > 0 {
			attrs := make([]map[string]string, 0, len(gift.Attributes))
			for _, attr := range gift.Attributes {
				attrs = append(attrs, map[string]string{
					"kind":   attr.Kind,
					"name":   attr.Name,
					"rarity": attr.Rarity,
				})
			}
			item["attributes"] = attrs
		}
		gifts = append(gifts, item)
	}
	return map[string]any{
		"gifts":       gifts,
		"count":       page.Count,
		"next_offset": page.NextOffset,
	}
}
