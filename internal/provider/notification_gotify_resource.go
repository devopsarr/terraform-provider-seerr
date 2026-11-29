package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewNotificationGotifyResource() resource.Resource {
	return newNotificationResource[NotificationGotify]("notification_gotify", "Gotify", map[string]schema.Attribute{
		"url":   schema.StringAttribute{MarkdownDescription: "Gotify server URL.", Required: true},
		"token": schema.StringAttribute{MarkdownDescription: "Application token.", Required: true, Sensitive: true},
	})
}

// NotificationGotify describes the Gotify notification data model.
type NotificationGotify struct {
	ID                types.String `tfsdk:"id"`
	URL               types.String `tfsdk:"url"`
	Token             types.String `tfsdk:"token"`
	NotificationTypes types.Int64  `tfsdk:"notification_types"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	EmbedPoster       types.Bool   `tfsdk:"embed_poster"`
}

func (n *NotificationGotify) load(ctx context.Context, client *seerr.APIClient) error {
	response, _, err := client.SettingsAPI.GetNotificationsGotify(ctx).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationGotify) save(ctx context.Context, client *seerr.APIClient) error {
	options := seerr.NewGotifySettingsOptions()
	options.Url = n.URL.ValueStringPointer()
	options.Token = n.Token.ValueStringPointer()

	settings := seerr.GotifySettings{
		Enabled:              n.Enabled.ValueBoolPointer(),
		Types:                notificationTypes(n.NotificationTypes),
		Options:              options,
		AdditionalProperties: withEmbedPoster(n.EmbedPoster),
	}

	response, _, err := client.SettingsAPI.CreateNotificationsGotify(ctx).GotifySettings(settings).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationGotify) disable() { n.Enabled = types.BoolValue(false) }

func (n *NotificationGotify) write(settings *seerr.GotifySettings) {
	options := settings.GetOptions()
	n.ID = types.StringValue("notification_gotify")
	n.Enabled = types.BoolValue(settings.GetEnabled())
	n.EmbedPoster = embedPoster(settings.AdditionalProperties)
	n.NotificationTypes = types.Int64Value(int64(settings.GetTypes()))
	n.URL = optionalString(options.Url)
	n.Token = optionalString(options.Token)
}
