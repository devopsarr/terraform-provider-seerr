package provider

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/devopsarr/terraform-provider-seerr/internal/helpers"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ provider.Provider = &SeerrProvider{}

// SeerrProvider defines the provider implementation.
type SeerrProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// Seerr describes the provider data model.
type Seerr struct {
	ExtraHeaders types.Set    `tfsdk:"extra_headers"`
	APIKey       types.String `tfsdk:"api_key"`
	URL          types.String `tfsdk:"url"`
}

// ExtraHeader is part of Seerr.
type ExtraHeader struct {
	Name  types.String `tfsdk:"name"`
	Value types.String `tfsdk:"value"`
}

// SeerrData defines auth and client to be used when connecting to Seerr.
type SeerrData struct {
	Auth   context.Context
	Client *seerr.APIClient
}

func (p *SeerrProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "seerr"
	resp.Version = p.version
}

func (p *SeerrProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The Seerr provider is used to interact with any [Seerr](https://github.com/seerr-team/seerr) installation.\nYou must configure the provider with the proper [credentials](#api_key) before you can use it.\nUse the left navigation to read about the available resources.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				MarkdownDescription: "API key for Seerr authentication. Can be specified via the `SEERR_API_KEY` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "Full Seerr URL with protocol and port (e.g. `https://seerr.example.com:5055`). You should **NOT** supply any path (`/api`), the SDK will use the appropriate paths. Can be specified via the `SEERR_URL` environment variable.",
				Optional:            true,
			},
			"extra_headers": schema.SetNestedAttribute{
				MarkdownDescription: "Extra headers to be sent along with all Seerr requests. If this attribute is unset, it can be specified via environment variables following this pattern `SEERR_EXTRA_HEADER_${Header-Name}=${Header-Value}`.",
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							MarkdownDescription: "Header name.",
							Required:            true,
						},
						"value": schema.StringAttribute{
							MarkdownDescription: "Header value.",
							Required:            true,
						},
					},
				},
			},
		},
	}
}

func (p *SeerrProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data Seerr

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Extract URL
	APIURL := data.URL.ValueString()
	if APIURL == "" {
		APIURL = os.Getenv("SEERR_URL")
	}

	parsedAPIURL, err := url.Parse(APIURL)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to find valid URL",
			"URL cannot parsed",
		)

		return
	}

	// Extract key
	key := data.APIKey.ValueString()
	if key == "" {
		key = os.Getenv("SEERR_API_KEY")
	}

	if key == "" {
		resp.Diagnostics.AddError(
			"Unable to find API key",
			"API key cannot be an empty string",
		)

		return
	}

	// Init config
	config := seerr.NewConfiguration()
	// Check extra headers
	if len(data.ExtraHeaders.Elements()) > 0 {
		headers := make([]ExtraHeader, len(data.ExtraHeaders.Elements()))
		resp.Diagnostics.Append(data.ExtraHeaders.ElementsAs(ctx, &headers, false)...)

		for _, header := range headers {
			config.AddDefaultHeader(header.Name.ValueString(), header.Value.ValueString())
		}
	} else {
		env := os.Environ()
		for _, v := range env {
			if strings.HasPrefix(v, "SEERR_EXTRA_HEADER_") {
				header := strings.Split(v, "=")
				config.AddDefaultHeader(strings.TrimPrefix(header[0], "SEERR_EXTRA_HEADER_"), header[1])
			}
		}
	}

	// Set context for API calls
	auth := context.WithValue(
		context.Background(),
		seerr.ContextAPIKeys,
		map[string]seerr.APIKey{
			"apiKey": {Key: key},
		},
	)
	auth = context.WithValue(auth, seerr.ContextServerVariables, map[string]string{
		"server": parsedAPIURL.Scheme + "://" + parsedAPIURL.Host + parsedAPIURL.Path,
	})

	seerrData := SeerrData{
		Auth:   auth,
		Client: seerr.NewAPIClient(config),
	}
	resp.DataSourceData = &seerrData
	resp.ResourceData = &seerrData
}

func (p *SeerrProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewUserResource,
		NewSettingsMainResource,
		// Services
		NewRadarrResource,
		NewSonarrResource,
		// Notifications
		NewNotificationDiscordResource,
		NewNotificationEmailResource,
		NewNotificationGotifyResource,
		NewNotificationNtfyResource,
		NewNotificationPushbulletResource,
		NewNotificationPushoverResource,
		NewNotificationSlackResource,
		NewNotificationTelegramResource,
		NewNotificationWebhookResource,
		NewNotificationWebpushResource,
	}
}

func (p *SeerrProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		// System
		NewSystemStatusDataSource,
		NewUsersDataSource,
		NewUserDataSource,
		NewSettingsMainDataSource,
	}
}

// New returns the provider with a specific version.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &SeerrProvider{
			version: version,
		}
	}
}

// resourceConfigure is a helper function to set the client for a specific resource.
func resourceConfigure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) (context.Context, *seerr.APIClient) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return nil, nil
	}

	providerData, ok := req.ProviderData.(*SeerrData)
	if !ok {
		resp.Diagnostics.AddError(
			helpers.UnexpectedResourceConfigureType,
			fmt.Sprintf("Expected *SeerrData, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return nil, nil
	}

	return providerData.Auth, providerData.Client
}

func dataSourceConfigure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) (context.Context, *seerr.APIClient) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return nil, nil
	}

	providerData, ok := req.ProviderData.(*SeerrData)
	if !ok {
		resp.Diagnostics.AddError(
			helpers.UnexpectedDataSourceConfigureType,
			fmt.Sprintf("Expected *SeerrData, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return nil, nil
	}

	return providerData.Auth, providerData.Client
}
