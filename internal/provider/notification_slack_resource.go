package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewNotificationSlackResource() resource.Resource {
	return newNotificationResource[NotificationSlack]("notification_slack", "Slack", map[string]schema.Attribute{
		"webhook_url": schema.StringAttribute{MarkdownDescription: "Webhook URL.", Required: true, Sensitive: true},
	})
}

// NotificationSlack describes the Slack notification data model.
type NotificationSlack struct {
	ID                types.String `tfsdk:"id"`
	WebhookURL        types.String `tfsdk:"webhook_url"`
	NotificationTypes types.Int64  `tfsdk:"notification_types"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	EmbedPoster       types.Bool   `tfsdk:"embed_poster"`
}

func (n *NotificationSlack) load(ctx context.Context, client *seerr.APIClient) error {
	response, _, err := client.SettingsAPI.GetNotificationsSlack(ctx).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationSlack) save(ctx context.Context, client *seerr.APIClient) error {
	options := seerr.NewSlackSettingsOptions()
	options.WebhookUrl = n.WebhookURL.ValueStringPointer()

	settings := seerr.SlackSettings{
		Enabled:              n.Enabled.ValueBoolPointer(),
		Types:                notificationTypes(n.NotificationTypes),
		Options:              options,
		AdditionalProperties: withEmbedPoster(n.EmbedPoster),
	}

	response, _, err := client.SettingsAPI.CreateNotificationsSlack(ctx).SlackSettings(settings).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationSlack) disable() { n.Enabled = types.BoolValue(false) }

func (n *NotificationSlack) write(settings *seerr.SlackSettings) {
	options := settings.GetOptions()
	n.ID = types.StringValue("notification_slack")
	n.Enabled = types.BoolValue(settings.GetEnabled())
	n.EmbedPoster = embedPoster(settings.AdditionalProperties)
	n.NotificationTypes = types.Int64Value(int64(settings.GetTypes()))
	n.WebhookURL = optionalString(options.WebhookUrl)
}
