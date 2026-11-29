package provider

import (
	"context"
	"strconv"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/devopsarr/terraform-provider-seerr/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const sonarrResourceName = "sonarr"

var (
	_ resource.Resource                = &SonarrResource{}
	_ resource.ResourceWithImportState = &SonarrResource{}
)

func NewSonarrResource() resource.Resource {
	return &SonarrResource{}
}

// SonarrResource defines the Sonarr server implementation.
type SonarrResource struct {
	client *seerr.APIClient
	auth   context.Context
}

// Sonarr describes the Sonarr server data model.
type Sonarr struct {
	Tags                         types.Set    `tfsdk:"tags"`
	AnimeTags                    types.Set    `tfsdk:"anime_tags"`
	ActiveAnimeProfileName       types.String `tfsdk:"active_anime_profile_name"`
	ExternalURL                  types.String `tfsdk:"external_url"`
	APIKey                       types.String `tfsdk:"api_key"`
	Name                         types.String `tfsdk:"name"`
	BaseURL                      types.String `tfsdk:"base_url"`
	Hostname                     types.String `tfsdk:"hostname"`
	ActiveProfileName            types.String `tfsdk:"active_profile_name"`
	ActiveDirectory              types.String `tfsdk:"active_directory"`
	SeriesType                   types.String `tfsdk:"series_type"`
	AnimeSeriesType              types.String `tfsdk:"anime_series_type"`
	MonitorNewItems              types.String `tfsdk:"monitor_new_items"`
	ActiveAnimeDirectory         types.String `tfsdk:"active_anime_directory"`
	ActiveProfileID              types.Int64  `tfsdk:"active_profile_id"`
	ActiveAnimeLanguageProfileID types.Int64  `tfsdk:"active_anime_language_profile_id"`
	ID                           types.Int64  `tfsdk:"id"`
	ActiveAnimeProfileID         types.Int64  `tfsdk:"active_anime_profile_id"`
	Port                         types.Int64  `tfsdk:"port"`
	ActiveLanguageProfileID      types.Int64  `tfsdk:"active_language_profile_id"`
	PreventSearch                types.Bool   `tfsdk:"prevent_search"`
	EnableSeasonFolders          types.Bool   `tfsdk:"enable_season_folders"`
	Is4k                         types.Bool   `tfsdk:"is_4k"`
	SyncEnabled                  types.Bool   `tfsdk:"sync_enabled"`
	TagRequests                  types.Bool   `tfsdk:"tag_requests"`
	IsDefault                    types.Bool   `tfsdk:"is_default"`
	UseSSL                       types.Bool   `tfsdk:"use_ssl"`
}

func (r *SonarrResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + sonarrResourceName
}

func (r *SonarrResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	seriesType := func(description, value string) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: description + ": `standard`, `daily` or `anime`.",
			Optional:            true,
			Computed:            true,
			Default:             stringdefault.StaticString(value),
		}
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "<!-- subcategory:Services -->\nSonarr server resource.\nFor more information refer to [Seerr API documentation](https://github.com/seerr-team/seerr).",
		Attributes: mergeAttributes(arrCommonAttributes("Sonarr"), map[string]schema.Attribute{
			"active_language_profile_id":       schema.Int64Attribute{MarkdownDescription: "Language profile ID (Sonarr v3 only).", Optional: true},
			"active_anime_profile_id":          schema.Int64Attribute{MarkdownDescription: "Anime quality profile ID.", Optional: true},
			"active_anime_profile_name":        schema.StringAttribute{MarkdownDescription: "Anime quality profile name.", Optional: true},
			"active_anime_directory":           schema.StringAttribute{MarkdownDescription: "Anime root folder.", Optional: true},
			"active_anime_language_profile_id": schema.Int64Attribute{MarkdownDescription: "Anime language profile ID (Sonarr v3 only).", Optional: true},
			"series_type":                      seriesType("Series type", "standard"),
			"anime_series_type":                seriesType("Anime series type", "anime"),
			"monitor_new_items": schema.StringAttribute{
				MarkdownDescription: "Monitor new seasons: `all` or `none`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("all"),
			},
			"enable_season_folders": schema.BoolAttribute{
				MarkdownDescription: "Use season folders.", Optional: true, Computed: true, Default: booldefault.StaticBool(false),
			},
			"anime_tags": schema.SetAttribute{
				MarkdownDescription: "Tag IDs applied to anime requests.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.Int64Type,
				Default:             setdefault.StaticValue(types.SetValueMust(types.Int64Type, []attr.Value{})),
			},
		}),
	}
}

