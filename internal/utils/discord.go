package utils

import (
	"fmt"
	"io"
	"proximaLectio/internal/constants"
	"time"

	"github.com/disgoorg/disgo/discord"
)

func CodeBloc(str string) string {
	return fmt.Sprintf("```\n%s\n```", str)
}

func boolPtr(v bool) *bool {
	return &v
}

func buildErrorEmbed(str string, err error) discord.Embed {
	now := time.Now()
	emb := discord.NewEmbed()
	emb.Timestamp = &now
	emb.Color = constants.ColorError
	emb.Title = "Failed"
	emb.Description = str
	if err != nil {
		emb.Fields = append(emb.Fields, discord.EmbedField{
			Name:   "Error",
			Value:  fmt.Sprintf("```\n%s\n```", err.Error()),
			Inline: boolPtr(false),
		})
	}
	return emb
}

func buildSuccessEmbed(body string, fields ...discord.EmbedField) discord.Embed {
	now := time.Now()
	emb := discord.NewEmbed()
	emb.Timestamp = &now
	emb.Color = constants.ColorPrimary
	emb.Title = "Success"
	emb.Description = body
	emb.Fields = append(emb.Fields, fields...)
	return emb
}

func buildWarnEmbed(desc string) discord.Embed {
	now := time.Now()
	emb := discord.NewEmbed()
	emb.Timestamp = &now
	emb.Color = constants.ColorWarning
	emb.Title = "Warning"
	emb.Description = desc
	return emb
}

// --- Regular Message Handlers (discord.MessageCreate) ---

func GetErrorEmbed(str string, err error) discord.MessageCreate {
	msg := discord.NewMessageCreate()
	msg.Flags |= discord.MessageFlagEphemeral
	msg.Embeds = append(msg.Embeds, buildErrorEmbed(str, err))
	return msg
}
func GetSuccessEmbed(body string, fields ...discord.EmbedField) discord.MessageCreate {
	msg := discord.NewMessageCreate()
	msg.Flags |= discord.MessageFlagEphemeral
	msg.Embeds = append(msg.Embeds, buildSuccessEmbed(body, fields...))
	return msg
}
func GetWarnEmbed(desc string) discord.MessageCreate {
	msg := discord.NewMessageCreate()
	msg.Flags |= discord.MessageFlagEphemeral
	msg.Embeds = append(msg.Embeds, buildWarnEmbed(desc))
	return msg
}
func GetSuccessFileEmbed(name, desc string, file io.Reader) discord.MessageCreate {
	msg := discord.NewMessageCreate()
	msg.Flags |= discord.MessageFlagEphemeral
	msg.Files = append(msg.Files, discord.NewFile(name, desc, file))
	return msg
}

// --- Deferred Response Handlers (discord.MessageUpdate) ---

func GetErrorUpdateEmbed(str string, err error) discord.MessageUpdate {
	embeds := []discord.Embed{buildErrorEmbed(str, err)}
	msg := discord.NewMessageUpdate()
	msg.Embeds = &embeds
	return msg
}
func GetSuccessUpdateEmbed(body string, fields ...discord.EmbedField) discord.MessageUpdate {
	embeds := []discord.Embed{buildSuccessEmbed(body, fields...)}
	msg := discord.NewMessageUpdate()
	msg.Embeds = &embeds
	return msg
}
func GetWarnUpdateEmbed(desc string) discord.MessageUpdate {
	embeds := []discord.Embed{buildWarnEmbed(desc)}
	msg := discord.NewMessageUpdate()
	msg.Embeds = &embeds
	return msg
}
func GetSuccessFileUpdateEmbed(name, desc string, file io.Reader) discord.MessageUpdate {
	msg := discord.NewMessageUpdate()
	msg.Files = append(msg.Files, discord.NewFile(name, desc, file))
	return msg
}
