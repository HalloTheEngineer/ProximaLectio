package events

import (
	"time"

	"github.com/disgoorg/disgo/discord"
)

// boolPtr returns a pointer to v, for the optional bool fields of the Discord
// API (for example discord.EmbedField.Inline).
func boolPtr(v bool) *bool {
	return &v
}

// timestampedEmbed builds an embed with a title, description, colour and the
// current timestamp.
func timestampedEmbed(title, description string, color int) discord.Embed {
	now := time.Now()
	return discord.Embed{
		Title:       title,
		Description: description,
		Color:       color,
		Timestamp:   &now,
	}
}

// messageWithEmbeds builds a message containing exactly the given embeds.
func messageWithEmbeds(embeds ...discord.Embed) discord.MessageCreate {
	msg := discord.NewMessageCreate()
	msg.Embeds = embeds
	return msg
}

// ephemeralMessageWithEmbeds is messageWithEmbeds with the ephemeral flag set.
func ephemeralMessageWithEmbeds(embeds ...discord.Embed) discord.MessageCreate {
	msg := messageWithEmbeds(embeds...)
	msg.Flags |= discord.MessageFlagEphemeral
	return msg
}

// channelMessage builds a channel message with content and a single embed.
func channelMessage(content string, embed discord.Embed) discord.MessageCreate {
	msg := messageWithEmbeds(embed)
	msg.Content = content
	return msg
}

// webhookMessage builds a webhook message containing a single embed.
func webhookMessage(embed discord.Embed) discord.WebhookMessageCreate {
	msg := discord.NewWebhookMessageCreate()
	msg.Embeds = []discord.Embed{embed}
	return msg
}

// updateWithEmbeds builds a message update carrying exactly the given embeds.
func updateWithEmbeds(embeds ...discord.Embed) discord.MessageUpdate {
	update := discord.NewMessageUpdate()
	update.Embeds = &embeds
	return update
}
