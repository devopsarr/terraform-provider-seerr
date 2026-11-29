package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/devopsarr/terraform-provider-seerr/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const userResourceName = "user"

var errUnexpectedStatus = errors.New("unexpected status")

var (
	_ resource.Resource                = &UserResource{}
	_ resource.ResourceWithImportState = &UserResource{}
)

func NewUserResource() resource.Resource {
	return &UserResource{}
}

// UserResource defines the user implementation.
type UserResource struct {
	client *seerr.APIClient
	auth   context.Context
}

// UserResourceData describes the user resource data model.
type UserResourceData struct {
	Email       types.String `tfsdk:"email"`
	Username    types.String `tfsdk:"username"`
	Password    types.String `tfsdk:"password"`
	ID          types.Int64  `tfsdk:"id"`
	Permissions types.Int64  `tfsdk:"permissions"`
	UserType    types.Int64  `tfsdk:"user_type"`
}

func (r *UserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + userResourceName
}

func (r *UserResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "<!-- subcategory:Users -->\nLocal user resource.\nFor more information refer to [Seerr API documentation](https://github.com/seerr-team/seerr).",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "User ID.",
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"email": schema.StringAttribute{
				MarkdownDescription: "User email. Changing it recreates the user.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "Display name.",
				Optional:            true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "User password. Required unless email notifications are enabled, in which case Seerr emails a generated one.",
				Optional:            true,
				Sensitive:           true,
			},
			"permissions": schema.Int64Attribute{
				MarkdownDescription: "Permission bitmask. Defaults to the instance default permissions.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"user_type": schema.Int64Attribute{
				MarkdownDescription: "User type.",
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *UserResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if auth, client := resourceConfigure(ctx, req, resp); client != nil {
		r.client = client
		r.auth = auth
	}
}

func (r *UserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var user *UserResourceData

	resp.Diagnostics.Append(req.Plan.Get(ctx, &user)...)

	if resp.Diagnostics.HasError() {
		return
	}

	request := seerr.NewCreateUserRequest()
	request.SetEmail(user.Email.ValueString())

	if !user.Username.IsNull() {
		request.SetUsername(user.Username.ValueString())
	}

	// Password is accepted by the API but missing from the SDK model.
	if !user.Password.IsNull() {
		request.AdditionalProperties = map[string]interface{}{"password": user.Password.ValueString()}
	}

	response, err := r.create(request)
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Create, userResourceName, err))

		return
	}

	// Seerr ignores permissions on create and applies the instance default.
	if !user.Permissions.IsUnknown() && int64(response.GetPermissions()) != user.Permissions.ValueInt64() {
		response, err = r.update(response.GetId(), user)
		if err != nil {
			resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Create, userResourceName, err))

			return
		}
	}

	tflog.Trace(ctx, "created "+userResourceName+": "+strconv.Itoa(int(response.GetId())))
	user.write(response)
	resp.Diagnostics.Append(resp.State.Set(ctx, &user)...)
}

func (r *UserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var user *UserResourceData

	resp.Diagnostics.Append(req.State.Get(ctx, &user)...)

	if resp.Diagnostics.HasError() {
		return
	}

	response, httpResp, err := r.client.UsersAPI.GetUserByUserId(r.auth, float32(user.ID.ValueInt64())).Execute()
	if err != nil {
		if httpResp != nil && httpResp.StatusCode == 404 {
			resp.State.RemoveResource(ctx)

			return
		}

		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Read, userResourceName, err))

		return
	}

	tflog.Trace(ctx, "read "+userResourceName+": "+strconv.Itoa(int(response.GetId())))
	user.write(response)
	resp.Diagnostics.Append(resp.State.Set(ctx, &user)...)
}