func (r *SonarrResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if auth, client := resourceConfigure(ctx, req, resp); client != nil {
		r.client = client
		r.auth = auth
	}
}

func (r *SonarrResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var sonarr *Sonarr

	resp.Diagnostics.Append(req.Plan.Get(ctx, &sonarr)...)

	if resp.Diagnostics.HasError() {
		return
	}

	response, _, err := r.client.SettingsAPI.CreateSonarr(r.auth).SonarrSettings(*sonarr.read(ctx)).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Create, sonarrResourceName, err))

		return
	}

	tflog.Trace(ctx, "created "+sonarrResourceName+": "+strconv.Itoa(int(response.GetId())))
	sonarr.write(ctx, response)
	resp.Diagnostics.Append(resp.State.Set(ctx, &sonarr)...)
}

func (r *SonarrResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var sonarr *Sonarr

	resp.Diagnostics.Append(req.State.Get(ctx, &sonarr)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Seerr has no single-item GET for servers.
	list, _, err := r.client.SettingsAPI.ListSonarr(r.auth).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Read, sonarrResourceName, err))

		return
	}

	for i := range list {
		if int64(list[i].GetId()) == sonarr.ID.ValueInt64() {
			tflog.Trace(ctx, "read "+sonarrResourceName+": "+strconv.Itoa(int(list[i].GetId())))
			sonarr.write(ctx, &list[i])
			resp.Diagnostics.Append(resp.State.Set(ctx, &sonarr)...)

			return
		}
	}

	resp.State.RemoveResource(ctx)
}

func (r *SonarrResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var sonarr *Sonarr

	resp.Diagnostics.Append(req.Plan.Get(ctx, &sonarr)...)

	if resp.Diagnostics.HasError() {
		return
	}

	response, _, err := r.client.SettingsAPI.UpdateSonarr(r.auth, int32(sonarr.ID.ValueInt64())).SonarrSettings(*sonarr.read(ctx)).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Update, sonarrResourceName, err))

		return
	}

	tflog.Trace(ctx, "updated "+sonarrResourceName+": "+strconv.Itoa(int(response.GetId())))
	sonarr.write(ctx, response)
	resp.Diagnostics.Append(resp.State.Set(ctx, &sonarr)...)
}

func (r *SonarrResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var ID int64

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &ID)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, _, err := r.client.SettingsAPI.DeleteSonarr(r.auth, int32(ID)).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Delete, sonarrResourceName, err))

		return
	}

	tflog.Trace(ctx, "deleted "+sonarrResourceName+": "+strconv.Itoa(int(ID)))
	resp.State.RemoveResource(ctx)
}

func (r *SonarrResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importArrID(ctx, req, resp)
}

