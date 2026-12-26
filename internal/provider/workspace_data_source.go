// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2025 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hprasad98/lightup-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &WorkspaceDataSource{}

func NewWorkspaceDataSource() datasource.DataSource {
	return &WorkspaceDataSource{}
}

// WorkspaceDataSource defines the data source implementation.
type WorkspaceDataSource struct {
	client *lightup.Client
}

// WorkspaceDataSourceModel describes the data source data model.
type WorkspaceDataSourceModel struct {
	Active      types.Bool   `tfsdk:"active"`
	Config      types.Object `tfsdk:"config"`
	CreatedAt   types.Int64  `tfsdk:"created_at"`
	Description types.String `tfsdk:"description"`
	IconID      types.String `tfsdk:"icon_id"`
	Name        types.String `tfsdk:"name"`
	UUID        types.String `tfsdk:"uuid"`
}

func (d *WorkspaceDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace"
}

func (d *WorkspaceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {

	resp.Schema = schema.Schema{
		Description: "Fetches a Lightup workspace by ID.",
		Attributes: map[string]schema.Attribute{

			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the workspace.",
			},
			"active": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the workspace is active.",
			},
			"config": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"enable_approvals": schema.SingleNestedAttribute{
						Computed: true,
						Attributes: map[string]schema.Attribute{
							"metric_approval": schema.BoolAttribute{
								Computed:    true,
								Description: "Whether metric approval is enabled.",
							},
							"monitor_approval": schema.BoolAttribute{
								Computed:    true,
								Description: "Whether monitor approval is enabled.",
							},
						},
					},
					"save_complete_full_compare_diff_samples": schema.BoolAttribute{
						Computed:    true,
						Description: "Whether to save complete full compare diff samples.",
					},
				},
			},
			"created_at": schema.Int64Attribute{
				Computed:    true,
				Description: "Timestamp when the workspace was created.",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "Description of the workspace.",
			},
			"icon_id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique identifier for the workspace icon.",
			},
			"uuid": schema.StringAttribute{
				Computed:    true,
				Description: "Unique identifier for the workspace.",
			},
		},
	}
}

func (d *WorkspaceDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *WorkspaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data WorkspaceDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get workspace from API
	workspace, err := d.client.Workspace.GetWorkspacesByName(ctx, data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read workspace, got error: %s", err))
		return
	}

	// Map response body to model
	data.Name = types.StringValue(workspace[0].Name)
	data.Description = types.StringValue(workspace[0].Description)
	data.Active = types.BoolValue(workspace[0].Active)
	data.CreatedAt = types.Int64Value(workspace[0].CreatedAt)
	data.IconID = types.StringValue(workspace[0].IconID)
	data.UUID = types.StringValue(workspace[0].UUID)

	// Create config object
	configAttrs := map[string]attr.Value{
		"enable_approvals": types.ObjectValueMust(
			map[string]attr.Type{
				"metric_approval":  types.BoolType,
				"monitor_approval": types.BoolType,
			},
			map[string]attr.Value{
				"metric_approval":  types.BoolValue(workspace[0].Config.EnableApprovals.MetricApproval),
				"monitor_approval": types.BoolValue(workspace[0].Config.EnableApprovals.MonitorApproval),
			},
		),
		"save_complete_full_compare_diff_samples": types.BoolValue(workspace[0].Config.SaveCompleteFullCompareDiffSamples),
	}
	data.Config = types.ObjectValueMust(
		map[string]attr.Type{
			"enable_approvals":                        types.ObjectType{AttrTypes: map[string]attr.Type{"metric_approval": types.BoolType, "monitor_approval": types.BoolType}},
			"save_complete_full_compare_diff_samples": types.BoolType,
		},
		configAttrs,
	)

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
