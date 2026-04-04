package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ provider.Provider = (*punkbandProvider)(nil)

type punkbandProvider struct{}

func New() provider.Provider {
	return &punkbandProvider{}
}

func (p *punkbandProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "punkband"
}

func (p *punkbandProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{}
}

func (p *punkbandProvider) Configure(_ context.Context, _ provider.ConfigureRequest, _ *provider.ConfigureResponse) {
}

func (p *punkbandProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewNameResource,
	}
}

func (p *punkbandProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
