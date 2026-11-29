package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewNotificationWebhookResource() resource.Resource {
	return newNotificationResource[NotificationWebhook]("notification_webhook", "Webhook", map[string]schema.Attribute{
		"webhook_url":  schema.StringAttribute{MarkdownDescription: "Webhook URL.", Required: true},
		"json_payload": schema.StringAttribute{MarkdownDescription: "JSON payload template; must be valid JSON.", Required: true},
		"auth_header":  schema.StringAttribute{MarkdownDescription: "Authorization header value.", Optional: true, Sensitive: true},
		"support_variables": schema.BoolAttribute{
			MarkdownDescription: "Allow template variables in the webhook URL.", Optional: true, Computed: true, Default: booldefault.StaticBool(false),
		},
	})
}

// NotificationWebhook describes the webhook notification data model.
type NotificationWebhook struct {
	ID                types.String `tfsdk:"id"`
	WebhookURL        types.String `tfsdk:"webhook_url"`
	JSONPayload       types.String `tfsdk:"json_payload"`
	AuthHeader        types.String `tfsdk:"auth_header"`
	NotificationTypes types.Int64  `tfsdk:"notification_types"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	EmbedPoster       types.Bool   `tfsdk:"embed_poster"`
	SupportVariables  types.Bool   `tfsdk:"support_variables"`
}

func (n *NotificationWebhook) load(ctx context.Context, client *seerr.APIClient) error {
	response, _, err := client.SettingsAPI.GetNotificationsWebhook(ctx).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationWebhook) save(ctx context.Context, client *seerr.APIClient) error {
	options := seerr.NewWebhookSettingsOptions()
	options.WebhookUrl = n.WebhookURL.ValueStringPointer()
	options.JsonPayload = n.JSONPayload.ValueStringPointer()
	options.AuthHeader = n.AuthHeader.ValueStringPointer()
	options.SupportVariables = n.SupportVariables.ValueBoolPointer()

	settings := seerr.WebhookSettings{
		Enabled:              n.Enabled.ValueBoolPointer(),
		Types:                notificationTypes(n.NotificationTypes),
		Options:              options,
		AdditionalProperties: withEmbedPoster(n.EmbedPoster),
	}

	if _, _, err := client.SettingsAPI.CreateNotificationsWebhook(ctx).WebhookSettings(settings).Execute(); err != nil {
		return err
	}

	// The POST response returns the payload base64-encoded; GET decodes it.
	return n.load(ctx, client)
}

func (n *NotificationWebhook) disable() { n.Enabled = types.BoolValue(false) }

func (n *NotificationWebhook) write(settings *seerr.WebhookSettings) {
	options := settings.GetOptions()
	n.ID = types.StringValue("notification_webhook")
	n.Enabled = types.BoolValue(settings.GetEnabled())
	n.EmbedPoster = embedPoster(settings.AdditionalProperties)
	n.NotificationTypes = types.Int64Value(int64(settings.GetTypes()))
	n.WebhookURL = optionalString(options.WebhookUrl)
	n.JSONPayload = optionalString(options.JsonPayload)
	n.AuthHeader = optionalString(options.AuthHeader)
	n.SupportVariables = types.BoolValue(options.GetSupportVariables())
}
