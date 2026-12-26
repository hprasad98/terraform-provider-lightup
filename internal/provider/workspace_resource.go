// Copyright (c) HashiCorp, Inc.
// Copyright (c) 2025 Hari Prasad
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hprasad98/lightup-go"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &WorkspaceResource{}
var _ resource.ResourceWithImportState = &WorkspaceResource{}

func NewWorkspaceResource() resource.Resource {
	return &WorkspaceResource{}
}

// WorkspaceResource defines the resource implementation.
type WorkspaceResource struct {
	client *lightup.Client
}

// WorkspaceResourceModel describes the resource data model.
type WorkspaceResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	IconID      types.String `tfsdk:"icon_id"`
	Config      types.Object `tfsdk:"config"`
	Active      types.Bool   `tfsdk:"active"`
	CreatedAt   types.Int64  `tfsdk:"created_at"`
}

func (r *WorkspaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace"
}

func (r *WorkspaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Lightup workspace.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique identifier for the workspace.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the workspace.",
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Description of the workspace.",
			},
			"icon_id": schema.StringAttribute{
				Optional:    true,
				Description: "Icon identifier for the workspace.",
			},
			"config": schema.SingleNestedAttribute{
				Optional: true,
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"enable_approvals": schema.SingleNestedAttribute{
						Optional: true,
						Computed: true,
						Attributes: map[string]schema.Attribute{
							"metric_approval": schema.BoolAttribute{
								Optional:    true,
								Computed:    true,
								Description: "Whether metric approval is enabled.",
							},
							"monitor_approval": schema.BoolAttribute{
								Optional:    true,
								Computed:    true,
								Description: "Whether monitor approval is enabled.",
							},
						},
					},
					"save_complete_full_compare_diff_samples": schema.BoolAttribute{
						Optional:    true,
						Computed:    true,
						Description: "Whether to save complete full compare diff samples.",
					},
				},
			},
			"active": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the workspace is active.",
			},
			"created_at": schema.Int64Attribute{
				Computed:    true,
				Description: "Timestamp when the workspace was created.",
			},
		},
	}
}

func (r *WorkspaceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*lightup.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *lightup.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *WorkspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data WorkspaceResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create workspace with name only
	result, err := r.client.Workspace.CreateWorkspace(ctx, data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create workspace, got error: %s", err))
		return
	}

	// Save data into Terraform state
	data.ID = types.StringValue(result.UUID)
	data.Name = types.StringValue(result.Name)
	data.Description = types.StringValue(result.Description)
	data.IconID = nullableString(result.IconID)
	data.Active = types.BoolValue(result.Active)
	data.CreatedAt = types.Int64Value(result.CreatedAt)

	// Create config object
	configAttrs := map[string]attr.Value{
		"enable_approvals": types.ObjectValueMust(
			map[string]attr.Type{
				"metric_approval":  types.BoolType,
				"monitor_approval": types.BoolType,
			},
			map[string]attr.Value{
				"metric_approval":  types.BoolValue(result.Config.EnableApprovals.MetricApproval),
				"monitor_approval": types.BoolValue(result.Config.EnableApprovals.MonitorApproval),
			},
		),
		"save_complete_full_compare_diff_samples": types.BoolValue(result.Config.SaveCompleteFullCompareDiffSamples),
	}
	data.Config = types.ObjectValueMust(
		map[string]attr.Type{
			"enable_approvals":                        types.ObjectType{AttrTypes: map[string]attr.Type{"metric_approval": types.BoolType, "monitor_approval": types.BoolType}},
			"save_complete_full_compare_diff_samples": types.BoolType,
		},
		configAttrs,
	)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data WorkspaceResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get workspace from API
	workspace, err := r.client.Workspace.GetWorkspace(ctx, data.ID.ValueString())
	if isNotFound(err) {
		// Deleted outside Terraform: drop it so the next plan creates it again.
		tflog.Warn(ctx, "workspace not found, removing it from state", map[string]interface{}{"workspace_id": data.ID.ValueString()})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read workspace, got error: %s", err))
		return
	}

	// Update state with fresh data
	data.Name = types.StringValue(workspace.Name)
	data.Description = types.StringValue(workspace.Description)
	data.IconID = nullableString(workspace.IconID)
	data.Active = types.BoolValue(workspace.Active)
	data.CreatedAt = types.Int64Value(workspace.CreatedAt)

	// Create config object
	configAttrs := map[string]attr.Value{
		"enable_approvals": types.ObjectValueMust(
			map[string]attr.Type{
				"metric_approval":  types.BoolType,
				"monitor_approval": types.BoolType,
			},
			map[string]attr.Value{
				"metric_approval":  types.BoolValue(workspace.Config.EnableApprovals.MetricApproval),
				"monitor_approval": types.BoolValue(workspace.Config.EnableApprovals.MonitorApproval),
			},
		),
		"save_complete_full_compare_diff_samples": types.BoolValue(workspace.Config.SaveCompleteFullCompareDiffSamples),
	}
	data.Config = types.ObjectValueMust(
		map[string]attr.Type{
			"enable_approvals":                        types.ObjectType{AttrTypes: map[string]attr.Type{"metric_approval": types.BoolType, "monitor_approval": types.BoolType}},
			"save_complete_full_compare_diff_samples": types.BoolType,
		},
		configAttrs,
	)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data WorkspaceResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get current workspace to update
	currentWorkspace, err := r.client.Workspace.GetWorkspace(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to get workspace for update, got error: %s", err))
		return
	}

	// Update workspace fields
	currentWorkspace.Name = data.Name.ValueString()
	if !data.Description.IsNull() {
		currentWorkspace.Description = data.Description.ValueString()
	}

	// Update workspace
	result, err := r.client.Workspace.UpdateWorkspace(ctx, currentWorkspace)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update workspace, got error: %s", err))
		return
	}

	// Update state with fresh data
	data.Name = types.StringValue(result.Name)
	data.Description = types.StringValue(result.Description)
	data.IconID = nullableString(result.IconID)
	data.Active = types.BoolValue(result.Active)
	data.CreatedAt = types.Int64Value(result.CreatedAt)

	// Create config object
	configAttrs := map[string]attr.Value{
		"enable_approvals": types.ObjectValueMust(
			map[string]attr.Type{
				"metric_approval":  types.BoolType,
				"monitor_approval": types.BoolType,
			},
			map[string]attr.Value{
				"metric_approval":  types.BoolValue(result.Config.EnableApprovals.MetricApproval),
				"monitor_approval": types.BoolValue(result.Config.EnableApprovals.MonitorApproval),
			},
		),
		"save_complete_full_compare_diff_samples": types.BoolValue(result.Config.SaveCompleteFullCompareDiffSamples),
	}
	data.Config = types.ObjectValueMust(
		map[string]attr.Type{
			"enable_approvals":                        types.ObjectType{AttrTypes: map[string]attr.Type{"metric_approval": types.BoolType, "monitor_approval": types.BoolType}},
			"save_complete_full_compare_diff_samples": types.BoolType,
		},
		configAttrs,
	)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *WorkspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data WorkspaceResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Delete workspace
	err := r.client.Workspace.DeleteWorkspace(ctx, data.ID.ValueString())
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete workspace, got error: %s", err))
		return
	}
}

func (r *WorkspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
