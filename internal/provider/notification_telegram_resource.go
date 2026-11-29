package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewNotificationTelegramResource() resource.Resource {
	return newNotificationResource[NotificationTelegram]("notification_telegram", "Telegram", map[string]schema.Attribute{
		"bot_api":           schema.StringAttribute{MarkdownDescription: "Bot API token.", Required: true, Sensitive: true},
		"chat_id":           schema.StringAttribute{MarkdownDescription: "Chat ID.", Required: true},
		"bot_username":      schema.StringAttribute{MarkdownDescription: "Bot username.", Optional: true},
		"message_thread_id": schema.StringAttribute{MarkdownDescription: "Message thread ID.", Optional: true},
		"send_silently": schema.BoolAttribute{
			MarkdownDescription: "Send without sound.", Optional: true, Computed: true, Default: booldefault.StaticBool(false),
		},
	})
}

// NotificationTelegram describes the Telegram notification data model.
type NotificationTelegram struct {
	ID                types.String `tfsdk:"id"`
	BotAPI            types.String `tfsdk:"bot_api"`
	ChatID            types.String `tfsdk:"chat_id"`
	BotUsername       types.String `tfsdk:"bot_username"`
	MessageThreadID   types.String `tfsdk:"message_thread_id"`
	NotificationTypes types.Int64  `tfsdk:"notification_types"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	EmbedPoster       types.Bool   `tfsdk:"embed_poster"`
	SendSilently      types.Bool   `tfsdk:"send_silently"`
}

func (n *NotificationTelegram) load(ctx context.Context, client *seerr.APIClient) error {
	response, _, err := client.SettingsAPI.GetNotificationsTelegram(ctx).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationTelegram) save(ctx context.Context, client *seerr.APIClient) error {
	options := seerr.NewTelegramSettingsOptions()
	options.BotAPI = n.BotAPI.ValueStringPointer()
	options.ChatId = n.ChatID.ValueStringPointer()
	options.BotUsername = n.BotUsername.ValueStringPointer()
	options.MessageThreadId = n.MessageThreadID.ValueStringPointer()
	options.SendSilently = n.SendSilently.ValueBoolPointer()

	settings := seerr.TelegramSettings{
		Enabled:              n.Enabled.ValueBoolPointer(),
		Types:                notificationTypes(n.NotificationTypes),
		Options:              options,
		AdditionalProperties: withEmbedPoster(n.EmbedPoster),
	}

	response, _, err := client.SettingsAPI.CreateNotificationsTelegram(ctx).TelegramSettings(settings).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationTelegram) disable() { n.Enabled = types.BoolValue(false) }

func (n *NotificationTelegram) write(settings *seerr.TelegramSettings) {
	options := settings.GetOptions()
	n.ID = types.StringValue("notification_telegram")
	n.Enabled = types.BoolValue(settings.GetEnabled())
	n.EmbedPoster = embedPoster(settings.AdditionalProperties)
	n.NotificationTypes = types.Int64Value(int64(settings.GetTypes()))
	n.BotAPI = optionalString(options.BotAPI)
	n.ChatID = optionalString(options.ChatId)
	n.BotUsername = optionalString(options.BotUsername)
	n.MessageThreadID = optionalString(options.MessageThreadId)
	n.SendSilently = types.BoolValue(options.GetSendSilently())
}
