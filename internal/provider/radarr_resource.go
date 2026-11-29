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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const radarrResourceName = "radarr"

var (
	_ resource.Resource                = &RadarrResource{}
	_ resource.ResourceWithImportState = &RadarrResource{}
)

func NewRadarrResource() resource.Resource {
	return &RadarrResource{}
}

// RadarrResource defines the Radarr server implementation.
type RadarrResource struct {
	client *seerr.APIClient
	auth   context.Context
}

// Radarr describes the Radarr server data model.
type Radarr struct {
	Tags                types.Set    `tfsdk:"tags"`
	ActiveProfileName   types.String `tfsdk:"active_profile_name"`
	MinimumAvailability types.String `tfsdk:"minimum_availability"`
	Name                types.String `tfsdk:"name"`
	APIKey              types.String `tfsdk:"api_key"`
	ExternalURL         types.String `tfsdk:"external_url"`
	BaseURL             types.String `tfsdk:"base_url"`
	ActiveDirectory     types.String `tfsdk:"active_directory"`
	Hostname            types.String `tfsdk:"hostname"`
	ID                  types.Int64  `tfsdk:"id"`
	ActiveProfileID     types.Int64  `tfsdk:"active_profile_id"`
	Port                types.Int64  `tfsdk:"port"`
	Is4k                types.Bool   `tfsdk:"is_4k"`
	IsDefault           types.Bool   `tfsdk:"is_default"`
	UseSSL              types.Bool   `tfsdk:"use_ssl"`
	SyncEnabled         types.Bool   `tfsdk:"sync_enabled"`
	PreventSearch       types.Bool   `tfsdk:"prevent_search"`
	TagRequests         types.Bool   `tfsdk:"tag_requests"`
}

func (r *RadarrResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + radarrResourceName
}

func (r *RadarrResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "<!-- subcategory:Services -->\nRadarr server resource.\nFor more information refer to [Seerr API documentation](https://github.com/seerr-team/seerr).",
		Attributes: mergeAttributes(arrCommonAttributes("Radarr"), map[string]schema.Attribute{
			"minimum_availability": schema.StringAttribute{
				MarkdownDescription: "Minimum availability: `announced`, `inCinemas` or `released`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("released"),
			},
		}),
	}
}

func (r *RadarrResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if auth, client := resourceConfigure(ctx, req, resp); client != nil {
		r.client = client
		r.auth = auth
	}
}

func (r *RadarrResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var radarr *Radarr

	resp.Diagnostics.Append(req.Plan.Get(ctx, &radarr)...)

	if resp.Diagnostics.HasError() {
		return
	}

	response, _, err := r.client.SettingsAPI.CreateRadarr(r.auth).RadarrSettings(*radarr.read(ctx)).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Create, radarrResourceName, err))

		return
	}

	tflog.Trace(ctx, "created "+radarrResourceName+": "+strconv.Itoa(int(response.GetId())))
	radarr.write(ctx, response)
	resp.Diagnostics.Append(resp.State.Set(ctx, &radarr)...)
}

func (r *RadarrResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var radarr *Radarr

	resp.Diagnostics.Append(req.State.Get(ctx, &radarr)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Seerr has no single-item GET for servers.
	list, _, err := r.client.SettingsAPI.ListRadarr(r.auth).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Read, radarrResourceName, err))

		return
	}

	for i := range list {
		if int64(list[i].GetId()) == radarr.ID.ValueInt64() {
			tflog.Trace(ctx, "read "+radarrResourceName+": "+strconv.Itoa(int(list[i].GetId())))
			radarr.write(ctx, &list[i])
			resp.Diagnostics.Append(resp.State.Set(ctx, &radarr)...)

			return
		}
	}

	resp.State.RemoveResource(ctx)
}

func (r *RadarrResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var radarr *Radarr

	resp.Diagnostics.Append(req.Plan.Get(ctx, &radarr)...)

	if resp.Diagnostics.HasError() {
		return
	}

	response, _, err := r.client.SettingsAPI.UpdateRadarr(r.auth, int32(radarr.ID.ValueInt64())).RadarrSettings(*radarr.read(ctx)).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Update, radarrResourceName, err))

		return
	}

	tflog.Trace(ctx, "updated "+radarrResourceName+": "+strconv.Itoa(int(response.GetId())))
	radarr.write(ctx, response)
	resp.Diagnostics.Append(resp.State.Set(ctx, &radarr)...)
}

func (r *RadarrResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var ID int64

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &ID)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, _, err := r.client.SettingsAPI.DeleteRadarr(r.auth, int32(ID)).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Delete, radarrResourceName, err))

		return
	}

	tflog.Trace(ctx, "deleted "+radarrResourceName+": "+strconv.Itoa(int(ID)))
	resp.State.RemoveResource(ctx)
}

func (r *RadarrResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importArrID(ctx, req, resp)
}

