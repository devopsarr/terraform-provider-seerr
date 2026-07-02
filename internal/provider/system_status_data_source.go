package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/devopsarr/terraform-provider-seerr/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const systemStatusDataSourceName = "system_status"

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &SystemStatusDataSource{}

func NewSystemStatusDataSource() datasource.DataSource {
	return &SystemStatusDataSource{}
}

// SystemStatusDataSource defines the system status implementation.
type SystemStatusDataSource struct {
	client *seerr.APIClient
	auth   context.Context
}

// SystemStatus describes the system status data model.
type SystemStatus struct {
	Version         types.String `tfsdk:"version"`
	CommitTag       types.String `tfsdk:"commit_tag"`
	ID              types.Int64  `tfsdk:"id"`
	CommitsBehind   types.Int64  `tfsdk:"commits_behind"`
	UpdateAvailable types.Bool   `tfsdk:"update_available"`
	RestartRequired types.Bool   `tfsdk:"restart_required"`
}

func (d *SystemStatusDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + systemStatusDataSourceName
}

func (d *SystemStatusDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "<!-- subcategory:System -->\nSystem Status data source.\nFor more information refer to [Seerr API documentation](https://github.com/seerr-team/seerr).",
		Attributes: map[string]schema.Attribute{
			// TODO: remove ID once framework support tests without ID
			// https://www.terraform.io/plugin/framework/acctests#implement-id-attribute
			"id": schema.Int64Attribute{
				MarkdownDescription: "System Status ID.",
				Computed:            true,
			},
			"version": schema.StringAttribute{
				MarkdownDescription: "Seerr version.",
				Computed:            true,
			},
			"commit_tag": schema.StringAttribute{
				MarkdownDescription: "Git commit tag.",
				Computed:            true,
			},
			"update_available": schema.BoolAttribute{
				MarkdownDescription: "Whether an update is available.",
				Computed:            true,
			},
			"commits_behind": schema.Int64Attribute{
				MarkdownDescription: "Number of commits behind.",
				Computed:            true,
			},
			"restart_required": schema.BoolAttribute{
				MarkdownDescription: "Whether a restart is required.",
				Computed:            true,
			},
		},
	}
}

func (d *SystemStatusDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if auth, client := dataSourceConfigure(ctx, req, resp); client != nil {
		d.client = client
		d.auth = auth
	}
}

func (d *SystemStatusDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	// Get system status current value
	response, _, err := d.client.PublicAPI.GetStatus(d.auth).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Read, systemStatusDataSourceName, err))

		return
	}

	tflog.Trace(ctx, "read "+systemStatusDataSourceName)

	status := SystemStatus{}
	status.write(response)
	resp.Diagnostics.Append(resp.State.Set(ctx, status)...)
}

func (s *SystemStatus) write(status *seerr.GetStatus2XXResponse) {
	s.ID = types.Int64Value(int64(1))
	s.Version = types.StringValue(status.GetVersion())
	s.CommitTag = types.StringValue(status.GetCommitTag())
	s.UpdateAvailable = types.BoolValue(status.GetUpdateAvailable())
	s.CommitsBehind = types.Int64Value(int64(status.GetCommitsBehind()))
	s.RestartRequired = types.BoolValue(status.GetRestartRequired())
}
