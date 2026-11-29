package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/devopsarr/terraform-provider-seerr/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const userDataSourceName = "user"

var _ datasource.DataSource = &UserDataSource{}

func NewUserDataSource() datasource.DataSource {
	return &UserDataSource{}
}

type UserDataSource struct {
	client *seerr.APIClient
	auth   context.Context
}

type UserData struct {
	JellyfinAuthToken types.String `tfsdk:"jellyfin_auth_token"`
	Email             types.String `tfsdk:"email"`
	Username          types.String `tfsdk:"username"`
	PlexUsername      types.String `tfsdk:"plex_username"`
	PlexToken         types.String `tfsdk:"plex_token"`
	Avatar            types.String `tfsdk:"avatar"`
	CreatedAt         types.String `tfsdk:"created_at"`
	UpdatedAt         types.String `tfsdk:"updated_at"`
	ID                types.Int64  `tfsdk:"id"`
	UserID            types.Int64  `tfsdk:"user_id"`
	UserType          types.Int64  `tfsdk:"user_type"`
	Permissions       types.Int64  `tfsdk:"permissions"`
	RequestCount      types.Int64  `tfsdk:"request_count"`
}

func (d *UserDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + userDataSourceName
}

func (d *UserDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "<!-- subcategory:System -->\nUser data source.\nFor more information refer to [Seerr API documentation](https://github.com/seerr-team/seerr).",
		Attributes: map[string]schema.Attribute{
			"user_id": schema.Int64Attribute{
				MarkdownDescription: "The ID of the user.",
				Required:            true,
			},
			"id": schema.Int64Attribute{
				MarkdownDescription: "User ID.",
				Computed:            true,
			},
			"email": schema.StringAttribute{
				MarkdownDescription: "User email.",
				Computed:            true,
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "Username.",
				Computed:            true,
			},
			"plex_username": schema.StringAttribute{
				MarkdownDescription: "Plex username.",
				Computed:            true,
			},
			"plex_token": schema.StringAttribute{
				MarkdownDescription: "Plex token (sensitive).",
				Computed:            true,
				Sensitive:           true,
			},
			"jellyfin_auth_token": schema.StringAttribute{
				MarkdownDescription: "Jellyfin auth token (sensitive).",
				Computed:            true,
				Sensitive:           true,
			},
			"user_type": schema.Int64Attribute{
				MarkdownDescription: "User type.",
				Computed:            true,
			},
			"permissions": schema.Int64Attribute{
				MarkdownDescription: "User permissions.",
				Computed:            true,
			},
			"avatar": schema.StringAttribute{
				MarkdownDescription: "Avatar URL.",
				Computed:            true,
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Creation date.",
				Computed:            true,
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "Last update date.",
				Computed:            true,
			},
			"request_count": schema.Int64Attribute{
				MarkdownDescription: "Number of requests.",
				Computed:            true,
			},
		},
	}
}

func (d *UserDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if auth, client := dataSourceConfigure(ctx, req, resp); client != nil {
		d.client = client
		d.auth = auth
	}
}

func (d *UserDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var userData UserData
	resp.Diagnostics.Append(req.Config.Get(ctx, &userData)...)

	if resp.Diagnostics.HasError() {
		return
	}

	response, _, err := d.client.UsersAPI.GetUserByUserId(d.auth, float32(userData.UserID.ValueInt64())).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Read, userDataSourceName, err))

		return
	}

	user := UserData{UserID: userData.UserID}
	user.write(response)
	resp.Diagnostics.Append(resp.State.Set(ctx, user)...)
}

func (s *UserData) write(userObj *seerr.User) {
	s.ID = types.Int64Value(int64(userObj.GetId()))

	s.Email = types.StringValue(userObj.GetEmail())
	if val := userObj.GetUsername(); val != "" {
		s.Username = types.StringValue(val)
	}

	if val := userObj.GetPlexUsername(); val != "" {
		s.PlexUsername = types.StringValue(val)
	}

	if val := userObj.GetPlexToken(); val != "" {
		s.PlexToken = types.StringValue(val)
	}

	if val := userObj.GetJellyfinAuthToken(); val != "" {
		s.JellyfinAuthToken = types.StringValue(val)
	}

	if val, ok := userObj.GetUserTypeOk(); ok && val != nil {
		s.UserType = types.Int64Value(int64(*val))
	}

	if val, ok := userObj.GetPermissionsOk(); ok && val != nil {
		s.Permissions = types.Int64Value(int64(*val))
	}

	if val := userObj.GetAvatar(); val != "" {
		s.Avatar = types.StringValue(val)
	}

	s.CreatedAt = types.StringValue(userObj.GetCreatedAt())

	s.UpdatedAt = types.StringValue(userObj.GetUpdatedAt())
	if val, ok := userObj.GetRequestCountOk(); ok && val != nil {
		s.RequestCount = types.Int64Value(int64(*val))
	}
}