func (r *Radarr) read(ctx context.Context) *seerr.RadarrSettings {
	settings := seerr.NewRadarrSettings(
		r.Name.ValueString(),
		r.Hostname.ValueString(),
		float32(r.Port.ValueInt64()),
		r.APIKey.ValueString(),
		r.UseSSL.ValueBool(),
		float32(r.ActiveProfileID.ValueInt64()),
		r.ActiveProfileName.ValueString(),
		r.ActiveDirectory.ValueString(),
		r.Is4k.ValueBool(),
		r.MinimumAvailability.ValueString(),
		r.IsDefault.ValueBool(),
	)
	settings.BaseUrl = r.BaseURL.ValueStringPointer()
	settings.ExternalUrl = r.ExternalURL.ValueStringPointer()
	settings.SyncEnabled = r.SyncEnabled.ValueBoolPointer()
	settings.PreventSearch = r.PreventSearch.ValueBoolPointer()
	// Not in the SDK model but read by Seerr; PUT replaces the whole object.
	settings.AdditionalProperties = map[string]interface{}{
		"tags":        int64Set(ctx, r.Tags),
		"tagRequests": r.TagRequests.ValueBool(),
	}

	return settings
}

func (r *Radarr) write(ctx context.Context, settings *seerr.RadarrSettings) {
	r.ID = types.Int64Value(int64(settings.GetId()))
	r.Name = types.StringValue(settings.GetName())
	r.Hostname = types.StringValue(settings.GetHostname())
	r.Port = types.Int64Value(int64(settings.GetPort()))
	r.APIKey = types.StringValue(settings.GetApiKey())
	r.UseSSL = types.BoolValue(settings.GetUseSsl())
	r.BaseURL = optionalString(settings.BaseUrl)
	r.ActiveProfileID = types.Int64Value(int64(settings.GetActiveProfileId()))
	r.ActiveProfileName = types.StringValue(settings.GetActiveProfileName())
	r.ActiveDirectory = types.StringValue(settings.GetActiveDirectory())
	r.MinimumAvailability = types.StringValue(settings.GetMinimumAvailability())
	r.Is4k = types.BoolValue(settings.GetIs4k())
	r.IsDefault = types.BoolValue(settings.GetIsDefault())
	r.ExternalURL = optionalString(settings.ExternalUrl)
	r.SyncEnabled = types.BoolValue(settings.GetSyncEnabled())
	r.PreventSearch = types.BoolValue(settings.GetPreventSearch())
	r.TagRequests = additionalBool(settings.AdditionalProperties, "tagRequests")
	r.Tags = additionalInt64Set(ctx, settings.AdditionalProperties, "tags")
}

// Helpers shared by Radarr and Sonarr.

func arrCommonAttributes(app string) map[string]schema.Attribute {
	optionalBool := func(description string) schema.BoolAttribute {
		return schema.BoolAttribute{MarkdownDescription: description, Optional: true, Computed: true, Default: booldefault.StaticBool(false)}
	}

	return map[string]schema.Attribute{
		"id": schema.Int64Attribute{
			MarkdownDescription: app + " server ID.",
			Computed:            true,
			PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
		},
		"name":                schema.StringAttribute{MarkdownDescription: "Server name.", Required: true},
		"hostname":            schema.StringAttribute{MarkdownDescription: "Hostname or IP.", Required: true},
		"port":                schema.Int64Attribute{MarkdownDescription: "Port.", Required: true},
		"api_key":             schema.StringAttribute{MarkdownDescription: app + " API key.", Required: true, Sensitive: true},
		"use_ssl":             optionalBool("Connect with SSL."),
		"base_url":            schema.StringAttribute{MarkdownDescription: "URL base.", Optional: true},
		"active_profile_id":   schema.Int64Attribute{MarkdownDescription: "Quality profile ID.", Required: true},
		"active_profile_name": schema.StringAttribute{MarkdownDescription: "Quality profile name.", Required: true},
		"active_directory":    schema.StringAttribute{MarkdownDescription: "Root folder.", Required: true},
		"is_4k":               optionalBool("4K server."),
		"is_default":          optionalBool("Default server for its type (4K or not)."),
		"external_url":        schema.StringAttribute{MarkdownDescription: "External URL.", Optional: true},
		"sync_enabled":        optionalBool("Enable scan."),
		"prevent_search":      optionalBool("Do not search automatically on request."),
		"tag_requests":        optionalBool("Tag requests with the requesting user."),
		"tags": schema.SetAttribute{
			MarkdownDescription: "Tag IDs applied to requests.",
			Optional:            true,
			Computed:            true,
			ElementType:         types.Int64Type,
			Default:             setdefault.StaticValue(types.SetValueMust(types.Int64Type, []attr.Value{})),
		},
	}
}

func mergeAttributes(maps ...map[string]schema.Attribute) map[string]schema.Attribute {
	out := map[string]schema.Attribute{}

	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}

	return out
}

func importArrID(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(helpers.UnexpectedImportIdentifier, "Expected a numeric server ID, got: "+req.ID)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	tflog.Trace(ctx, "imported server: "+req.ID)
}

func int64Set(ctx context.Context, set types.Set) []int64 {
	values := []int64{}
	if !set.IsNull() && !set.IsUnknown() {
		set.ElementsAs(ctx, &values, false)
	}

	return values
}

func additionalInt64Set(ctx context.Context, additional map[string]interface{}, key string) types.Set {
	values := []int64{}

	if list, ok := additional[key].([]interface{}); ok {
		for _, v := range list {
			if f, ok := v.(float64); ok {
				values = append(values, int64(f))
			}
		}
	}

	set, _ := types.SetValueFrom(ctx, types.Int64Type, values)

	return set
}

func additionalBool(additional map[string]interface{}, key string) types.Bool {
	v, _ := additional[key].(bool)

	return types.BoolValue(v)
}

func additionalString(additional map[string]interface{}, key, fallback string) types.String {
	if v, ok := additional[key].(string); ok && v != "" {
		return types.StringValue(v)
	}

	return types.StringValue(fallback)
}
