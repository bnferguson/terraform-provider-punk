package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ provider.Provider = (*punkProvider)(nil)

type punkProvider struct{}

func New() provider.Provider {
	return &punkProvider{}
}

func (p *punkProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "punk"
}

func (p *punkProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{}
}

func (p *punkProvider) Configure(_ context.Context, _ provider.ConfigureRequest, _ *provider.ConfigureResponse) {
}

func (p *punkProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewBandResource,
		NewTrashResource,
	}
}

func (p *punkProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}