func (r *UserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state *UserResourceData

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	id := int32(state.ID.ValueInt64())

	if !plan.Password.Equal(state.Password) && !plan.Password.IsNull() {
		request := seerr.NewCreateUserSettingsPasswordRequest(plan.Password.ValueString())

		_, err := r.client.UsersAPI.CreateUserSettingsPassword(r.auth, float32(id)).CreateUserSettingsPasswordRequest(*request).Execute()
		if err != nil {
			resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Update, userResourceName, err))

			return
		}
	}

	response, err := r.update(id, plan)
	if err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Update, userResourceName, err))

		return
	}

	tflog.Trace(ctx, "updated "+userResourceName+": "+strconv.Itoa(int(response.GetId())))
	plan.write(response)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *UserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var ID int64

	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &ID)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.UsersAPI.DeleteUser(r.auth, float32(ID)).Execute()
	if err != nil && !isDecodeError(httpResp) {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Delete, userResourceName, err))

		return
	}

	tflog.Trace(ctx, "deleted "+userResourceName+": "+strconv.Itoa(int(ID)))
	resp.State.RemoveResource(ctx)
}

func (r *UserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(helpers.UnexpectedImportIdentifier, "Expected a numeric user ID, got: "+req.ID)

		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	tflog.Trace(ctx, "imported "+userResourceName+": "+req.ID)
}

// update sends username and permissions together: Seerr overwrites both on PUT /user/{id}.
// The SDK User model would also send read-only fields, which Seerr rejects.
func (r *UserResource) update(id int32, user *UserResourceData) (*seerr.User, error) {
	body := map[string]interface{}{"username": user.Username.ValueStringPointer()}

	if !user.Permissions.IsUnknown() {
		body["permissions"] = user.Permissions.ValueInt64()
	}

	if err := r.rawJSON(http.MethodPut, "/user/"+strconv.Itoa(int(id)), body); err != nil {
		return nil, err
	}

	return r.get(id)
}

func (r *UserResource) rawJSON(method, endpoint string, body interface{}) error {
	config := r.client.GetConfig()

	baseURL, err := config.ServerURLWithContext(r.auth, "UsersAPIService.UpdateUser")
	if err != nil {
		return err
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(r.auth, method, baseURL+endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	for k, v := range config.DefaultHeader {
		req.Header.Set(k, v)
	}

	if keys, ok := r.auth.Value(seerr.ContextAPIKeys).(map[string]seerr.APIKey); ok {
		req.Header.Set("X-Api-Key", keys["apiKey"].Key)
	}

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusMultipleChoices {
		msg, _ := io.ReadAll(resp.Body)

		return fmt.Errorf("%w: %s %s: %s %s", errUnexpectedStatus, method, endpoint, resp.Status, msg)
	}

	return nil
}

// create works around Seerr omitting the required email from the create response.
func (r *UserResource) create(request *seerr.CreateUserRequest) (*seerr.User, error) {
	response, httpResp, err := r.client.UsersAPI.CreateUser(r.auth).CreateUserRequest(*request).Execute()
	if err == nil {
		return r.get(response.GetId())
	}

	var apiErr *seerr.GenericOpenAPIError
	if !isDecodeError(httpResp) || !errors.As(err, &apiErr) {
		return nil, err
	}

	var created struct {
		ID int32 `json:"id"`
	}

	if jsonErr := json.Unmarshal(apiErr.Body(), &created); jsonErr != nil || created.ID == 0 {
		return nil, err
	}

	return r.get(created.ID)
}

func (r *UserResource) get(id int32) (*seerr.User, error) {
	response, _, err := r.client.UsersAPI.GetUserByUserId(r.auth, float32(id)).Execute()

	return response, err
}

// isDecodeError reports a successful HTTP call whose body the SDK failed to decode.
func isDecodeError(httpResp *http.Response) bool {
	return httpResp != nil && httpResp.StatusCode >= 200 && httpResp.StatusCode < 300
}

func (u *UserResourceData) write(user *seerr.User) {
	u.ID = types.Int64Value(int64(user.GetId()))
	u.Email = types.StringValue(user.GetEmail())
	u.Username = types.StringPointerValue(user.Username)
	u.Permissions = types.Int64Value(int64(user.GetPermissions()))
	u.UserType = types.Int64Value(int64(user.GetUserType()))
}
