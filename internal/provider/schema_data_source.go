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
)

var _ datasource.DataSource = &SchemaDataSource{}

func NewSchemaDataSource() datasource.DataSource {
	return &SchemaDataSource{}
}

type SchemaDataSource struct {
	client *lightup.Client
}

type SchemaDataSourceModel struct {
	WorkspaceID types.String `tfsdk:"workspace_id"`
	SourceID    types.String `tfsdk:"source_id"`
	SchemaName  types.String `tfsdk:"schema_name"`
	SchemaUUID  types.String `tfsdk:"schema_uuid"`
	ID          types.String `tfsdk:"id"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

func (d *SchemaDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_schema"
}

func (d *SchemaDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lightup schema data source",
		Attributes: map[string]schema.Attribute{
			"workspace_id": schema.StringAttribute{
				MarkdownDescription: "Workspace ID",
				Required:            true,
			},
			"source_id": schema.StringAttribute{
				MarkdownDescription: "Source ID",
				Required:            true,
			},
			"schema_name": schema.StringAttribute{
				MarkdownDescription: "Schema name",
				Required:            true,
			},
			"schema_uuid": schema.StringAttribute{
				MarkdownDescription: "Schema UUID",
				Computed:            true,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Schema identifier",
				Computed:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the schema is enabled",
				Computed:            true,
			},
		},
	}
}

func (d *SchemaDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*lightup.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *lightup.Client, got: %T", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *SchemaDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data SchemaDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// List all schemas and find the matching one
	schemas, err := d.client.Source.ListSchemas(ctx, data.WorkspaceID.ValueString(), data.SourceID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list schemas, got error: %s", err))
		return
	}

	// Find schema by name
	for _, schema := range schemas {
		if name, ok := schema["name"].(string); ok && name == data.SchemaName.ValueString() {
			if uuid, ok := schema["uuid"].(string); ok {
				data.SchemaUUID = types.StringValue(uuid)
			}
			if profilerConfig, ok := schema["profilerConfig"].(map[string]interface{}); ok {
				if enabled, ok := profilerConfig["enabled"].(bool); ok {
					data.Enabled = types.BoolValue(enabled)
				}
			}
			break
		}
	}

	data.ID = types.StringValue(fmt.Sprintf("%s-%s-%s", data.WorkspaceID.ValueString(), data.SourceID.ValueString(), data.SchemaName.ValueString()))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
