package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewNotificationDiscordResource() resource.Resource {
	return newNotificationResource[NotificationDiscord]("notification_discord", "Discord", map[string]schema.Attribute{
		"webhook_url":     schema.StringAttribute{MarkdownDescription: "Webhook URL.", Required: true, Sensitive: true},
		"bot_username":    schema.StringAttribute{MarkdownDescription: "Bot username.", Optional: true},
		"bot_avatar_url":  schema.StringAttribute{MarkdownDescription: "Bot avatar URL.", Optional: true},
		"webhook_role_id": schema.StringAttribute{MarkdownDescription: "Role ID to mention.", Optional: true},
		"enable_mentions": schema.BoolAttribute{
			MarkdownDescription: "Mention users who requested the media.", Optional: true, Computed: true, Default: booldefault.StaticBool(true),
		},
	})
}

// NotificationDiscord describes the Discord notification data model.
type NotificationDiscord struct {
	ID                types.String `tfsdk:"id"`
	WebhookURL        types.String `tfsdk:"webhook_url"`
	BotUsername       types.String `tfsdk:"bot_username"`
	BotAvatarURL      types.String `tfsdk:"bot_avatar_url"`
	WebhookRoleID     types.String `tfsdk:"webhook_role_id"`
	NotificationTypes types.Int64  `tfsdk:"notification_types"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	EmbedPoster       types.Bool   `tfsdk:"embed_poster"`
	EnableMentions    types.Bool   `tfsdk:"enable_mentions"`
}

func (n *NotificationDiscord) load(ctx context.Context, client *seerr.APIClient) error {
	response, _, err := client.SettingsAPI.GetNotificationsDiscord(ctx).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationDiscord) save(ctx context.Context, client *seerr.APIClient) error {
	options := seerr.NewDiscordSettingsOptions()
	options.WebhookUrl = n.WebhookURL.ValueStringPointer()
	options.BotUsername = n.BotUsername.ValueStringPointer()
	options.BotAvatarUrl = n.BotAvatarURL.ValueStringPointer()
	options.WebhookRoleId = n.WebhookRoleID.ValueStringPointer()
	options.EnableMentions = n.EnableMentions.ValueBoolPointer()

	settings := seerr.DiscordSettings{
		Enabled:              n.Enabled.ValueBoolPointer(),
		Types:                notificationTypes(n.NotificationTypes),
		Options:              options,
		AdditionalProperties: withEmbedPoster(n.EmbedPoster),
	}

	response, _, err := client.SettingsAPI.CreateNotificationsDiscord(ctx).DiscordSettings(settings).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationDiscord) disable() { n.Enabled = types.BoolValue(false) }

func (n *NotificationDiscord) write(settings *seerr.DiscordSettings) {
	options := settings.GetOptions()
	n.ID = types.StringValue("notification_discord")
	n.Enabled = types.BoolValue(settings.GetEnabled())
	n.EmbedPoster = embedPoster(settings.AdditionalProperties)
	n.NotificationTypes = types.Int64Value(int64(settings.GetTypes()))
	n.WebhookURL = optionalString(options.WebhookUrl)
	n.BotUsername = optionalString(options.BotUsername)
	n.BotAvatarURL = optionalString(options.BotAvatarUrl)
	n.WebhookRoleID = optionalString(options.WebhookRoleId)
	n.EnableMentions = types.BoolValue(options.GetEnableMentions())
}
