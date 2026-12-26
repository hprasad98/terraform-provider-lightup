// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2025 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hprasad98/lightup-go"
	"github.com/hprasad98/lightup-go/client"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &DatasourcesDataSource{}

func NewDatasourcesDataSource() datasource.DataSource {
	return &DatasourcesDataSource{}
}

// DatasourcesDataSource defines the data source implementation.
type DatasourcesDataSource struct {
	client *lightup.Client
}

// UserModel represents the user information in the datasource.
type UserModel struct {
	ID       types.Int64  `tfsdk:"id"`
	Email    types.String `tfsdk:"email"`
	Username types.String `tfsdk:"username"`
}

// DatasourcesDataSourceModel maps data source schema data.
type DatasourcesDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	APIVersion  types.String `tfsdk:"api_version"`
	Type        types.String `tfsdk:"type"`
	Name        types.String `tfsdk:"name"`
	UUID        types.String `tfsdk:"uuid"`
	WorkspaceID types.String `tfsdk:"workspace_id"`
	OwnedBy     *UserModel   `tfsdk:"owned_by"`
	UpdatedBy   *UserModel   `tfsdk:"updated_by"`
	Tags        types.List   `tfsdk:"tags"`
	Connection  types.Map    `tfsdk:"connection_config"`
}

func (d *DatasourcesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_datasources"
}

func (d *DatasourcesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
			},
			"api_version": schema.StringAttribute{
				Computed: true,
			},
			"type": schema.StringAttribute{
				Computed: true,
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the data source",
			},
			"uuid": schema.StringAttribute{
				Computed: true,
			},
			"workspace_id": schema.StringAttribute{
				Required:    true,
				Description: "Workspace ID to search for datasources",
			},
			"owned_by": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"id": schema.Int64Attribute{
						Computed: true,
					},
					"email": schema.StringAttribute{
						Computed: true,
					},
					"username": schema.StringAttribute{
						Computed: true,
					},
				},
			},
			"updated_by": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"id": schema.Int64Attribute{
						Computed: true,
					},
					"email": schema.StringAttribute{
						Computed: true,
					},
					"username": schema.StringAttribute{
						Computed: true,
					},
				},
			},
			"tags": schema.ListAttribute{
				ElementType: types.StringType,
				Computed:    true,
			},
			"connection_config": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
			},
		},
	}
}

func (d *DatasourcesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*lightup.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *lightup.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *DatasourcesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DatasourcesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Use the client to list sources
	sources, err := d.client.Source.ListSources(ctx, data.WorkspaceID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Lightup Sources",
			fmt.Sprintf("Could not read sources: %s", err),
		)
		return
	}

	// Find the source with matching name
	var matchingSource *client.Source
	for _, source := range sources {
		if source.Metadata.Name == data.Name.ValueString() {
			matchingSource = &source
			break
		}
	}

	if matchingSource == nil {
		resp.Diagnostics.AddError(
			"Error Reading Lightup Source",
			fmt.Sprintf("No source found with name %s", data.Name.ValueString()),
		)
		return
	}

	// Map the source data to our model
	data.ID = types.StringValue(matchingSource.Metadata.UUID)
	// APIVersion is not present on Source; set to null
	data.APIVersion = types.StringNull()
	data.Type = types.StringValue(matchingSource.Type)
	data.Name = types.StringValue(matchingSource.Metadata.Name)
	data.UUID = types.StringValue(matchingSource.Metadata.UUID)

	// Keep the workspace_id that was provided as input
	data.WorkspaceID = types.StringValue(data.WorkspaceID.ValueString())

	// Note: Source.Metadata in the client does not include OwnedBy/UpdatedBy fields.
	// Those fields are not available for mapping and will be omitted from the data source.

	// Handle labels -> map to tags list (as key=value strings). If no labels present, return null.
	if len(matchingSource.Metadata.Labels) > 0 {
		var tags []string
		for k, v := range matchingSource.Metadata.Labels {
			if v == "" {
				tags = append(tags, k)
			} else {
				tags = append(tags, fmt.Sprintf("%s=%s", k, v))
			}
		}
		tagList, diag := types.ListValueFrom(ctx, types.StringType, tags)
		if diag.HasError() {
			resp.Diagnostics.Append(diag...)
			return
		}
		data.Tags = tagList
	} else {
		data.Tags = types.ListNull(types.StringType)
	}

	// Handle connection config (stored in Spec["connection"]) if present
	connectionMap := make(map[string]string)
	if connRaw, ok := matchingSource.Spec["connection"]; ok {
		if conn, ok := connRaw.(map[string]interface{}); ok {
			if t, ok := conn["type"].(string); ok && t != "" {
				connectionMap["type"] = t
			}
			if hp, ok := conn["httpPath"].(string); ok && hp != "" {
				connectionMap["httpPath"] = hp
			}
			if wurl, ok := conn["workspaceUrl"].(string); ok && wurl != "" {
				connectionMap["workspaceUrl"] = wurl
			}
			if catalog, ok := conn["catalog"].(string); ok && catalog != "" {
				connectionMap["catalog"] = catalog
			}
			if region, ok := conn["regionName"].(string); ok && region != "" {
				connectionMap["regionName"] = region
			}
		}
	}
	// Note: Sensitive fields like Token, AwsAccessKeyId, AwsSecretAccessKey are omitted for security

	if len(connectionMap) > 0 {
		connectionMapValue, diag := types.MapValueFrom(ctx, types.StringType, connectionMap)
		if diag.HasError() {
			resp.Diagnostics.Append(diag...)
			return
		}
		data.Connection = connectionMapValue
	} else {
		data.Connection = types.MapNull(types.StringType)
	}

	// Set the state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
