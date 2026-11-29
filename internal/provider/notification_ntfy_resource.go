package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const defaultNtfyPriority = 3

func NewNotificationNtfyResource() resource.Resource {
	return newNotificationResource[NotificationNtfy]("notification_ntfy", "ntfy", map[string]schema.Attribute{
		"url":   schema.StringAttribute{MarkdownDescription: "ntfy server URL.", Required: true},
		"topic": schema.StringAttribute{MarkdownDescription: "Topic.", Required: true},
		"auth_method_username_password": schema.BoolAttribute{
			MarkdownDescription: "Authenticate with username and password.", Optional: true, Computed: true, Default: booldefault.StaticBool(false),
		},
		"username": schema.StringAttribute{MarkdownDescription: "Username.", Optional: true},
		"password": schema.StringAttribute{MarkdownDescription: "Password.", Optional: true, Sensitive: true},
		"auth_method_token": schema.BoolAttribute{
			MarkdownDescription: "Authenticate with an access token.", Optional: true, Computed: true, Default: booldefault.StaticBool(false),
		},
		"token": schema.StringAttribute{MarkdownDescription: "Access token.", Optional: true, Sensitive: true},
		"priority": schema.Int64Attribute{
			MarkdownDescription: "Message priority (1-5).", Optional: true, Computed: true, Default: int64default.StaticInt64(defaultNtfyPriority),
		},
	})
}

// NotificationNtfy describes the ntfy notification data model.
type NotificationNtfy struct {
	ID                         types.String `tfsdk:"id"`
	URL                        types.String `tfsdk:"url"`
	Topic                      types.String `tfsdk:"topic"`
	Username                   types.String `tfsdk:"username"`
	Password                   types.String `tfsdk:"password"`
	Token                      types.String `tfsdk:"token"`
	NotificationTypes          types.Int64  `tfsdk:"notification_types"`
	Priority                   types.Int64  `tfsdk:"priority"`
	Enabled                    types.Bool   `tfsdk:"enabled"`
	EmbedPoster                types.Bool   `tfsdk:"embed_poster"`
	AuthMethodUsernamePassword types.Bool   `tfsdk:"auth_method_username_password"`
	AuthMethodToken            types.Bool   `tfsdk:"auth_method_token"`
}

func (n *NotificationNtfy) load(ctx context.Context, client *seerr.APIClient) error {
	response, _, err := client.SettingsAPI.GetNotificationsNtfy(ctx).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationNtfy) save(ctx context.Context, client *seerr.APIClient) error {
	priority := float32(n.Priority.ValueInt64())

	options := seerr.NewNtfySettingsOptions()
	options.Url = n.URL.ValueStringPointer()
	options.Topic = n.Topic.ValueStringPointer()
	options.AuthMethodUsernamePassword = n.AuthMethodUsernamePassword.ValueBoolPointer()
	options.Username = n.Username.ValueStringPointer()
	options.Password = n.Password.ValueStringPointer()
	options.AuthMethodToken = n.AuthMethodToken.ValueBoolPointer()
	options.Token = n.Token.ValueStringPointer()
	options.Priority = &priority

	settings := seerr.NtfySettings{
		Enabled:              n.Enabled.ValueBoolPointer(),
		Types:                notificationTypes(n.NotificationTypes),
		Options:              options,
		AdditionalProperties: withEmbedPoster(n.EmbedPoster),
	}

	response, _, err := client.SettingsAPI.CreateNotificationsNtfy(ctx).NtfySettings(settings).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationNtfy) disable() { n.Enabled = types.BoolValue(false) }

func (n *NotificationNtfy) write(settings *seerr.NtfySettings) {
	options := settings.GetOptions()
	n.ID = types.StringValue("notification_ntfy")
	n.Enabled = types.BoolValue(settings.GetEnabled())
	n.EmbedPoster = embedPoster(settings.AdditionalProperties)
	n.NotificationTypes = types.Int64Value(int64(settings.GetTypes()))
	n.URL = optionalString(options.Url)
	n.Topic = optionalString(options.Topic)
	n.AuthMethodUsernamePassword = types.BoolValue(options.GetAuthMethodUsernamePassword())
	n.Username = optionalString(options.Username)
	n.Password = optionalString(options.Password)
	n.AuthMethodToken = types.BoolValue(options.GetAuthMethodToken())
	n.Token = optionalString(options.Token)
	n.Priority = types.Int64Value(int64(options.GetPriority()))
}
