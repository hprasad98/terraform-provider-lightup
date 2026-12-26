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

var _ datasource.DataSource = &TableDataSource{}

func NewTableDataSource() datasource.DataSource {
	return &TableDataSource{}
}

type TableDataSource struct {
	client *lightup.Client
}

type TableDataSourceModel struct {
	WorkspaceID types.String `tfsdk:"workspace_id"`
	SourceID    types.String `tfsdk:"source_id"`
	SchemaName  types.String `tfsdk:"schema_name"`
	TableName   types.String `tfsdk:"table_name"`
	TableUUID   types.String `tfsdk:"table_uuid"`
	ID          types.String `tfsdk:"id"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

func (d *TableDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_table"
}

func (d *TableDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lightup table data source",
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
			"table_name": schema.StringAttribute{
				MarkdownDescription: "Table name",
				Required:            true,
			},
			"table_uuid": schema.StringAttribute{
				MarkdownDescription: "Table UUID",
				Computed:            true,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Table identifier",
				Computed:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the table is enabled",
				Computed:            true,
			},
		},
	}
}

func (d *TableDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *TableDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data TableDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// List all tables and find the matching one
	tables, err := d.client.Source.ListTables(ctx, data.WorkspaceID.ValueString(), data.SourceID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list tables, got error: %s", err))
		return
	}

	// Find table by name and schema
	for _, table := range tables {
		if tableName, ok := table["tableName"].(string); ok && tableName == data.TableName.ValueString() {
			if schemaName, ok := table["schemaName"].(string); ok && schemaName == data.SchemaName.ValueString() {
				if uuid, ok := table["uuid"].(string); ok {
					data.TableUUID = types.StringValue(uuid)
				}
				if profilerConfig, ok := table["profilerConfig"].(map[string]interface{}); ok {
					if enabled, ok := profilerConfig["enabled"].(bool); ok {
						data.Enabled = types.BoolValue(enabled)
					}
				}
				break
			}
		}
	}

	data.ID = types.StringValue(fmt.Sprintf("%s-%s-%s-%s", data.WorkspaceID.ValueString(), data.SourceID.ValueString(), data.SchemaName.ValueString(), data.TableName.ValueString()))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
