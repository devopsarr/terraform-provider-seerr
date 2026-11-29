package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/devopsarr/terraform-provider-seerr/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const settingsMainDataSourceName = "settings_main"

var _ datasource.DataSource = &SettingsMainDataSource{}

func NewSettingsMainDataSource() datasource.DataSource {
	return &SettingsMainDataSource{}
}

type SettingsMainDataSource struct {
	client *seerr.APIClient
	auth   context.Context
}

type SettingsMain struct {
	ID                     types.String `tfsdk:"id"`
	AppLanguage            types.String `tfsdk:"app_language"`
	ApplicationTitle       types.String `tfsdk:"application_title"`
	ApplicationURL         types.String `tfsdk:"application_url"`
	MediaServerType        types.Int64  `tfsdk:"media_server_type"`
	DefaultPermissions     types.Int64  `tfsdk:"default_permissions"`
	HideAvailable          types.Bool   `tfsdk:"hide_available"`
	PartialRequestsEnabled types.Bool   `tfsdk:"partial_requests_enabled"`
	LocalLogin             types.Bool   `tfsdk:"local_login"`
	NewPlexLogin           types.Bool   `tfsdk:"new_plex_login"`
	EnableSpecialEpisodes  types.Bool   `tfsdk:"enable_special_episodes"`
}

func (d *SettingsMainDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + settingsMainDataSourceName
}

func (d *SettingsMainDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "<!-- subcategory:System -->\nMain Settings data source.\nFor more information refer to [Seerr API documentation](https://github.com/seerr-team/seerr).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Settings ID.",
				Computed:            true,
			},
			"app_language": schema.StringAttribute{
				MarkdownDescription: "Application language code.",
				Computed:            true,
			},
			"application_title": schema.StringAttribute{
				MarkdownDescription: "Seerr instance name.",
				Computed:            true,
			},
			"application_url": schema.StringAttribute{
				MarkdownDescription: "Seerr application URL.",
				Computed:            true,
			},
			"hide_available": schema.BoolAttribute{
				MarkdownDescription: "Hide available content flag.",
				Computed:            true,
			},
			"partial_requests_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable partial requests.",
				Computed:            true,
			},
			"local_login": schema.BoolAttribute{
				MarkdownDescription: "Allow local login.",
				Computed:            true,
			},
			"media_server_type": schema.Int64Attribute{
				MarkdownDescription: "Media server type.",
				Computed:            true,
			},
			"new_plex_login": schema.BoolAttribute{
				MarkdownDescription: "Enable new Plex login.",
				Computed:            true,
			},
			"default_permissions": schema.Int64Attribute{
				MarkdownDescription: "Default user permissions.",
				Computed:            true,
			},
			"enable_special_episodes": schema.BoolAttribute{
				MarkdownDescription: "Enable special episodes.",
				Computed:            true,
			},
		},
	}
}

func (d *SettingsMainDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if auth, client := dataSourceConfigure(ctx, req, resp); client != nil {
		d.client = client
		d.auth = auth
	}
}

func (d *SettingsMainDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	response, _, err := d.client.SettingsAPI.GetMain(d.auth).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Read, settingsMainDataSourceName, err))

		return
	}

	settings := SettingsMain{}
	settings.write(response)
	resp.Diagnostics.Append(resp.State.Set(ctx, settings)...)
}

func (s *SettingsMain) write(settingsObj *seerr.MainSettings) {
	s.ID = types.StringValue("settings_main")
	if val := settingsObj.GetAppLanguage(); val != "" {
		s.AppLanguage = types.StringValue(val)
	}

	if val := settingsObj.GetApplicationTitle(); val != "" {
		s.ApplicationTitle = types.StringValue(val)
	}

	if val := settingsObj.GetApplicationUrl(); val != "" {
		s.ApplicationURL = types.StringValue(val)
	}

	if val, ok := settingsObj.GetHideAvailableOk(); ok && val != nil {
		s.HideAvailable = types.BoolPointerValue(val)
	}

	if val, ok := settingsObj.GetPartialRequestsEnabledOk(); ok && val != nil {
		s.PartialRequestsEnabled = types.BoolPointerValue(val)
	}

	if val, ok := settingsObj.GetLocalLoginOk(); ok && val != nil {
		s.LocalLogin = types.BoolPointerValue(val)
	}

	if val, ok := settingsObj.GetMediaServerTypeOk(); ok && val != nil {
		s.MediaServerType = types.Int64Value(int64(*val))
	}

	if val, ok := settingsObj.GetNewPlexLoginOk(); ok && val != nil {
		s.NewPlexLogin = types.BoolPointerValue(val)
	}

	if val, ok := settingsObj.GetDefaultPermissionsOk(); ok && val != nil {
		s.DefaultPermissions = types.Int64Value(int64(*val))
	}

	if val, ok := settingsObj.GetEnableSpecialEpisodesOk(); ok && val != nil {
		s.EnableSpecialEpisodes = types.BoolPointerValue(val)
	}
}
