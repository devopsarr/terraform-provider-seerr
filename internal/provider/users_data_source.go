package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/devopsarr/terraform-provider-seerr/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const usersDataSourceName = "users"

var _ datasource.DataSource = &UsersDataSource{}

func NewUsersDataSource() datasource.DataSource {
	return &UsersDataSource{}
}

type UsersDataSource struct {
	client *seerr.APIClient
	auth   context.Context
}

type PageInfo struct {
	Page    types.Int64 `tfsdk:"page"`
	Pages   types.Int64 `tfsdk:"pages"`
	Results types.Int64 `tfsdk:"total_results"`
}

type User struct {
	Email             types.String `tfsdk:"email"`
	Username          types.String `tfsdk:"username"`
	PlexUsername      types.String `tfsdk:"plex_username"`
	PlexToken         types.String `tfsdk:"plex_token"`
	JellyfinAuthToken types.String `tfsdk:"jellyfin_auth_token"`
	Avatar            types.String `tfsdk:"avatar"`
	CreatedAt         types.String `tfsdk:"created_at"`
	UpdatedAt         types.String `tfsdk:"updated_at"`
	ID                types.Int64  `tfsdk:"id"`
	UserType          types.Int64  `tfsdk:"user_type"`
	Permissions       types.Int64  `tfsdk:"permissions"`
	RequestCount      types.Int64  `tfsdk:"request_count"`
}

type Users struct {
	ID       types.String `tfsdk:"id"`
	Results  []User       `tfsdk:"results"`
	PageInfo PageInfo     `tfsdk:"page_info"`
}

func (d *UsersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + usersDataSourceName
}

func (d *UsersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "<!-- subcategory:System -->\nUsers data source.\nFor more information refer to [Seerr API documentation](https://github.com/seerr-team/seerr).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "List ID.",
				Computed:            true,
			},
			"page_info": schema.SingleNestedAttribute{
				MarkdownDescription: "Pagination info.",
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"page": schema.Int64Attribute{
						MarkdownDescription: "Current page number.",
						Computed:            true,
					},
					"pages": schema.Int64Attribute{
						MarkdownDescription: "Total pages count.",
						Computed:            true,
					},
					"total_results": schema.Int64Attribute{
						MarkdownDescription: "Total results count.",
						Computed:            true,
					},
				},
			},
			"results": schema.ListNestedAttribute{
				MarkdownDescription: "List of users.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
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
				},
			},
		},
	}
}

func (d *UsersDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if auth, client := dataSourceConfigure(ctx, req, resp); client != nil {
		d.client = client
		d.auth = auth
	}
}

func (d *UsersDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	response, _, err := d.client.UsersAPI.GetUser(d.auth).Execute()
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Read, usersDataSourceName, err))

		return
	}

	users := Users{}
	users.write(response)
	resp.Diagnostics.Append(resp.State.Set(ctx, users)...)
}

func (s *Users) write(response *seerr.GetUser2XXResponse) {
	s.ID = types.StringValue("users_list")
	pageInfo := PageInfo{}

	if response.PageInfo != nil {
		if val, ok := response.PageInfo.GetPageOk(); ok && val != nil {
			pageInfo.Page = types.Int64Value(int64(*val))
		}

		if val, ok := response.PageInfo.GetPagesOk(); ok && val != nil {
			pageInfo.Pages = types.Int64Value(int64(*val))
		}

		if val, ok := response.PageInfo.GetResultsOk(); ok && val != nil {
			pageInfo.Results = types.Int64Value(int64(*val))
		}
	}

	s.PageInfo = pageInfo

	usersList := make([]User, len(response.Results))
	for i, userObj := range response.Results {
		userData := User{}
		userData.ID = types.Int64Value(int64(userObj.GetId()))

		userData.Email = types.StringValue(userObj.GetEmail())
		if val := userObj.GetUsername(); val != "" {
			userData.Username = types.StringValue(val)
		}

		if val := userObj.GetPlexUsername(); val != "" {
			userData.PlexUsername = types.StringValue(val)
		}

		if val := userObj.GetPlexToken(); val != "" {
			userData.PlexToken = types.StringValue(val)
		}

		if val := userObj.GetJellyfinAuthToken(); val != "" {
			userData.JellyfinAuthToken = types.StringValue(val)
		}

		if val, ok := userObj.GetUserTypeOk(); ok && val != nil {
			userData.UserType = types.Int64Value(int64(*val))
		}

		if val, ok := userObj.GetPermissionsOk(); ok && val != nil {
			userData.Permissions = types.Int64Value(int64(*val))
		}

		if val := userObj.GetAvatar(); val != "" {
			userData.Avatar = types.StringValue(val)
		}

		userData.CreatedAt = types.StringValue(userObj.GetCreatedAt())

		userData.UpdatedAt = types.StringValue(userObj.GetUpdatedAt())
		if val, ok := userObj.GetRequestCountOk(); ok && val != nil {
			userData.RequestCount = types.Int64Value(int64(*val))
		}

		usersList[i] = userData
	}

	s.Results = usersList
}
