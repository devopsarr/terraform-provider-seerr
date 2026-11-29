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

const defaultSMTPPort = 587

func NewNotificationEmailResource() resource.Resource {
	optionalBool := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: description, Optional: true, Computed: true, Default: booldefault.StaticBool(false)}
	}

	return newNotificationResource[NotificationEmail]("notification_email", "Email", map[string]schema.Attribute{
		"email_from":  schema.StringAttribute{MarkdownDescription: "Sender address.", Required: true},
		"smtp_host":   schema.StringAttribute{MarkdownDescription: "SMTP host.", Required: true},
		"sender_name": schema.StringAttribute{MarkdownDescription: "Sender name.", Optional: true},
		"smtp_port": schema.Int64Attribute{
			MarkdownDescription: "SMTP port.", Optional: true, Computed: true, Default: int64default.StaticInt64(defaultSMTPPort),
		},
		"secure":            optionalBool("Use implicit TLS."),
		"ignore_tls":        optionalBool("Disable STARTTLS."),
		"require_tls":       optionalBool("Always use STARTTLS."),
		"allow_self_signed": optionalBool("Allow self-signed certificates."),
		"auth_user":         schema.StringAttribute{MarkdownDescription: "SMTP username.", Optional: true},
		"auth_pass":         schema.StringAttribute{MarkdownDescription: "SMTP password.", Optional: true, Sensitive: true},
	})
}

// NotificationEmail describes the email notification data model.
type NotificationEmail struct {
	SenderName        types.String `tfsdk:"sender_name"`
	AuthPass          types.String `tfsdk:"auth_pass"`
	AuthUser          types.String `tfsdk:"auth_user"`
	ID                types.String `tfsdk:"id"`
	EmailFrom         types.String `tfsdk:"email_from"`
	SMTPHost          types.String `tfsdk:"smtp_host"`
	NotificationTypes types.Int64  `tfsdk:"notification_types"`
	SMTPPort          types.Int64  `tfsdk:"smtp_port"`
	Secure            types.Bool   `tfsdk:"secure"`
	IgnoreTLS         types.Bool   `tfsdk:"ignore_tls"`
	RequireTLS        types.Bool   `tfsdk:"require_tls"`
	AllowSelfSigned   types.Bool   `tfsdk:"allow_self_signed"`
	EmbedPoster       types.Bool   `tfsdk:"embed_poster"`
	Enabled           types.Bool   `tfsdk:"enabled"`
}

func (n *NotificationEmail) load(ctx context.Context, client *seerr.APIClient) error {
	response, _, err := client.SettingsAPI.GetNotificationsEmail(ctx).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationEmail) save(ctx context.Context, client *seerr.APIClient) error {
	port := float32(n.SMTPPort.ValueInt64())

	options := seerr.NewNotificationEmailSettingsOptions()
	options.EmailFrom = n.EmailFrom.ValueStringPointer()
	options.SmtpHost = n.SMTPHost.ValueStringPointer()
	options.SenderName = n.SenderName.ValueStringPointer()
	options.SmtpPort = &port
	options.Secure = n.Secure.ValueBoolPointer()
	options.IgnoreTls = n.IgnoreTLS.ValueBoolPointer()
	options.RequireTls = n.RequireTLS.ValueBoolPointer()
	options.AllowSelfSigned = n.AllowSelfSigned.ValueBoolPointer()
	options.AuthUser = toNullableString(n.AuthUser)
	options.AuthPass = toNullableString(n.AuthPass)

	settings := seerr.NotificationEmailSettings{
		Enabled:              n.Enabled.ValueBoolPointer(),
		Types:                notificationTypes(n.NotificationTypes),
		Options:              options,
		AdditionalProperties: withEmbedPoster(n.EmbedPoster),
	}

	response, _, err := client.SettingsAPI.CreateNotificationsEmail(ctx).NotificationEmailSettings(settings).Execute()
	if err != nil {
		return err
	}

	n.write(response)

	return nil
}

func (n *NotificationEmail) disable() { n.Enabled = types.BoolValue(false) }

func (n *NotificationEmail) write(settings *seerr.NotificationEmailSettings) {
	options := settings.GetOptions()
	n.ID = types.StringValue("notification_email")
	n.Enabled = types.BoolValue(settings.GetEnabled())
	n.EmbedPoster = embedPoster(settings.AdditionalProperties)
	n.NotificationTypes = types.Int64Value(int64(settings.GetTypes()))
	n.EmailFrom = optionalString(options.EmailFrom)
	n.SMTPHost = optionalString(options.SmtpHost)
	n.SenderName = optionalString(options.SenderName)
	n.SMTPPort = types.Int64Value(int64(options.GetSmtpPort()))
	n.Secure = types.BoolValue(options.GetSecure())
	n.IgnoreTLS = types.BoolValue(options.GetIgnoreTls())
	n.RequireTLS = types.BoolValue(options.GetRequireTls())
	n.AllowSelfSigned = types.BoolValue(options.GetAllowSelfSigned())
	n.AuthUser = nullableString(options.AuthUser)
	n.AuthPass = nullableString(options.AuthPass)
}
