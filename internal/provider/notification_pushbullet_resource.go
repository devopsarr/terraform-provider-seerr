package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewNotificationPushbulletResource() resource.Resource {
	return newNotificationResource[NotificationPushbullet]("notification_pushbullet", "Pushbullet", map[string]schema.Attribute{
		"access_token": schema.StringAttribute{MarkdownDescription: "Access token.", Required: true, Sensitive: true},
		"channel_tag":  schema.StringAttribute{MarkdownDescription: "Channel tag.", Optional: true},
	})
}

// NotificationPushbullet describes the Pushbullet notification data model.
type NotificationPushbullet struct {
	ID                types.String `tfsdk:"id"`
	AccessToken       types.String `tfsdk:"access_token"`
	ChannelTag        types.String `tfsdk:"channel_tag"`
	NotificationTypes types.Int64  `tfsdk:"notification_types"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	EmbedPoster       types.Bool   `tfsdk:"embed_poster"`
}

func (n *NotificationPushbullet) load(ctx context.Context, client *seerr.APIClient) error {
	response, _, err := client.SettingsAPI.GetNotificationsPushbullet(ctx).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationPushbullet) save(ctx context.Context, client *seerr.APIClient) error {
	options := seerr.NewPushbulletSettingsOptions()
	options.AccessToken = n.AccessToken.ValueStringPointer()
	options.ChannelTag = toNullableString(n.ChannelTag)

	settings := seerr.PushbulletSettings{
		Enabled:              n.Enabled.ValueBoolPointer(),
		Types:                notificationTypes(n.NotificationTypes),
		Options:              options,
		AdditionalProperties: withEmbedPoster(n.EmbedPoster),
	}

	response, _, err := client.SettingsAPI.CreateNotificationsPushbullet(ctx).PushbulletSettings(settings).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationPushbullet) disable() { n.Enabled = types.BoolValue(false) }

func (n *NotificationPushbullet) write(settings *seerr.PushbulletSettings) {
	options := settings.GetOptions()
	n.ID = types.StringValue("notification_pushbullet")
	n.Enabled = types.BoolValue(settings.GetEnabled())
	n.EmbedPoster = embedPoster(settings.AdditionalProperties)
	n.NotificationTypes = types.Int64Value(int64(settings.GetTypes()))
	n.AccessToken = optionalString(options.AccessToken)
	n.ChannelTag = nullableString(options.ChannelTag)
}