func (s *Sonarr) read(ctx context.Context) *seerr.SonarrSettings {
	settings := seerr.NewSonarrSettings(
		s.Name.ValueString(),
		s.Hostname.ValueString(),
		float32(s.Port.ValueInt64()),
		s.APIKey.ValueString(),
		s.UseSSL.ValueBool(),
		float32(s.ActiveProfileID.ValueInt64()),
		s.ActiveProfileName.ValueString(),
		s.ActiveDirectory.ValueString(),
		s.Is4k.ValueBool(),
		s.EnableSeasonFolders.ValueBool(),
		s.IsDefault.ValueBool(),
	)
	settings.BaseUrl = s.BaseURL.ValueStringPointer()
	settings.ExternalUrl = s.ExternalURL.ValueStringPointer()
	settings.SyncEnabled = s.SyncEnabled.ValueBoolPointer()
	settings.PreventSearch = s.PreventSearch.ValueBoolPointer()
	settings.ActiveLanguageProfileId = float32Pointer(s.ActiveLanguageProfileID)
	settings.ActiveAnimeProfileId = *seerr.NewNullableFloat32(float32Pointer(s.ActiveAnimeProfileID))
	settings.ActiveAnimeLanguageProfileId = *seerr.NewNullableFloat32(float32Pointer(s.ActiveAnimeLanguageProfileID))
	settings.ActiveAnimeProfileName = toNullableString(s.ActiveAnimeProfileName)
	settings.ActiveAnimeDirectory = toNullableString(s.ActiveAnimeDirectory)
	// Not in the SDK model but read by Seerr; PUT replaces the whole object.
	settings.AdditionalProperties = map[string]interface{}{
		"tags":            int64Set(ctx, s.Tags),
		"animeTags":       int64Set(ctx, s.AnimeTags),
		"tagRequests":     s.TagRequests.ValueBool(),
		"seriesType":      s.SeriesType.ValueString(),
		"animeSeriesType": s.AnimeSeriesType.ValueString(),
		"monitorNewItems": s.MonitorNewItems.ValueString(),
	}

	return settings
}

func (s *Sonarr) write(ctx context.Context, settings *seerr.SonarrSettings) {
	s.ID = types.Int64Value(int64(settings.GetId()))
	s.Name = types.StringValue(settings.GetName())
	s.Hostname = types.StringValue(settings.GetHostname())
	s.Port = types.Int64Value(int64(settings.GetPort()))
	s.APIKey = types.StringValue(settings.GetApiKey())
	s.UseSSL = types.BoolValue(settings.GetUseSsl())
	s.BaseURL = optionalString(settings.BaseUrl)
	s.ActiveProfileID = types.Int64Value(int64(settings.GetActiveProfileId()))
	s.ActiveProfileName = types.StringValue(settings.GetActiveProfileName())
	s.ActiveDirectory = types.StringValue(settings.GetActiveDirectory())
	s.ActiveLanguageProfileID = optionalInt64(settings.ActiveLanguageProfileId)
	s.ActiveAnimeProfileID = optionalInt64(settings.ActiveAnimeProfileId.Get())
	s.ActiveAnimeLanguageProfileID = optionalInt64(settings.ActiveAnimeLanguageProfileId.Get())
	s.ActiveAnimeProfileName = nullableString(settings.ActiveAnimeProfileName)
	s.ActiveAnimeDirectory = nullableString(settings.ActiveAnimeDirectory)
	s.EnableSeasonFolders = types.BoolValue(settings.GetEnableSeasonFolders())
	s.Is4k = types.BoolValue(settings.GetIs4k())
	s.IsDefault = types.BoolValue(settings.GetIsDefault())
	s.ExternalURL = optionalString(settings.ExternalUrl)
	s.SyncEnabled = types.BoolValue(settings.GetSyncEnabled())
	s.PreventSearch = types.BoolValue(settings.GetPreventSearch())
	s.TagRequests = additionalBool(settings.AdditionalProperties, "tagRequests")
	s.Tags = additionalInt64Set(ctx, settings.AdditionalProperties, "tags")
	s.AnimeTags = additionalInt64Set(ctx, settings.AdditionalProperties, "animeTags")
	s.SeriesType = additionalString(settings.AdditionalProperties, "seriesType", "standard")
	s.AnimeSeriesType = additionalString(settings.AdditionalProperties, "animeSeriesType", "anime")
	s.MonitorNewItems = additionalString(settings.AdditionalProperties, "monitorNewItems", "all")
}

func float32Pointer(v types.Int64) *float32 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}

	f := float32(v.ValueInt64())

	return &f
}

func optionalInt64(v *float32) types.Int64 {
	if v == nil {
		return types.Int64Null()
	}

	return types.Int64Value(int64(*v))
}
