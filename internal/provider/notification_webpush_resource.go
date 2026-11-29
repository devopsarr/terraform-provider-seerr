package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewNotificationWebpushResource() resource.Resource {
	return newNotificationResource[NotificationWebpush]("notification_webpush", "Web Push", map[string]schema.Attribute{})
}

// NotificationWebpush describes the web push notification data model.
type NotificationWebpush struct {
	ID                types.String `tfsdk:"id"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	EmbedPoster       types.Bool   `tfsdk:"embed_poster"`
	NotificationTypes types.Int64  `tfsdk:"notification_types"`
}

func (n *NotificationWebpush) load(ctx context.Context, client *seerr.APIClient) error {
	response, _, err := client.SettingsAPI.GetNotificationsWebpush(ctx).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationWebpush) save(ctx context.Context, client *seerr.APIClient) error {
	settings := seerr.WebPushSettings{
		Enabled:              n.Enabled.ValueBoolPointer(),
		Types:                notificationTypes(n.NotificationTypes),
		AdditionalProperties: withEmbedPoster(n.EmbedPoster),
	}

	response, _, err := client.SettingsAPI.CreateNotificationsWebpush(ctx).WebPushSettings(settings).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationWebpush) disable() { n.Enabled = types.BoolValue(false) }

func (n *NotificationWebpush) write(settings *seerr.WebPushSettings) {
	n.ID = types.StringValue("notification_webpush")
	n.Enabled = types.BoolValue(settings.GetEnabled())
	n.EmbedPoster = embedPoster(settings.AdditionalProperties)
	n.NotificationTypes = types.Int64Value(int64(settings.GetTypes()))
}
