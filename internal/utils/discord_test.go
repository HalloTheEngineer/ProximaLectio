package utils

import (
	"errors"
	"strings"
	"testing"

	"proximaLectio/internal/constants"

	"github.com/disgoorg/disgo/discord"
)

func TestErrorEmbedIsEphemeralWithErrorField(t *testing.T) {
	msg := GetErrorEmbed("something failed", errors.New("boom"))

	if msg.Flags&discord.MessageFlagEphemeral == 0 {
		t.Error("error message should be ephemeral")
	}
	if len(msg.Embeds) != 1 {
		t.Fatalf("expected exactly one embed, got %d", len(msg.Embeds))
	}
	embed := msg.Embeds[0]
	if embed.Title != "Failed" {
		t.Errorf("title = %q, want %q", embed.Title, "Failed")
	}
	if embed.Description != "something failed" {
		t.Errorf("description = %q, want %q", embed.Description, "something failed")
	}
	if embed.Color != constants.ColorError {
		t.Errorf("color = %#x, want %#x", embed.Color, constants.ColorError)
	}
	if embed.Timestamp == nil {
		t.Error("embed should carry a timestamp")
	}
	if len(embed.Fields) != 1 {
		t.Fatalf("expected one error field, got %d", len(embed.Fields))
	}
	field := embed.Fields[0]
	if field.Name != "Error" {
		t.Errorf("field name = %q, want %q", field.Name, "Error")
	}
	if !strings.Contains(field.Value, "boom") || !strings.HasPrefix(field.Value, "```") {
		t.Errorf("field value = %q, want a code block containing the error", field.Value)
	}
	if field.Inline == nil || *field.Inline {
		t.Error("error field should be explicitly not inline")
	}
}

func TestErrorEmbedWithoutCauseHasNoFields(t *testing.T) {
	msg := GetErrorEmbed("something failed", nil)

	if len(msg.Embeds) != 1 {
		t.Fatalf("expected exactly one embed, got %d", len(msg.Embeds))
	}
	if fields := msg.Embeds[0].Fields; len(fields) != 0 {
		t.Errorf("expected no fields without an error, got %d", len(fields))
	}
}

func TestSuccessEmbedKeepsFields(t *testing.T) {
	fields := []discord.EmbedField{
		{Name: "School", Value: "Test", Inline: boolPtr(true)},
		{Name: "Status", Value: "OK", Inline: boolPtr(true)},
	}
	msg := GetSuccessEmbed("all good", fields...)

	if msg.Flags&discord.MessageFlagEphemeral == 0 {
		t.Error("success message should be ephemeral")
	}
	if len(msg.Embeds) != 1 {
		t.Fatalf("expected exactly one embed, got %d", len(msg.Embeds))
	}
	embed := msg.Embeds[0]
	if embed.Title != "Success" || embed.Description != "all good" {
		t.Errorf("embed = %q/%q, want Success/all good", embed.Title, embed.Description)
	}
	if embed.Color != constants.ColorPrimary {
		t.Errorf("color = %#x, want %#x", embed.Color, constants.ColorPrimary)
	}
	if len(embed.Fields) != len(fields) {
		t.Fatalf("expected %d fields, got %d", len(fields), len(embed.Fields))
	}
	for i, want := range fields {
		if embed.Fields[i].Name != want.Name || embed.Fields[i].Value != want.Value {
			t.Errorf("field %d = %+v, want %+v", i, embed.Fields[i], want)
		}
	}
}

func TestWarnEmbed(t *testing.T) {
	msg := GetWarnEmbed("careful")

	if msg.Flags&discord.MessageFlagEphemeral == 0 {
		t.Error("warning message should be ephemeral")
	}
	if len(msg.Embeds) != 1 {
		t.Fatalf("expected exactly one embed, got %d", len(msg.Embeds))
	}
	if embed := msg.Embeds[0]; embed.Title != "Warning" || embed.Color != constants.ColorWarning {
		t.Errorf("embed = %q/%#x, want Warning/%#x", embed.Title, embed.Color, constants.ColorWarning)
	}
}

func TestSuccessFileEmbed(t *testing.T) {
	msg := GetSuccessFileEmbed("schedule.png", "your schedule", strings.NewReader("png"))

	if msg.Flags&discord.MessageFlagEphemeral == 0 {
		t.Error("file message should be ephemeral")
	}
	if len(msg.Embeds) != 0 {
		t.Errorf("file message should not carry embeds, got %d", len(msg.Embeds))
	}
	if len(msg.Files) != 1 {
		t.Fatalf("expected one file, got %d", len(msg.Files))
	}
	if msg.Files[0].Name != "schedule.png" || msg.Files[0].Description != "your schedule" {
		t.Errorf("file = %q/%q", msg.Files[0].Name, msg.Files[0].Description)
	}
}

func TestUpdateEmbeds(t *testing.T) {
	cases := []struct {
		name  string
		msg   discord.MessageUpdate
		title string
		color int
	}{
		{"error", GetErrorUpdateEmbed("failed", errors.New("boom")), "Failed", constants.ColorError},
		{"success", GetSuccessUpdateEmbed("fine"), "Success", constants.ColorPrimary},
		{"warning", GetWarnUpdateEmbed("careful"), "Warning", constants.ColorWarning},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.msg.Embeds == nil {
				t.Fatal("update must set embeds, not leave them untouched")
			}
			embeds := *tc.msg.Embeds
			if len(embeds) != 1 {
				t.Fatalf("expected exactly one embed, got %d", len(embeds))
			}
			if embeds[0].Title != tc.title {
				t.Errorf("title = %q, want %q", embeds[0].Title, tc.title)
			}
			if embeds[0].Color != tc.color {
				t.Errorf("color = %#x, want %#x", embeds[0].Color, tc.color)
			}
			if tc.msg.Content != nil {
				t.Errorf("content should stay untouched, got %q", *tc.msg.Content)
			}
			if tc.msg.Flags != nil {
				t.Errorf("flags should stay untouched, got %v", *tc.msg.Flags)
			}
		})
	}
}

func TestSuccessFileUpdateEmbed(t *testing.T) {
	msg := GetSuccessFileUpdateEmbed("schedule.png", "your schedule", strings.NewReader("png"))

	if msg.Embeds != nil {
		t.Errorf("file update should not touch embeds, got %v", *msg.Embeds)
	}
	if len(msg.Files) != 1 {
		t.Fatalf("expected one file, got %d", len(msg.Files))
	}
	if msg.Files[0].Name != "schedule.png" {
		t.Errorf("file name = %q, want schedule.png", msg.Files[0].Name)
	}
}
