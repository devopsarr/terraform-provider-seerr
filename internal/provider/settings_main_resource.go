package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/devopsarr/terraform-provider-seerr/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const settingsMainResourceName = "settings_main"

var (
	_ resource.Resource                = &SettingsMainResource{}
	_ resource.ResourceWithImportState = &SettingsMainResource{}
)

func NewSettingsMainResource() resource.Resource {
	return &SettingsMainResource{}
}

// SettingsMainResource defines the main settings implementation.
type SettingsMainResource struct {
	client *seerr.APIClient
	auth   context.Context
}

func (r *SettingsMainResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + settingsMainResourceName
}

func (r *SettingsMainResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	optionalString := func(description string) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: description,
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		}
	}
	optionalBool := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{
			MarkdownDescription: description,
			Optional:            true,
			Computed:            true,
			PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
		}
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "<!-- subcategory:System -->\nMain settings resource. Unset attributes keep their current value; destroying the resource leaves settings untouched.\n" +
			"The API key and media server type are intentionally not managed.\nFor more information refer to [Seerr API documentation](https://github.com/seerr-team/seerr).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Settings ID.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"app_language":             optionalString("Application language code."),
			"application_title":        optionalString("Seerr instance name."),
			"application_url":          optionalString("Seerr application URL."),
			"hide_available":           optionalBool("Hide available content flag."),
			"partial_requests_enabled": optionalBool("Enable partial requests."),
			"local_login":              optionalBool("Allow local login."),
			"new_plex_login":           optionalBool("Enable new Plex login."),
			"enable_special_episodes":  optionalBool("Enable special episodes."),
			"default_permissions": schema.Int64Attribute{
				MarkdownDescription: "Default permissions for new users.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"media_server_type": schema.Int64Attribute{
				MarkdownDescription: "Media server type.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *SettingsMainResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if auth, client := resourceConfigure(ctx, req, resp); client != nil {
		r.client = client
		r.auth = auth
	}
}

func (r *SettingsMainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var settings *SettingsMainResourceData

	resp.Diagnostics.Append(req.Plan.Get(ctx, &settings)...)

	if resp.Diagnostics.HasError() {
		return
	}

	r.save(ctx, settings, helpers.Create, resp.Diagnostics.AddError)

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &settings)...)
}

func (r *SettingsMainResource) Read(ctx context.Context, _ resource.ReadRequest, resp *resource.ReadResponse) {
	response, _, err := r.client.SettingsAPI.GetMain(r.auth).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Read, settingsMainResourceName, err))

		return
	}

	tflog.Trace(ctx, "read "+settingsMainResourceName)

	settings := SettingsMainResourceData{}
	settings.write(response)
	resp.Diagnostics.Append(resp.State.Set(ctx, &settings)...)
}

func (r *SettingsMainResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var settings *SettingsMainResourceData

	resp.Diagnostics.Append(req.Plan.Get(ctx, &settings)...)

	if resp.Diagnostics.HasError() {
		return
	}

	r.save(ctx, settings, helpers.Update, resp.Diagnostics.AddError)

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &settings)...)
}

func (r *SettingsMainResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Trace(ctx, "decoupled "+settingsMainResourceName+": not deleted on Seerr")
	resp.State.RemoveResource(ctx)
}

func (r *SettingsMainResource) ImportState(ctx context.Context, _ resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	tflog.Trace(ctx, "imported "+settingsMainResourceName)
	resp.Diagnostics.Append(resp.State.Set(ctx, &SettingsMainResourceData{ID: types.StringValue(settingsMainResourceName)})...)
}

// save posts only the configured values; Seerr merges them into the existing settings.
func (r *SettingsMainResource) save(ctx context.Context, settings *SettingsMainResourceData, action string, addError func(string, string)) {
	response, _, err := r.client.SettingsAPI.CreateMain(r.auth).MainSettings(*settings.read()).Execute()
	if err != nil {
		addError(helpers.ClientError, helpers.ParseClientError(action, settingsMainResourceName, err))

		return
	}

	tflog.Trace(ctx, action+" "+settingsMainResourceName)
	settings.write(response)
}

// SettingsMainResourceData describes the main settings resource data model.
type SettingsMainResourceData struct {
	ID                     types.String `tfsdk:"id"`
	AppLanguage            types.String `tfsdk:"app_language"`
	ApplicationTitle       types.String `tfsdk:"application_title"`
	ApplicationURL         types.String `tfsdk:"application_url"`
	HideAvailable          types.Bool   `tfsdk:"hide_available"`
	PartialRequestsEnabled types.Bool   `tfsdk:"partial_requests_enabled"`
	LocalLogin             types.Bool   `tfsdk:"local_login"`
	NewPlexLogin           types.Bool   `tfsdk:"new_plex_login"`
	EnableSpecialEpisodes  types.Bool   `tfsdk:"enable_special_episodes"`
	DefaultPermissions     types.Int64  `tfsdk:"default_permissions"`
	MediaServerType        types.Int64  `tfsdk:"media_server_type"`
}

func (s *SettingsMainResourceData) read() *seerr.MainSettings {
	settings := seerr.NewMainSettings()

	if v := s.AppLanguage; !v.IsUnknown() && !v.IsNull() {
		settings.SetAppLanguage(v.ValueString())
	}

	if v := s.ApplicationTitle; !v.IsUnknown() && !v.IsNull() {
		settings.SetApplicationTitle(v.ValueString())
	}

	if v := s.ApplicationURL; !v.IsUnknown() && !v.IsNull() {
		settings.SetApplicationUrl(v.ValueString())
	}

	settings.HideAvailable = knownBool(s.HideAvailable)
	settings.PartialRequestsEnabled = knownBool(s.PartialRequestsEnabled)
	settings.LocalLogin = knownBool(s.LocalLogin)
	settings.NewPlexLogin = knownBool(s.NewPlexLogin)
	settings.EnableSpecialEpisodes = knownBool(s.EnableSpecialEpisodes)

	if v := s.DefaultPermissions; !v.IsUnknown() && !v.IsNull() {
		settings.SetDefaultPermissions(float32(v.ValueInt64()))
	}

	return settings
}

func (s *SettingsMainResourceData) write(settings *seerr.MainSettings) {
	s.ID = types.StringValue(settingsMainResourceName)
	s.AppLanguage = types.StringValue(settings.GetAppLanguage())
	s.ApplicationTitle = types.StringValue(settings.GetApplicationTitle())
	s.ApplicationURL = types.StringValue(settings.GetApplicationUrl())
	s.HideAvailable = types.BoolValue(settings.GetHideAvailable())
	s.PartialRequestsEnabled = types.BoolValue(settings.GetPartialRequestsEnabled())
	s.LocalLogin = types.BoolValue(settings.GetLocalLogin())
	s.NewPlexLogin = types.BoolValue(settings.GetNewPlexLogin())
	s.EnableSpecialEpisodes = types.BoolValue(settings.GetEnableSpecialEpisodes())
	s.DefaultPermissions = types.Int64Value(int64(settings.GetDefaultPermissions()))
	s.MediaServerType = types.Int64Value(int64(settings.GetMediaServerType()))
}

func knownBool(v types.Bool) *bool {
	if v.IsUnknown() || v.IsNull() {
		return nil
	}

	return v.ValueBoolPointer()
}
