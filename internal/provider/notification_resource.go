package provider

import (
	"context"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/devopsarr/terraform-provider-seerr/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const notificationTypesDescription = "Bitmask of notification types: " +
	"2 media pending, 4 media approved, 8 media available, 16 media failed, 32 test, 64 media declined, " +
	"128 media auto-approved, 256 issue created, 512 issue comment, 1024 issue resolved, 2048 issue reopened, 4096 media auto-requested."

// notificationModel is implemented by each agent's Terraform model.
// Seerr replaces the whole agent on save, so save must send every attribute.
type notificationModel interface {
	load(ctx context.Context, client *seerr.APIClient) error
	save(ctx context.Context, client *seerr.APIClient) error
	// disable flips enabled to false, keeping the rest so the save stays valid.
	disable()
}

// notificationResource is a singleton resource for a Seerr notification agent.
type notificationResource[M any, PM interface {
	*M
	notificationModel
}] struct {
	auth       context.Context
	client     *seerr.APIClient
	attributes map[string]schema.Attribute
	name       string
	label      string
}

func newNotificationResource[M any, PM interface {
	*M
	notificationModel
}](name, label string, attributes map[string]schema.Attribute) *notificationResource[M, PM] {
	return &notificationResource[M, PM]{name: name, label: label, attributes: attributes}
}

var _ resource.ResourceWithImportState = &notificationResource[noopNotification, *noopNotification]{}

func (r *notificationResource[M, PM]) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.name
}

func (r *notificationResource[M, PM]) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"id": schema.StringAttribute{
			MarkdownDescription: "Notification ID.",
			Computed:            true,
			PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable the agent.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(true),
		},
		"embed_poster": schema.BoolAttribute{
			MarkdownDescription: "Embed the media poster in notifications.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(true),
		},
		"notification_types": schema.Int64Attribute{
			MarkdownDescription: notificationTypesDescription,
			Required:            true,
		},
	}
	for k, v := range r.attributes {
		attributes[k] = v
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "<!-- subcategory:Notifications -->\n" + r.label + " notification agent. Destroying the resource disables the agent.\n" +
			"For more information refer to [Seerr API documentation](https://github.com/seerr-team/seerr).",
		Attributes: attributes,
	}
}

func (r *notificationResource[M, PM]) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if auth, client := resourceConfigure(ctx, req, resp); client != nil {
		r.client = client
		r.auth = auth
	}
}

func (r *notificationResource[M, PM]) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var model M

	resp.Diagnostics.Append(req.Plan.Get(ctx, &model)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if err := PM(&model).save(r.auth, r.client); err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Create, r.name, err))

		return
	}

	tflog.Trace(ctx, "created "+r.name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *notificationResource[M, PM]) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var model M

	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if err := PM(&model).load(r.auth, r.client); err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Read, r.name, err))

		return
	}

	tflog.Trace(ctx, "read "+r.name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *notificationResource[M, PM]) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var model M

	resp.Diagnostics.Append(req.Plan.Get(ctx, &model)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if err := PM(&model).save(r.auth, r.client); err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Update, r.name, err))

		return
	}

	tflog.Trace(ctx, "updated "+r.name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *notificationResource[M, PM]) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var model M

	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)

	if resp.Diagnostics.HasError() {
		return
	}

	PM(&model).disable()

	if err := PM(&model).save(r.auth, r.client); err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Delete, r.name, err))

		return
	}

	tflog.Trace(ctx, "disabled "+r.name)
	resp.State.RemoveResource(ctx)
}

func (r *notificationResource[M, PM]) ImportState(ctx context.Context, _ resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var model M

	if err := PM(&model).load(r.auth, r.client); err != nil {
		resp.Diagnostics.AddError(helpers.ClientError, helpers.ParseClientError(helpers.Read, r.name, err))

		return
	}

	tflog.Trace(ctx, "imported "+r.name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// Helpers shared by agent models.

func embedPoster(additional map[string]interface{}) types.Bool {
	if v, ok := additional["embedPoster"].(bool); ok {
		return types.BoolValue(v)
	}

	return types.BoolValue(false)
}

func withEmbedPoster(v types.Bool) map[string]interface{} {
	return map[string]interface{}{"embedPoster": v.ValueBool()}
}

func notificationTypes(v types.Int64) *float32 {
	t := float32(v.ValueInt64())

	return &t
}

func optionalString(v *string) types.String {
	if v == nil || *v == "" {
		return types.StringNull()
	}

	return types.StringValue(*v)
}

func nullableString(v seerr.NullableString) types.String {
	return optionalString(v.Get())
}

func toNullableString(v types.String) seerr.NullableString {
	return *seerr.NewNullableString(v.ValueStringPointer())
}

// noopNotification only exists to assert interface compliance at compile time.
type noopNotification struct{}

func (*noopNotification) load(context.Context, *seerr.APIClient) error { return nil }
func (*noopNotification) save(context.Context, *seerr.APIClient) error { return nil }
func (*noopNotification) disable()                                     {}
