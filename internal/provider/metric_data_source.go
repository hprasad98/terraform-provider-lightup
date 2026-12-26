// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2025 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hprasad98/lightup-go"
)

var _ datasource.DataSource = &MetricDataSource{}

func NewMetricDataSource() datasource.DataSource {
	return &MetricDataSource{}
}

type MetricDataSource struct {
	client *lightup.Client
}

type MetricDataSourceModel struct {
	WorkspaceID types.String `tfsdk:"workspace_id"`
	Name        types.String `tfsdk:"name"`
	ID          types.String `tfsdk:"id"`
	Data        types.String `tfsdk:"data"`
}

func (d *MetricDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_metric"
}

func (d *MetricDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lightup metric data source",
		Attributes: map[string]schema.Attribute{
			"workspace_id": schema.StringAttribute{
				MarkdownDescription: "Workspace ID",
				Required:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Only return metrics with this exact name. Leave unset to list every metric in the workspace.",
				Optional:            true,
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "Data source identifier: the workspace ID, plus the name when one is set.",
				Computed:            true,
			},
			"data": schema.StringAttribute{
				MarkdownDescription: "The matching metrics as a JSON array.",
				Computed:            true,
			},
		},
	}
}

func (d *MetricDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *MetricDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data MetricDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID := data.WorkspaceID.ValueString()

	var (
		metrics []map[string]interface{}
		err     error
	)
	if data.Name.IsNull() || data.Name.ValueString() == "" {
		metrics, err = d.client.Metric.ListMetrics(ctx, workspaceID)
	} else {
		metrics, err = d.client.Metric.GetMetricByName(ctx, workspaceID, data.Name.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read metrics, got error: %s", err))
		return
	}

	encoded, err := json.Marshal(metrics)
	if err != nil {
		resp.Diagnostics.AddError("Encoding Error", fmt.Sprintf("Unable to encode metrics as JSON, got error: %s", err))
		return
	}

	data.ID = types.StringValue(workspaceID)
	if !data.Name.IsNull() && data.Name.ValueString() != "" {
		data.ID = types.StringValue(workspaceID + "/" + data.Name.ValueString())
	}
	data.Data = types.StringValue(string(encoded))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
