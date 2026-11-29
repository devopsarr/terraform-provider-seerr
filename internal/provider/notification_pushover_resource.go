package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewNotificationPushoverResource() resource.Resource {
	return newNotificationResource[NotificationPushover]("notification_pushover", "Pushover", map[string]schema.Attribute{
		"access_token": schema.StringAttribute{MarkdownDescription: "Application API token.", Required: true, Sensitive: true},
		"user_token":   schema.StringAttribute{MarkdownDescription: "User or group key.", Required: true, Sensitive: true},
		"sound":        schema.StringAttribute{MarkdownDescription: "Notification sound.", Optional: true},
	})
}

// NotificationPushover describes the Pushover notification data model.
type NotificationPushover struct {
	ID                types.String `tfsdk:"id"`
	AccessToken       types.String `tfsdk:"access_token"`
	UserToken         types.String `tfsdk:"user_token"`
	Sound             types.String `tfsdk:"sound"`
	NotificationTypes types.Int64  `tfsdk:"notification_types"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	EmbedPoster       types.Bool   `tfsdk:"embed_poster"`
}

func (n *NotificationPushover) load(ctx context.Context, client *seerr.APIClient) error {
	response, _, err := client.SettingsAPI.GetNotificationsPushover(ctx).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationPushover) save(ctx context.Context, client *seerr.APIClient) error {
	options := seerr.NewPushoverSettingsOptions()
	options.AccessToken = n.AccessToken.ValueStringPointer()
	options.UserToken = n.UserToken.ValueStringPointer()
	options.Sound = n.Sound.ValueStringPointer()

	settings := seerr.PushoverSettings{
		Enabled:              n.Enabled.ValueBoolPointer(),
		Types:                notificationTypes(n.NotificationTypes),
		Options:              options,
		AdditionalProperties: withEmbedPoster(n.EmbedPoster),
	}

	response, _, err := client.SettingsAPI.CreateNotificationsPushover(ctx).PushoverSettings(settings).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationPushover) disable() { n.Enabled = types.BoolValue(false) }

func (n *NotificationPushover) write(settings *seerr.PushoverSettings) {
	options := settings.GetOptions()
	n.ID = types.StringValue("notification_pushover")
	n.Enabled = types.BoolValue(settings.GetEnabled())
	n.EmbedPoster = embedPoster(settings.AdditionalProperties)
	n.NotificationTypes = types.Int64Value(int64(settings.GetTypes()))
	n.AccessToken = optionalString(options.AccessToken)
	n.UserToken = optionalString(options.UserToken)
	n.Sound = optionalString(options.Sound)
}
