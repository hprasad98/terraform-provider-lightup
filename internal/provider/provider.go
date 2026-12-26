// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2025 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hprasad98/lightup-go"
)

// Ensure LightUpProvider satisfies various provider interfaces.
var _ provider.Provider = &LightUpProvider{}

// LightUpProvider defines the provider implementation.
type LightUpProvider struct {
	version string
}

// LightUpProviderModel describes the provider data model.
type LightUpProviderModel struct {
	ClusterId    types.String `tfsdk:"cluster_id"`
	BaseURL      types.String `tfsdk:"base_url"`
	RefreshToken types.String `tfsdk:"refresh_token"`
}

func (p *LightUpProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "lightup"
	resp.Version = p.version
}

func (p *LightUpProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"cluster_id": schema.StringAttribute{
				MarkdownDescription: "Lightup API Cluster ID",
				Optional:            true,
			},
			"base_url": schema.StringAttribute{
				MarkdownDescription: "Lightup API EndPoint Base URL",
				Optional:            true,
			},
			"refresh_token": schema.StringAttribute{
				MarkdownDescription: "Lightup API Refresh Token",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *LightUpProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Retrieve provider data from configuration
	var config LightUpProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// If practitioner provided a configuration value for any of the
	// attributes, it must be a known value.

	if config.ClusterId.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("cluster_id"),
			"Unknown Lightup cluster ID",
			"The provider cannot create the Lightup API client as there is an unknown configuration value for the Lightup cluster ID. "+
				"Either apply the source of the value first with -target, set the value statically in the configuration, or use the LIGHTUP_CLUSTER_ID environment variable.",
		)
	}

	if config.BaseURL.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("base_url"),
			"Unknown Lightup base URL",
			"The provider cannot create the Lightup API client as there is an unknown configuration value for the Lightup base URL. "+
				"Either apply the source of the value first with -target, set the value statically in the configuration, or use the LIGHTUP_BASE_URL environment variable.",
		)
	}

	if config.RefreshToken.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("refresh_token"),
			"Unknown Lightup refresh token",
			"The provider cannot create the Lightup API client as there is an unknown configuration value for the Lightup refresh token. "+
				"Either apply the source of the value first with -target, set the value statically in the configuration, or use the LIGHTUP_REFRESH_TOKEN environment variable.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Default values to environment variables, but override
	// with Terraform configuration value if set.

	cluster_id := os.Getenv("LIGHTUP_CLUSTER_ID")
	refresh_token := os.Getenv("LIGHTUP_REFRESH_TOKEN")
	base_url := os.Getenv("LIGHTUP_BASE_URL")

	if !config.ClusterId.IsNull() {
		cluster_id = config.ClusterId.ValueString()
	}

	if !config.RefreshToken.IsNull() {
		refresh_token = config.RefreshToken.ValueString()
	}

	if !config.BaseURL.IsNull() {
		base_url = config.BaseURL.ValueString()
	}

	// Create Lightup client for data sources and resources
	var client *lightup.Client
	var err error
	if cluster_id != "" {
		// if !config.ClusterId.IsNull() {
		client, err = lightup.NewClient(
			lightup.WithClusterID(cluster_id),
			lightup.WithRefreshToken(refresh_token),
		)
	} else {

		if !config.BaseURL.IsNull() {
			base_url = config.BaseURL.ValueString()
		}
		client, err = lightup.NewClient(
			lightup.WithBaseURL(base_url),
			lightup.WithRefreshToken(refresh_token),
		)
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create Lightup client: %s", err))
		return
	}
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *LightUpProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewWorkspaceResource,
		NewDatasourcesResource,
		NewMetricResource,
		NewSchemaResource,
		NewTableResource,
	}
}

func (p *LightUpProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewWorkspaceDataSource,
		NewDatasourcesDataSource,
		NewMetricDataSource,
		NewSchemaDataSource,
		NewTableDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &LightUpProvider{
			version: version,
		}
	}
}
