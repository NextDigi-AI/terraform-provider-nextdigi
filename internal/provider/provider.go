package provider

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"net/http"
	"net/url"
	"os"
	"time"
)

type nextdigiProvider struct{}
type providerModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Token    types.String `tfsdk:"token"`
}

func New() provider.Provider { return &nextdigiProvider{} }
func (*nextdigiProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "nextdigi"
	resp.Version = "0.1.0"
}
func (*nextdigiProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Manage NextDigi project and workspace configuration. Cloud execution remains separately approved.", Attributes: map[string]schema.Attribute{
		"endpoint": schema.StringAttribute{Optional: true, Description: "NextDigi HTTPS origin. Defaults to NEXTDIGI_ENDPOINT or https://app.nextdigi.ai. HTTP is accepted only on loopback for local testing."},
		"token":    schema.StringAttribute{Optional: true, Sensitive: true, Description: "Organization-scoped provider token. Prefer the NEXTDIGI_API_TOKEN environment variable."},
	}}
}
func (*nextdigiProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var model providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint := os.Getenv("NEXTDIGI_ENDPOINT")
	if endpoint == "" {
		endpoint = "https://app.nextdigi.ai"
	}
	token := os.Getenv("NEXTDIGI_API_TOKEN")
	if !model.Endpoint.IsNull() && !model.Endpoint.IsUnknown() {
		endpoint = model.Endpoint.ValueString()
	}
	if !model.Token.IsNull() && !model.Token.IsUnknown() {
		token = model.Token.ValueString()
	}
	if model.Endpoint.IsUnknown() || model.Token.IsUnknown() {
		resp.Diagnostics.AddError("Unknown provider configuration", "Endpoint and token must be known before creating resources.")
		return
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost" || u.Hostname() == "::1"))) {
		resp.Diagnostics.AddError("Invalid endpoint", "Use an HTTPS origin without a path, query or credentials. Local loopback HTTP is supported for testing.")
		return
	}
	if len(token) < 32 {
		resp.Diagnostics.AddError("Missing provider token", "Set NEXTDIGI_API_TOKEN to a token created in Infrastructure > Developer access.")
		return
	}
	client := &Client{Endpoint: fmt.Sprintf("%s://%s", u.Scheme, u.Host), Token: token, HTTP: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}}
	resp.ResourceData = client
}
func (*nextdigiProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{func() resource.Resource { return &configResource{kind: "project"} }, func() resource.Resource { return &configResource{kind: "workspace"} }}
}
func (*nextdigiProvider) DataSources(context.Context) []func() datasource.DataSource { return nil }
